# V4 S14 sprint plan — Address-bar verbs, queue row 243

Iteration 475, planner codex:gpt-6.2-sol. The detached `4a2c8d13f1d4cdd799d579a2549baa32238fc9e8` is `origin/dev`. S13 landed in PR #802 at merge `85b5fa6f`. The charter resolves D-WORLD-119 = A. V4 §4.4 and E4 govern the confined herdr hand-off.

## 0. Scope

Carry N1, N4 and N2 from the iteration-474 judge’s PASS 84. M1 spends 110 changed lines on ticket predicates and the observation classifier. M2 spends 52 on confining Chrome Library writes from marketing shots. The compiled sprint totals 162 changed lines. N3 goes to a later sprint. The immediate pending-confirmation path is the design limit the judge observed. V4 §4.4 and S12’s hand-off contract, exercised by `TestOperatorHerdrWindow`, require one read-only observation after one pane dispatch. E4 requires stop or adoption from the exact receipt and uncertainty on ambiguity.

| Evidence | Decision |
|---|---|
| `design_docs/planned/w-world-address-bar-verbs-v4.md` §4.4 and E4, plus the resolved charter row | Preserve the reservation, single dispatch, single read and exact receipt gate. |
| `$HOME/.ailang/state/world-iter474/evaluator-r1.md` lines 1–15 and 60–95, and `judge/mutants.ledger` | Ticket Size and IsRegular survive on the previous rows. The launch decoder makes M2f and M2h equivalent on reachable store output. |
| `st-base/host/store/operator_launch.go` `readOperatorLaunch` | Success returns reserved without NoSpawn, or observed. Spawn refusal sets NoSpawn in the observed path. A different phase has a read error. The caller treats that error first. |
| S13 plan §2, S13 controller’s three Chrome arms, and judge Q5 | Crashpad settings and RLZ follow `CFFIXED_USER_HOME` even when HOME differs. S13’s workbench uses the mock keychain and completed loopback navigation. |
| `git diff 85b5fa6f HEAD -- cmd/ailang-worldd/operator_herdr.go host/store/operator_launch.go scripts/marketing_capture.py` | Empty for the three paths. The old judge’s premises apply to this base. |

## 1. M1 — Ticket stat clauses and fail-closed observation

`validOperatorHerdrTicketStat` remains byte identical. All file operations use the current UID in a per-row temp directory. Apply exact modes with chmod after creation so the mode tests are independent of umask. The wrong-UID row increments the predicate’s requested UID. Create the second link with `os.Link`. Use a real FIFO without opening it. A FIFO has no file payload, so embed its real `os.FileInfo` and override only `Size` with 32 to isolate `IsRegular`. Verify the mode, size, owner and link count of every specimen before exercising the predicate.

Move the decision block from `observeOperatorHerdr` to `classifyOperatorHerdrLaunch`. Pass the launch snapshot and the original read error into the helper. It returns the existing uncertain sentinel for read errors or NoSpawn, the pending sentinel for reserved, the uncertain sentinel for an unknown phase, and nil for observed. Nil continues into the existing receipt comparison. The gate reconstructs the original production file byte for byte by undoing just the helper extraction. The existing accepted, transport-error and exact-receipt rows exercise the same outcomes and call ordering on both trees. The synthetic rows reach states the store decoder excludes without altering any persisted row.

The premise replay compiles M2f and M2h separately on the pristine base and runs the three unchanged reachable row selectors in each build. Both mutations still pass those rows. The final stage compiles the corresponding edits and kills them at the new rows. These measurements leave the defence-in-depth checks in their existing order.

## 2. M2 — Private Chrome home for marketing shots

Pass a child-only environment from `shot` into `spawn`. The existing private profile becomes the shot’s `CFFIXED_USER_HOME`. HOME inherits its exact caller value through the copied environment. The other `spawn` callers use the default inheritance. Keeping the override in `shot` covers direct shots, daemon shots and all six passes through their existing common path. It keeps existing profile uniqueness and cleanup. The fake Chrome test uses distinct synthetic HOME and inherited CFFIXED directories. It observes both child values for two shots, checks that the effective directory is the unique absolute profile created inside its TMPDIR, and checks cleanup after each shot.

The real Chrome A/B is **PENDING-OUTSIDE** and a release gate for M2. The controller runs three alternating pairs against the actual `shot` CLI. Every arm has a fresh physical 0700 `/private/tmp/w475.*` root, separate synthetic login and inherited CFFIXED homes, a fresh output and an exact loopback URL. A wrapper checks the paths before executing real Chrome and adds S13’s `--use-mock-keychain` in both arms. It records the child’s HOME and CFFIXED values and the shot profile’s Library before normal cleanup. All process and file observations are scoped to that arm.

Both arms must visit a nonce URL and return the expected raster at two independently sampled colors on the 320×240 PNG. A screenshot exit alone is insufficient. The pristine arm must produce a Crashpad settings or RLZ file under the inherited synthetic Library. Stage must show that same class of write inside its shot profile and a clean inherited Library. Both arms require a clean synthetic login Library, a removed shot profile, a witnessed Chrome PID and zero retained tagged browser/helper identities by PID and birth. The fixture injects neither real login HOME nor a real override. If the pristine arm cannot render or exhibit the leak, or the stage fails to render or confine the write, M2 remains unaccepted. Record the logs and leave M1 independently landable.

## 3. Named acceptance rows and diff coverage

Each selector below runs on a compiled test binary with per-segment anchors and `-test.count=1`. Each mandatory kill uses the indicated row’s own failure event and assertion text. A compile error, timeout, skipped row, unexpected sibling or earlier fixture failure invalidates the run. The script runs the same selectors and compiles on pristine and staged sources first. Newly introduced rows must be absent at base and pass at stage.

| Stage | Exact row | Mutant | Assertion |
|---|---|---|---|
| M1 | `TestOperatorHerdrTicketStat/exact` | `TICKET-HAPPY` | Exact ticket must pass when the predicate would reject all. |
| M1 | `TestOperatorHerdrTicketStat/foreign-uid` | `TICKET-UID` | Wrong UID must fail. |
| M1 | `TestOperatorHerdrTicketStat/size-31`, `/size-33` | `TICKET-SIZE` (P3) | Each non-32-byte ticket must fail. |
| M1 | `TestOperatorHerdrTicketStat/mode-0644`, `/mode-0400` | `TICKET-PERM` | Each non-0600 ticket must fail. |
| M1 | `TestOperatorHerdrTicketStat/fifo` | `TICKET-KIND` (P4) | FIFO must fail with all other stat checks true. |
| M1 | `TestOperatorHerdrTicketStat/hard-link` | `TICKET-NLINK` | An otherwise exact ticket with two links must fail. |
| M1 | `TestOperatorHerdrLaunchClassification/reserved-no-spawn` | `OBS-NOSPAWN-ORDER` (M2f) | Reserved with NoSpawn must return the uncertain sentinel. |
| M1 | `TestOperatorHerdrLaunchClassification/unknown-phase` | `OBS-PHASE` (M2h) | Lost phase must return the uncertain sentinel. |
| M1 | `TestOperatorHerdrLaunchClassification/read-error` | `OBS-READ-ERR` | An observed snapshot with a read error must still return the uncertain sentinel. |
| M1 | `TestOperatorHerdrObservationWording/accepted` | `OBS-WIRING`, `OBS-RESERVED`, `OBS-READ-ONCE` | Pending diagnostic, with one run followed by one snapshot. |
| M1 | `TestOperatorHerdrObservationWording/transport-error` | `OBS-TRANSPORT` | Failed pane call with a reservation must report uncertainty. |
| M1 | `TestOperatorHerdrAdoptionTuple/lost-reply-exact-receipt` | `OBS-ADOPTION` | Lost pane reply with an exact observed receipt is adopted after one dispatch. |
| M2 | `TestMarketingSupervisorFakeChromeHome` | `CHROME-ENV-FORWARD`, `CHROME-CFFIXED`, `CHROME-PRISTINE` | Child override must equal the unique private profile. `CHROME-PRISTINE` runs this row with the pristine Python implementation. |
| M2 | `TestMarketingSupervisorFakeChromeHome` | `CHROME-HOME` | Child HOME must equal the injected caller HOME. |
| M2 | Loopback Chrome A/B, exact `shot` argv in Appendix T | `CHROME-PRISTINE`, exercised by the pristine arm | Pristine leaks, stage redirects, both produce the fixture raster. **PENDING-OUTSIDE**. |

The ticket matrix executes each of the eight selectors individually under all six ticket edits. The size rows share their kill, and the mode rows share theirs. The exact, UID, FIFO and hard-link rows are each the sole killer in the matrix for their edit. Every one of the 40 off-target cells must pass. The assertion that reads real stat data precedes the mutated predicate so a broken fixture cannot count as a kill.

The `operator_herdr.go` production hunk at old line 203 extracts one decision block. `OBS-WIRING` covers the call site. `OBS-NOSPAWN-ORDER`, `OBS-PHASE`, `OBS-READ-ERR` and `OBS-RESERVED` cover the extracted branches. The two `marketing_capture.py` production hunks at old lines 55 and 93 are anchored respectively by `CHROME-ENV-FORWARD` and `CHROME-CFFIXED`. `CHROME-HOME` and `CHROME-PRISTINE` provide separate HOME and pristine controls. Appendix T has each exact, uniquely anchored edit. No Go `exec.Command` is added or moved. Python still spawns through the same Popen site.

## 4. Acceptance commands and pristine baseline

Here and below `S` is `$HOME/.ailang/state/world-iter475/plan-scratch`. Stage exports are cumulative. All gates compare the same command against pristine `st-base` and the named stage. Raw Go JSON, exit codes and failure sets go to a fresh directory per script invocation. A missing test or package census is an error. For scope whose base intentionally lacks a row, keep the exact base’s `ABSENT` result and require the paired positive stage result.

| Leg | Command and status |
|---|---|
| M1 and M2 fast | `bash "$S/run-gate.sh" fast M1 "$S/st-M1"`, then `bash "$S/run-gate.sh" fast M2 "$S/st-M2"`. Exact selectors, `go build ./...`, and pinned `bash scripts/verify_ail.sh` on both arms. Extracted copies run during apply. |
| Named mutation legs | `bash "$S/run-gate.sh" premise M1 "$S/st-base"`, `bash "$S/run-gate.sh" mutants M1 "$S/st-M1"`, `bash "$S/run-gate.sh" mutants M2 "$S/st-M2"`. Stage-only mutants edit a temporary export after the pristine and unmodified controls. |
| Touched family, both milestones | `bash "$S/outside.sh" family M1` and `bash "$S/outside.sh" family M2`. Dynamic exact selectors from the `OperatorHerdr`, `Supervisor` and `MarketingCapture` stems, plus every test in `supervisor_test.go` at M2, including both KillGroup tests. It checks every discovered top-level event. `TestOperatorHerdrLiveHandoff` must record its disabled skip. **PENDING-OUTSIDE** for the socket and listener rows and the combined family gates. |
| Whole Go packages | `bash "$S/outside.sh" whole M1` and `bash "$S/outside.sh" whole M2`. `go test -count=1 ./cmd/ailang-worldd/` and its `-race` variant each milestone. At M2 also `go test -count=1 ./scripts/marketingcheck/` and its `-race` variant, the end-to-end Go suite for the changed Python script. No package selector is applied. Go JSON and a finite timeout are added to each invocation. **PENDING-OUTSIDE**. |
| Repo guards | `bash "$S/outside.sh" guards M1` and `bash "$S/outside.sh" guards M2` pair `go test -count=1 ./host/verifygate/` and `go test -count=1 -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/`. The exact broker row must pass in both arms. **PENDING-OUTSIDE** as controller gates. |
| Whole repo | `bash "$S/outside.sh" repo M2` runs `go test -count=1 -p=2 ./...` pair. It includes whole `host/broker` and leaves the optional se-tools role unset, per the CI-style S13 leg. **PENDING-OUTSIDE**. |
| Real marketing Chrome | `bash "$S/outside.sh" chrome M2`. Three alternating `shot` pairs with loopback navigation, raster, Library and process controls. **PENDING-OUTSIDE**. |

The family census is 20 named tests in M1 and 31 in M2, including the deliberate real-herdr skip. The outside marketing package arms opt in to `WORLD_KILLPG_STRESS=1` so the process signalling test executes. The corresponding pristine censuses are 19 and 29. The full inventories are in Appendix T. The changed Go production package’s family includes the existing socket fake, adoption tuple, and observation wording rows.

The controller runs all packages sequentially to protect the ten-second verifygate fixture. Dedicated whole cmd runs use the se-tools tool-role pin. Accept only the named row-271 baseline failures, and require every stage failure by full test and subtest name to occur in the paired baseline. `TestEpisodeFinishCredentialsMismatch` must pass both ways. A red from a symlinked or sticky TMPDIR is an instrument error. Every outside arm uses a physical private `/private/tmp` root before running socket or HTTP tests. The S13 fake Window fixture binds only the relative `herdr.sock` after changing directory. The whole repo’s AI host server binds only `$TMPDIR/w-ai-<uint32>/ai.sock`. The gate checks both forms including the longest numeric suffix before running. The Chrome wrapper also checks the profile and temp singleton-socket paths. All checks reserve one byte of macOS’s 104 for NUL. The existing live herdr client and API sockets remain disabled throughout S14.

A verifygate `valid_ledger` failure with the known instrument timeout diagnostic retains its first log and reruns the same whole command once, sequentially. A persistent failure, an unknown baseline red or any new stage red blocks the affected gate. Any sandbox-denied result is **UNINFORMATIVE UNDER SANDBOX**. Use the paired controller legs for listener, socket and real Chrome verdicts.

For every invocation of AILANG, export `AILANG_BIN` and `WORLD_PKG_AILANG_BIN` from `$HOME/.pinned-ailang/v0.64.1/ailang` resolved before switching the child HOME. Use independent AILANG state and cache directories, and the real account’s Go module cache and GOPATH. The child HOME, CFFIXED default, and telemetry cache are private. The explicit se-tools role uses its existing `$HOME/.pinned-ailang-tools/v0.64.1/ailang` path only for the whole cmd pair.

## 5. Executor and commit boundaries

Run controller commands from the assigned worktree. The Bash entry points are called with `bash` from zsh. The controller can run `bash "$S/outside.sh" M1` and `bash "$S/outside.sh" M2` as shorthands for each milestone’s three paired Go legs. Run the final repo and Chrome commands separately for a clean evidence status per leg.

1. Extract the `bash apply` fence with `bash "$S/extract.sh" "$P" 'bash apply' "$S/executor-apply.sh"`, where `P` is this plan’s absolute path. Execute `bash "$S/executor-apply.sh"` from the detached worktree at the pinned base. The script applies the incremental patches in order with `/usr/bin/patch -p1 -E`. It refuses unexpected worktree changes and patch offsets, fuzz or rejects. It runs each milestone’s extracted gate, checks its extracted line count and positive PASS count, and writes cumulative `$HOME/.ailang/state/world-iter475/snap/M1` and `snap/M2` with `STATUS`, `DELETED` and `MANIFEST.sha256`.
2. Before committing a milestone, require its paired controller legs in §4 on the matching stage export. Commit cumulative snapshots in order using the S13 snapshot contract. Materialize that milestone’s source files with the plan present and run `bash "$S/pre-commit.sh" M1 "$WT"` or `bash "$S/pre-commit.sh" M2 "$WT"`, with `WT` the commit tree. Require `COMMIT M1 PASS count=… extracted_lines=…` or the M2 equivalent. A zero-byte or missing fence is fatal before execution. The wrapper checks the cumulative inventory and the bytes against the corresponding stage export. Verify the manifest and compare committed file bytes to the snapshot for every inventory path. M1 compiles independently, and M2 additionally needs the real Chrome gate.
3. No new or renamed fixture file ships. The FIFO, hard link and fake scripts are runtime fixtures. `.gitignore` matches `*.out`. `cmd/ailang-worldd/testdata/herdr-e4/missing.out` is already tracked in the pristine base and stays tracked. This sprint requires no `git add -f` paths. Stage only the patch inventory and the mission’s two plan deliverables when appropriate.

## 6. Rehearsal record

The final Appendix P diffs and Appendix T apply were extracted and run with macOS Bash 3.2 on a fresh git archive. The baseline archive, both cumulative stage trees and both restored snapshot trees matched independently with `diff -r` rc 0. Both snapshot manifests verified.

Apply and gate log `/Users/voightkampff/.ailang/state/world-iter475/plan-scratch/apply-compiled.log`. Rehearsal export and snapshots `/Users/voightkampff/.ailang/state/world-iter475/apply.QrouTo`.

    ROUND_TRIP_OK base diff-r=0
    APPLY_OK M1 rc=0
    FAST M1 PASS count=17
    SNAPSHOT_OK M1 files=2 deleted=0
    ROUND_TRIP_OK M1 diff-r=0
    SNAPSHOT_ROUND_TRIP_OK M1 diff-r=0
    COMMIT M1 PASS count=17 extracted_lines=6
    APPLY_OK M2 rc=0
    FAST M2 PASS count=18
    SNAPSHOT_OK M2 files=4 deleted=0
    ROUND_TRIP_OK M2 diff-r=0
    SNAPSHOT_ROUND_TRIP_OK M2 diff-r=0
    COMMIT M2 PASS count=18 extracted_lines=6
    FINAL_APPLY_RC 0

- Both paired pinned AILANG gates emitted 16 verified identities, 42 named tests and 594 se-tools named tests. The PUB011 ratchet passed.
- The packaged mutation tools compiled 18 edits and produced 20 named kills with zero survivors at their target rows. The ticket ledger has 8 kills and 40 off-target passes. `mutants.disposition.ledger`, `ticket-matrix.tsv` and `premise.log` are in `S`.
- Both commit fences extracted six lines and passed. The tool audit compared all packaged fences byte-for-byte, parsed their Bash, Python and JSON, and rejected empty and missing commit fences for both stages. The M1 commit wrapper rejected the M2 tree before running tests.
- The standalone raster probe accepted the expected two-color synthetic PNG and rejected the wrong-right-color control. Chrome 158.0.8127.107 was identified from its installed plist without launch. The process census probe was UNINFORMATIVE UNDER SANDBOX.
- The whole verifygate package passed in both paired sandbox legs. The controller repeats it outside. The pristine broker’s subprocess guard reached an HTTP listener denied by the sandbox and was UNINFORMATIVE UNDER SANDBOX. The paired broker verdict is PENDING-OUTSIDE.
- The full Go family, package, repo and real Chrome controller legs are PENDING-OUTSIDE. No live herdr process was started.

## Appendix P. Compiled incremental patches

Apply in order. Changed-file inventories are cumulative relative to pristine.

````diff M1
--- a/cmd/ailang-worldd/operator_herdr.go
+++ b/cmd/ailang-worldd/operator_herdr.go
@@ -203,28 +203,36 @@
 	ro, err := store.OpenCredentialsReadOnly(runnerDB(job.config.Credentials))
 	if err != nil {
 		return errOperatorHerdrUncertain
 	}
 	defer ro.Close()
 	launch, err := ro.ReadOperatorLaunch(ctx, id)
+	if err := classifyOperatorHerdrLaunch(launch, err); err != nil {
+		return err
+	}
+	step, err := ro.OperatorStep(ctx, store.OperatorStepKey{Action: launch.Key.Action, Kind: "herdr-handoff", Identity: h.destination()})
+	var receipt store.OperatorLaunchReceipt
+	if err != nil || step.Phase != "observed" || step.Version != 2 || step.Owner != launch.Key.Owner ||
+		json.Unmarshal(step.Receipt, &receipt) != nil || receipt.Run != id || receipt.Executable != launch.Receipt.Executable ||
+		receipt.PID != launch.Receipt.PID || receipt.Birth != launch.Receipt.Birth || receipt.Status != "launched" {
+		return errOperatorHerdrUncertain
+	}
+	return nil
+}
+
+// classifyOperatorHerdrLaunch returns nil when the hand-off receipt must be checked.
+func classifyOperatorHerdrLaunch(launch store.OperatorLaunchSnapshot, err error) error {
 	if err != nil || launch.NoSpawn {
 		return errOperatorHerdrUncertain
 	}
 	if launch.Phase == "reserved" {
 		return errOperatorHerdrPending
 	}
 	if launch.Phase != "observed" {
 		return errOperatorHerdrUncertain
 	}
-	step, err := ro.OperatorStep(ctx, store.OperatorStepKey{Action: launch.Key.Action, Kind: "herdr-handoff", Identity: h.destination()})
-	var receipt store.OperatorLaunchReceipt
-	if err != nil || step.Phase != "observed" || step.Version != 2 || step.Owner != launch.Key.Owner ||
-		json.Unmarshal(step.Receipt, &receipt) != nil || receipt.Run != id || receipt.Executable != launch.Receipt.Executable ||
-		receipt.PID != launch.Receipt.PID || receipt.Birth != launch.Receipt.Birth || receipt.Status != "launched" {
-		return errOperatorHerdrUncertain
-	}
 	return nil
 }
 
 func (e serviceEnv) runOperatorHerdrWorker(args []string, out io.Writer, build, pane string) int {
 	if len(args) != 1 || !verbs.ValidOperatorActionID(args[0]) {
 		return exitUsage
--- a/cmd/ailang-worldd/operator_herdr_guards_test.go
+++ b/cmd/ailang-worldd/operator_herdr_guards_test.go
@@ -283,28 +283,90 @@
 		}
 		if err := e.runHerdrPane(activationTestContext(t), job, call); !errors.Is(err, errOperatorHerdrUncertain) {
 			t.Fatalf("run with a replaced executable = %v, want uncertainty", err)
 		}
 	})
 }
+
+// A real FIFO has no ticket payload. Supply size independently so the kind
+// row exercises IsRegular with the other four stat checks satisfied.
+type operatorHerdrTicketFIFOInfo struct{ os.FileInfo }
 
+func (operatorHerdrTicketFIFOInfo) Size() int64 { return 32 }
+
 func TestOperatorHerdrTicketStat(t *testing.T) {
-	path := filepath.Join(t.TempDir(), "ticket")
-	if err := os.WriteFile(path, make([]byte, 32), 0600); err != nil {
-		t.Fatal(err)
-	}
-	info, err := os.Stat(path)
-	if err != nil {
-		t.Fatal(err)
-	}
-	uid := int(info.Sys().(*syscall.Stat_t).Uid)
-	if uid != os.Getuid() || !validOperatorHerdrTicketStat(info, uid) {
-		t.Fatal("exact private ticket did not pass the stat predicate")
+	for _, row := range []struct {
+		name      string
+		mode      os.FileMode
+		size      int
+		uidOffset int
+		links     uint64
+		want      bool
+	}{
+		{"exact", 0600, 32, 0, 1, true},
+		{"foreign-uid", 0600, 32, 1, 1, false},
+		{"size-31", 0600, 31, 0, 1, false},
+		{"size-33", 0600, 33, 0, 1, false},
+		{"mode-0644", 0644, 32, 0, 1, false},
+		{"mode-0400", 0400, 32, 0, 1, false},
+		{"fifo", os.ModeNamedPipe | 0600, 32, 0, 1, false},
+		{"hard-link", 0600, 32, 0, 2, false},
+	} {
+		t.Run(row.name, func(t *testing.T) {
+			path := filepath.Join(t.TempDir(), "ticket")
+			fifo := row.mode.Type() == os.ModeNamedPipe
+			if fifo {
+				if err := syscall.Mkfifo(path, 0600); err != nil {
+					t.Fatal(err)
+				}
+			} else if err := os.WriteFile(path, make([]byte, row.size), 0600); err != nil {
+				t.Fatal(err)
+			}
+			if err := os.Chmod(path, row.mode.Perm()); err != nil {
+				t.Fatal(err)
+			}
+			if row.links == 2 {
+				if err := os.Link(path, path+".link"); err != nil {
+					t.Fatal(err)
+				}
+			}
+			info, err := os.Stat(path)
+			if err != nil {
+				t.Fatal(err)
+			}
+			if fifo {
+				info = operatorHerdrTicketFIFOInfo{info}
+			}
+			raw := info.Sys().(*syscall.Stat_t)
+			if info.Mode() != row.mode || info.Size() != int64(row.size) ||
+				int(raw.Uid) != os.Getuid() || uint64(raw.Nlink) != row.links {
+				t.Fatalf("unexpected ticket fixture: mode=%v size=%d uid=%d links=%d",
+					info.Mode(), info.Size(), raw.Uid, raw.Nlink)
+			}
+			if got := validOperatorHerdrTicketStat(info, os.Getuid()+row.uidOffset); got != row.want {
+				t.Fatalf("ticket stat predicate accepted=%v, want %v", got, row.want)
+			}
+		})
 	}
-	if validOperatorHerdrTicketStat(info, uid+1) {
-		t.Fatal("foreign ticket uid passed the stat predicate")
+}
+
+func TestOperatorHerdrLaunchClassification(t *testing.T) {
+	for _, row := range []struct {
+		name   string
+		launch store.OperatorLaunchSnapshot
+		err    error
+	}{
+		{"reserved-no-spawn", store.OperatorLaunchSnapshot{Phase: "reserved", NoSpawn: true}, nil},
+		{"unknown-phase", store.OperatorLaunchSnapshot{Phase: "lost"}, nil},
+		{"read-error", store.OperatorLaunchSnapshot{Phase: "observed"}, io.EOF},
+	} {
+		t.Run(row.name, func(t *testing.T) {
+			if got := classifyOperatorHerdrLaunch(row.launch, row.err); got != errOperatorHerdrUncertain {
+				t.Fatalf("launch classification = %v, want the uncertain sentinel", got)
+			}
+		})
 	}
 }
 
 func TestOperatorHerdrObservationWording(t *testing.T) {
 	f, job, _ := reserveHerdrGuardLaunch(t, true)
 	snapshot := bytes.ReplaceAll(herdrCapture(t, "metadata.json"), []byte("abc123"), []byte(job.row.ID))
````

````text changed-M1
cmd/ailang-worldd/operator_herdr.go
cmd/ailang-worldd/operator_herdr_guards_test.go
````

````diff M2
--- a/scripts/marketing_capture.py
+++ b/scripts/marketing_capture.py
@@ -55,16 +55,16 @@
         os.killpg(process.pid, sig)
     except (ProcessLookupError, PermissionError):
         # macOS may report EPERM for dead descendants after the leader is reaped.
         pass
 
 
-def spawn(argv: list[str], log) -> subprocess.Popen:
-    # Inherit HOME and the rest of the environment; never inherit interactive input.
+def spawn(argv: list[str], log, *, env: dict[str, str] | None = None) -> subprocess.Popen:
+    # Inherit the caller environment unless a child has an explicit override.
     return subprocess.Popen(argv, stdin=subprocess.DEVNULL, stdout=log, stderr=log,
-                            start_new_session=True)
+                            start_new_session=True, env=env)
 
 
 def png_verdict(path: Path) -> dict:
     """Use lstat: directories AND symlinks are refused, even symlinks to valid PNGs."""
     try:
         info = path.lstat()
@@ -93,22 +93,24 @@
 
 def shot(args: argparse.Namespace, stop: threading.Event | None = None) -> dict:
     path = Path(os.path.abspath(args.out))
     # Refuse all existing entries, including dangling links; never accept stale bytes.
     if os.path.lexists(path):
         return verdict('DestinationExists', str(path))
-    with tempfile.TemporaryDirectory(prefix='marketing-chrome-') as profile, \
+    with tempfile.TemporaryDirectory(prefix='marketing-chrome-') as temp_profile, \
             tempfile.TemporaryFile() as log:
+        profile = str(Path(temp_profile).resolve())
         argv = [args.chrome, '--headless=new', '--no-first-run',
                 '--no-default-browser-check', '--disable-background-networking',
-                f'--user-data-dir={Path(profile).resolve()}', f'--screenshot={path}',
+                f'--user-data-dir={profile}', f'--screenshot={path}',
                 f'--window-size={args.width},{args.height}',
                 '--force-device-scale-factor=1', '--lang=en-US',
                 '--blink-settings=preferredColorScheme=' + ('0' if args.scheme == 'dark' else '1'),
                 args.url]
-        process = spawn(argv, log)
+        # macOS Chrome uses this override for Library writes and still inherits HOME.
+        process = spawn(argv, log, env={**os.environ, 'CFFIXED_USER_HOME': profile})
         try:
             # A TERM/INT/HUP to the daemon supervisor must not wait out the 30 s shot.
             if not wait_bounded(process, args.timeout, stop):
                 kill_group(process, signal.SIGKILL)
                 try:
                     process.communicate(timeout=KILL_WAIT_S)
--- a/scripts/marketingcheck/supervisor_test.go
+++ b/scripts/marketingcheck/supervisor_test.go
@@ -376,12 +376,50 @@
 	if _, err := os.Lstat(filepath.Join(dir, "elsewhere.png")); got.Verdict != "DestinationExists" || err == nil {
 		t.Error("dangling symlink destination must be refused before launch")
 	}
 	bad := append(shotArgs(chrome, filepath.Join(dir, "zero.png"), "light"), "--width", "0")
 	if got := runSupervisor(t, "InvalidConfiguration", bad...); got.Verdict != "InvalidConfiguration" {
 		t.Error("a non-positive viewport must be refused")
+	}
+}
+
+func TestMarketingSupervisorFakeChromeHome(t *testing.T) {
+	home, outer, dir := t.TempDir(), t.TempDir(), t.TempDir()
+	tmp, err := filepath.EvalSymlinks(t.TempDir())
+	if err != nil {
+		t.Fatal(err)
+	}
+	t.Setenv("HOME", home)
+	t.Setenv("CFFIXED_USER_HOME", outer)
+	t.Setenv("TMPDIR", tmp)
+	record := filepath.Join(dir, "record")
+	t.Setenv("FAKE_RECORD", record)
+	chrome := fakeScript(t, dir, "chrome", `for arg do
+ case "$arg" in --user-data-dir=*) profile=${arg#--user-data-dir=} ;; esac
+done
+printf '%s\n' "$HOME" "${CFFIXED_USER_HOME-}" "$profile" > "$FAKE_RECORD"
+test -d "$profile"
+`+screenshotPath+writePNG)
+
+	var previous string
+	for _, scheme := range []string{"light", "dark"} {
+		runSupervisor(t, "ok", shotArgs(chrome, filepath.Join(dir, scheme+".png"), scheme)...)
+		fields := strings.Split(strings.TrimSuffix(readFile(t, record), "\n"), "\n")
+		if len(fields) != 3 || fields[0] != home {
+			t.Fatalf("Chrome child HOME and profile = %q, want HOME %q", fields, home)
+		}
+		fixed, profile := fields[1], fields[2]
+		if fixed != profile || filepath.Dir(profile) != tmp ||
+			!strings.HasPrefix(filepath.Base(profile), "marketing-chrome-") || profile == previous {
+			t.Fatalf("Chrome child CFFIXED_USER_HOME = %q, want a fresh private shot profile in %q (profile=%q)",
+				fixed, tmp, profile)
+		}
+		if _, err := os.Lstat(profile); !os.IsNotExist(err) {
+			t.Fatalf("shot profile %q survived cleanup: %v", profile, err)
+		}
+		previous = profile
 	}
 }
 
 func TestMarketingSupervisorFakeChromeNoFile(t *testing.T) {
 	for _, tc := range []struct{ name, body, verdict string }{
 		{"missing", "exit 0\n", "MissingPNG"},
````

````text changed-M2
cmd/ailang-worldd/operator_herdr.go
cmd/ailang-worldd/operator_herdr_guards_test.go
scripts/marketing_capture.py
scripts/marketingcheck/supervisor_test.go
````

## Appendix T. Executor and verification tools

The compiled mutation list is keyed by exact test row, unique edit, assertion and production hunk. The controller entry points are the Bash fences. The Python and Go fences are helper inputs to those entry points.

````bash apply
#!/bin/bash
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
WT=$(git rev-parse --show-toplevel)
B=4a2c8d13f1d4cdd799d579a2549baa32238fc9e8
STATE="$HOME/.ailang/state/world-iter475"
S="$STATE/plan-scratch"
REL=design_docs/planned/w-world-address-bar-verbs-v4s14-sprint-plan.md
JSON=design_docs/planned/sprint_w-world-address-bar-verbs-v4s14.json
PLAN="$WT/$REL"
trap 'r=$?; printf "FINAL_APPLY_RC %s\n" "$r"' EXIT
test "$(git -C "$WT" rev-parse HEAD)" = "$B"
if git -C "$WT" symbolic-ref -q HEAD >/dev/null; then
  echo "expected detached base"; exit 2
fi
STATUS=$(git -C "$WT" status --porcelain --untracked-files=all)
while IFS= read -r line; do
  case "$line" in ''|???"$REL"|???"$JSON") ;;
    *) echo "unexpected worktree change: $line"; exit 2 ;;
  esac
done <<< "$STATUS"
test -s "$PLAN"
git -C "$WT" ls-files --error-unmatch cmd/ailang-worldd/testdata/herdr-e4/missing.out >/dev/null
R=$(mktemp -d "$STATE/apply.XXXXXX")
BASE="$R/base"
TOOLS="$R/tools"
mkdir "$BASE" "$TOOLS"
git -C "$WT" archive "$B" | /usr/bin/tar -xf - -C "$BASE"
case "${PLAN_APPLY_MODE:-executor}" in
  rehearsal)
    T="$R/export"; SNAPROOT="$R/snap"
    mkdir "$T"
    git -C "$WT" archive "$B" | /usr/bin/tar -xf - -C "$T"
    diff -r "$BASE" "$S/st-base" > "$R/roundtrip-base.diff"
    echo "ROUND_TRIP_OK base diff-r=0"
    ;;
  executor)
    T="$WT"; SNAPROOT="$STATE/snap"
    ;;
  *) exit 2 ;;
esac
for stage in M1 M2; do test ! -e "$SNAPROOT/$stage"; done
export S14_BASE_TREE="$BASE" PYTHONDONTWRITEBYTECODE=1
printf 'APPLY_START_HEAD %s\nAPPLY_LOG_ROOT %s\nAPPLY_TREE %s\n' "$B" "$R" "$T"

fence='````'
awk -v start="${fence}bash extract.sh" -v end="$fence" '
  $0 == start { ++starts; on=1; next }
  on && $0 == end { on=0; ++ends; next }
  on { print }
  END { if (starts != 1 || ends != 1 || on) exit 2 }
' "$PLAN" > "$TOOLS/extract.sh"
test "$(wc -l < "$TOOLS/extract.sh")" -ge 5
/bin/bash -n "$TOOLS/extract.sh"
extract() { /bin/bash "$TOOLS/extract.sh" "$PLAN" "$1" "$2"; }
for file in gates.py snapshot.py; do extract "python $file" "$TOOLS/$file"; done
extract 'bash run-gate.sh' "$TOOLS/run-gate.sh"
for stage in M1 M2; do
  extract "text changed-$stage" "$R/changed-$stage"
  extract "diff $stage" "$R/$stage.patch"
  extract "bash commit-$stage" "$TOOLS/commit-$stage.sh"
  test "$(wc -l < "$TOOLS/commit-$stage.sh")" -ge 5
  /bin/bash -n "$TOOLS/commit-$stage.sh"
  (cd "$T" && umask 022 && /usr/bin/patch -p1 -E < "$R/$stage.patch") | tee "$R/patch-$stage.log"
  if grep -Eiq 'offset|fuzz|FAILED|reject|malformed' "$R/patch-$stage.log"; then exit 2; fi
  echo "APPLY_OK $stage rc=0"
  /bin/bash "$TOOLS/commit-$stage.sh" "$T" "$TOOLS" | tee "$R/accept-$stage.log"
  grep -Eq "^FAST $stage PASS count=[1-9][0-9]* " "$R/accept-$stage.log"
  printf 'COMMIT_FENCE_%s PASS count=%d\n' "$stage" "$(wc -l < "$TOOLS/commit-$stage.sh")"
  python3 -B "$TOOLS/snapshot.py" "$BASE" "$T" "$SNAPROOT/$stage" "$R/changed-$stage"
  (cd "$SNAPROOT/$stage" && /usr/bin/shasum -a 256 -c MANIFEST.sha256)
  if [ "${PLAN_APPLY_MODE:-executor}" = rehearsal ]; then
    diff -r "$T" "$S/st-$stage" > "$R/roundtrip-$stage.diff"
    echo "ROUND_TRIP_OK $stage diff-r=0"
    python3 -B "$TOOLS/snapshot.py" restore "$BASE" "$SNAPROOT/$stage" "$R/restore-$stage"
    diff -r "$T" "$R/restore-$stage" > "$R/snapshot-restore-$stage.diff"
    echo "SNAPSHOT_ROUND_TRIP_OK $stage diff-r=0"
  fi
done
````

````bash extract.sh
#!/bin/bash
set -euo pipefail
test "$#" -eq 3
plan=$1
label=$2
dest=$3
fence='````'
awk -v start="$fence$label" -v end="$fence" '
  $0 == start { ++starts; on=1; next }
  on && $0 == end { on=0; ++ends; next }
  on { print }
  END { if (starts != 1 || ends != 1 || on) exit 2 }
' "$plan" > "$dest"
lines=$(wc -l < "$dest")
test "$lines" -gt 0
printf 'EXTRACT PASS count=%d %s\n' "$lines" "$label"
````

````bash commit-M1
#!/bin/bash
set -euo pipefail
test "$#" -eq 2
tree=$1
tools=$2
exec /bin/bash "$tools/run-gate.sh" fast M1 "$tree"
````

````bash commit-M2
#!/bin/bash
set -euo pipefail
test "$#" -eq 2
tree=$1
tools=$2
exec /bin/bash "$tools/run-gate.sh" fast M2 "$tree"
````

````bash pre-commit.sh
#!/bin/bash
set -euo pipefail
test "$#" -eq 2
stage=$1
tree=$(cd "$2" && pwd -P)
case "$stage" in M1|M2) ;; *) exit 2 ;; esac
D=$(cd "$(dirname "$0")" && pwd -P)
P="$tree/design_docs/planned/w-world-address-bar-verbs-v4s14-sprint-plan.md"
R=$(mktemp -d "$D/commit-$stage.XXXXXX")
/bin/bash "$D/extract.sh" "$P" "bash commit-$stage" "$R/gate.sh"
lines=$(wc -l < "$R/gate.sh")
test "$lines" -ge 5
head -n 1 "$R/gate.sh" | grep -Fxq '#!/bin/bash'
/bin/bash -n "$R/gate.sh"
export S14_BASE_TREE="$D/st-base"
python3 -B "$D/snapshot.py" "$S14_BASE_TREE" "$tree" "$R/snapshot" "$D/changed-$stage"
(cd "$R/snapshot" && /usr/bin/shasum -a 256 -c MANIFEST.sha256)
(cd "$D/st-$stage" && /usr/bin/shasum -a 256 -c "$R/snapshot/MANIFEST.sha256")
/bin/bash "$R/gate.sh" "$tree" "$D" | tee "$R/gate.log"
count=$(awk -v stage="$stage" '$1=="FAST" && $2==stage && $3=="PASS" && $4~/^count=[1-9][0-9]*$/ {
  ++n; sub(/^count=/,"",$4); count=$4
} END { if (n != 1) exit 2; print count }' "$R/gate.log")
test "$count" -gt 0
printf 'COMMIT %s PASS count=%d extracted_lines=%d\n' "$stage" "$count" "$lines"
````

````bash run-gate.sh
#!/bin/bash
set -euo pipefail
test "$#" -eq 3
D=$(cd "$(dirname "$0")" && pwd -P)
kind=$1
stage=$2
tree=$3
case "$stage" in M1|M2) ;; *) exit 2 ;; esac
export PYTHONDONTWRITEBYTECODE=1
case "$kind" in
  fast|family|whole|guards|repo) exec python3 -B "$D/gates.py" "$kind" "$stage" "$tree" ;;
  mutants) exec python3 -B "$D/named-mutants.py" "$stage" "$tree" ;;
  premise)
    test "$stage" = M1
    exec python3 -B "$D/named-mutants.py" premise
    ;;
  chrome)
    test "$stage" = M2
    exec python3 -B "$D/chrome.py" "$tree"
    ;;
  *) exit 2 ;;
esac
````

````bash outside.sh
#!/bin/bash
set -euo pipefail
D=$(cd "$(dirname "$0")" && pwd -P)
export S14_BASE_TREE="$D/st-base"
case "$#" in 1|2) ;; *) exit 2 ;; esac

case "$1" in
  all)
    test "$#" -eq 1
    /bin/bash "$D/outside.sh" M1
    /bin/bash "$D/outside.sh" chrome M2
    /bin/bash "$D/outside.sh" M2
    /bin/bash "$D/outside.sh" repo M2
    ;;
  M1|M2)
    test "$#" -eq 1
    for leg in family whole guards; do
      /bin/bash "$D/outside.sh" "$leg" "$1"
    done
    ;;
  family|whole|guards|repo|chrome)
    test "$#" -eq 2
    exec /bin/bash "$D/run-gate.sh" "$1" "$2" "$D/st-$2"
    ;;
  *) exit 2 ;;
esac
````

````bash named-mutants.sh
#!/bin/bash
set -euo pipefail
test "$#" -ge 3
D=$(cd "$(dirname "$0")" && pwd -P)
tree=$1
stage=$2
mode=$3
shift 3
test "$mode" = fast
exec python3 -B "$D/named-mutants.py" "$stage" "$tree" "$@"
````

````python gates.py
"""Paired S14 gates. The Bash entry points select a scratch or controller leg."""
from contextlib import contextmanager
from dataclasses import dataclass, field
import json
import os
from pathlib import Path
import re
import signal
import stat
import subprocess
import sys
import tempfile

S = Path(__file__).resolve().parent
STATE = Path.home() / ".ailang/state/world-iter475"
BASE = Path(os.environ.get("S14_BASE_TREE", str(S / "st-base")))
REAL_HOME = Path.home()
CMD = "cmd/ailang-worldd"
MARKETING = "scripts/marketingcheck"
MODULE = "github.com/sunholo-data/ailang-world/"
TOOL = REAL_HOME / ".pinned-ailang-tools/v0.64.1/ailang"
PIN = REAL_HOME / ".pinned-ailang/v0.64.1/ailang"
ROW271 = {
    "TestCLIAgainstSeToolsDaemon", "TestCLINoGenesisIsNoWorldHead",
    "TestDemoSeedApprovalPacket", "TestDemoSeedEndToEnd",
    "TestDemoSeedManifestReferences", "TestDemoSeedProofStage", "TestDemoSeedReadTestCheck",
    "TestDemoSeedRejectsToolReportRefusals", "TestDemoSeedRosterKindMismatchRefuses",
    "TestDemoSeedWhyNamedLinks", "TestMarketingStillRoutes",
}
TICKET = "TestOperatorHerdrTicketStat"
CLASSIFY = "TestOperatorHerdrLaunchClassification"
FAKE_CHROME = "TestMarketingSupervisorFakeChromeHome"
TICKET_ROWS = ("exact", "foreign-uid", "size-31", "size-33", "mode-0644", "mode-0400", "fifo", "hard-link")
CLASSIFY_ROWS = ("reserved-no-spawn", "unknown-phase", "read-error")
LIVE_HERDR = "TestOperatorHerdrLiveHandoff"
BROKER_GUARD = "TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential"
VERIFY_TIMEOUT_ROW = "TestMissionConfigDefaultFlowIntegration/valid_ledger"
FINISH_CONTROL = "TestEpisodeFinishCredentialsMismatch"
FAST_CMD = ("^TestOperatorHerdr(Unavailable|HandoffAdapter|DispatchTicket|WorkerTicket|"
            "AdoptionTuple|TTYBinding|PaneRun|TerminalFence|TicketStat|LaunchClassification|"
            "ObservationWording|LiveSocketLength|LiveGuard)$")
FAST_MARKETING = "^TestMarketing(KillGroupTolerance|SupervisorFakeChrome(Success|Home|NoFile))$"
DENIED = re.compile(r"(?:bind|listen|connect|openpty|grantpt|sandbox)[^\n]{0,150}"
                    r"(?:operation not permitted|permission denied)", re.I)
TEST = re.compile(r"^func (Test\w+)\(t \*testing\.T\)", re.M)
NAME_PATTERN = {
    "M1": re.compile(r"OperatorHerdr"),
    "M2": re.compile(r"OperatorHerdr|Supervisor|MarketingCapture"),
}


def epoch():
    return int(subprocess.check_output(["/bin/date", "+%s"], text=True, timeout=5))


def make_out(prefix):
    return Path(tempfile.mkdtemp(prefix=prefix + ".", dir=STATE / "plan-scratch"))


def check_socket(path):
    length = len(os.fsencode(path))
    if length > 103:
        raise RuntimeError(f"sockaddr_un path needs {length + 1} bytes, limit 104: {path}")
    print(f"SOCKET_PATH {length}/103 {path}", flush=True)


@contextmanager
def isolated(outside=False, tool=False):
    if not PIN.is_file() or not os.access(PIN, os.X_OK):
        raise RuntimeError(f"missing executable AILANG pin {PIN}")
    cache = STATE / "go-cache"
    cache.mkdir(mode=0o700, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="w475.", dir="/private/tmp" if outside else STATE) as tmp:
        root = Path(tmp)
        if root.resolve(strict=True) != root or stat.S_IMODE(root.stat().st_mode) != 0o700:
            raise RuntimeError(f"want physical private temp root: {root}")
        for name in ("s", "c", "t", "h", "x"):
            (root / name).mkdir(mode=0o700)
        if outside:
            # S13 Window binds one relative name after chdir. No real herdr is enabled.
            check_socket("herdr.sock")
            # Full repo includes broker's AIHostServer (single socket, uint32 temp suffix).
            check_socket(root / "t" / "w-ai-4294967295" / "ai.sock")
        env = {
            "PATH": "/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin",
            "HOME": str(root / "h"), "CFFIXED_USER_HOME": str(root / "h"),
            "XDG_CACHE_HOME": str(root / "x"), "GOTELEMETRYDIR": str(root / "x"),
            "GOPATH": str(REAL_HOME / "go"), "GOMODCACHE": str(REAL_HOME / "go/pkg/mod"),
            "GOCACHE": str(cache), "GOPROXY": "off", "GOFLAGS": "-mod=readonly",
            "GIT_OPTIONAL_LOCKS": "0", "PYTHONDONTWRITEBYTECODE": "1",
            "AILANG_BIN": str(PIN), "WORLD_PKG_AILANG_BIN": str(PIN),
            "WORLD_EXEC_NODE": "/opt/homebrew/bin/node", "WORLD_REQUIRE_SSH_KEYGEN": "1",
            "AILANG_STATE_DIR": str(root / "s"), "AILANG_CACHE_DIR": str(root / "c"),
            "TMPDIR": str(root / "t"), "TERM": "dumb", "LC_ALL": "C",
        }
        if tool:
            if not TOOL.is_file() or not os.access(TOOL, os.X_OK):
                raise RuntimeError(f"missing executable se-tools role pin {TOOL}")
            env["WORLD_TOOL_AILANG_BIN"] = str(TOOL)
        yield env, root


def bounded(argv, cwd, env, log, seconds, sample=None):
    deadline = epoch() + seconds
    print(f"RUN {log.stem} argv={json.dumps(list(map(str, argv)))} cwd={cwd}", flush=True)
    with log.open("wb") as stream:
        child = subprocess.Popen(argv, cwd=cwd, env=env, stdout=stream, stderr=subprocess.STDOUT,
                                 start_new_session=True)
        try:
            if sample is not None:
                sample(deadline, log)
            rc = child.wait(timeout=max(0.01, deadline - epoch()))
        except subprocess.TimeoutExpired:
            stream.write(b"\nBOUND EXCEEDED\n")
            rc = 124
        finally:
            if child.returncode is None:
                try:
                    os.killpg(child.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
                reap_deadline = epoch() + 5
                child.wait(timeout=max(0.01, reap_deadline - epoch()))
    log.with_suffix(".rc").write_text(f"{rc}\n")
    print(f"DONE {log.stem} rc={rc} {log}", flush=True)
    return rc


@dataclass
class Events:
    run: set = field(default_factory=set)
    passed: set = field(default_factory=set)
    failed: set = field(default_factory=set)
    skipped: set = field(default_factory=set)
    packages: dict = field(default_factory=dict)
    output: dict = field(default_factory=dict)


def events(log, rc, outside):
    raw = log.read_text(errors="replace")
    if rc and DENIED.search(raw) and not outside:
        raise RuntimeError(f"UNINFORMATIVE UNDER SANDBOX {log}")
    if rc not in (0, 1) or "panic: test timed out" in raw or "BOUND EXCEEDED" in raw:
        raise RuntimeError(f"invalid Go verdict rc={rc}: {log}")
    seen = Events()
    for line in raw.splitlines():
        try:
            row = json.loads(line)
        except ValueError:
            continue
        action, package = row.get("Action"), row.get("Package", "").removeprefix(MODULE)
        test = row.get("Test")
        if action == "build-fail" or row.get("FailedBuild"):
            raise RuntimeError(f"Go test build error: {log}")
        if test:
            name = (package, test)
            sets = {"run": seen.run, "pass": seen.passed, "fail": seen.failed, "skip": seen.skipped}
            if action in sets:
                sets[action].add(name)
            if action == "output":
                seen.output.setdefault(name, []).append(row.get("Output", ""))
        elif action in ("pass", "fail", "skip") and package:
            seen.packages[package] = action
    unattributed = {pkg for pkg, verdict in seen.packages.items() if verdict == "fail"} - {
        pkg for pkg, _ in seen.failed}
    if not seen.packages or unattributed or (rc == 0) != (not seen.failed):
        raise RuntimeError(f"unattributed Go result: {unattributed}, {log}")
    log.with_suffix(".fails").write_text("".join(f"{p} {t}\n" for p, t in sorted(seen.failed)))
    return seen


def go_test(tree, out, label, args, minutes=5, *, outside=False, tool=False):
    log = out / (label + ".log")
    with isolated(outside, tool) as (env, _):
        if outside and "./" + MARKETING + "/" in args:
            env["WORLD_KILLPG_STRESS"] = "1"  # the existing opt-in row requires real signalling
        rc = bounded(["go", "test", "-count=1", "-json", f"-timeout={minutes}m", *args],
                     tree, env, log, minutes * 60 + 90)
    return events(log, rc, outside)


def require_pass(seen, package, *names):
    missing = {(package, name) for name in names} - seen.passed
    if missing:
        raise RuntimeError(f"required PASS evidence absent: {sorted(missing)}")


def compare(tree, out, label, args, minutes=5, *, outside=False, tool=False,
            allow_empty_base=False, verify_retry=False):
    def one(src, arm):
        name = f"{label}-{arm}"
        result = go_test(src, out, name, args, minutes, outside=outside, tool=tool)
        target = ("host/verifygate", VERIFY_TIMEOUT_ROW)
        if verify_retry and target in result.failed:
            diagnostic = "".join(result.output.get(target, []))
            if "default-flow fixture timed out" in diagnostic and "instrument failure: context deadline exceeded" in diagnostic:
                print(f"INSTRUMENT {name} retained first result of 10s fixture; rerun whole same leg", flush=True)
                result = go_test(src, out, name + "-retry", args, minutes, outside=outside, tool=tool)
        return result

    base, stage = one(BASE, "base"), one(tree, "stage")
    if base.packages.keys() != stage.packages.keys() or not stage.passed or (not base.passed and not allow_empty_base):
        raise RuntimeError(f"{label} empty result or package inventory mismatch")
    known = {(CMD, name) for name in ROW271} if tool else set()
    new = stage.failed - base.failed
    unexpected = {(p, t) for p, t in base.failed if (p, t.split("/")[0]) not in known}
    print(f"PAIRED {label} base_red={len(base.failed)} stage_red={len(stage.failed)} "
          f"new_red={len(new)} cleared={len(base.failed - stage.failed)}", flush=True)
    if new or unexpected:
        raise RuntimeError(f"{label} new={sorted(new)} unreviewed_baseline={sorted(unexpected)}")
    dropped = base.run - stage.run
    if dropped:
        raise RuntimeError(f"{label} baseline test rows not exercised by stage: {sorted(dropped)}")
    return base, stage


def paired_command(tree, out, name, argv, seconds, marker=None):
    for arm, src in (("base", BASE), ("stage", tree)):
        log = out / f"{name}-{arm}.log"
        with isolated() as (env, _):
            rc = bounded(argv, src, env, log, seconds)
        raw = log.read_text(errors="replace")
        if rc and DENIED.search(raw):
            raise RuntimeError(f"UNINFORMATIVE UNDER SANDBOX {log}")
        if rc or (marker and marker not in raw):
            raise RuntimeError(f"{name}-{arm} rejected or missing positive marker: {log}")


def pass_count(label, checks):
    if not checks:
        raise RuntimeError(f"{label} gate had zero checks")
    print(f"{label} PASS count={len(checks)} " + " ".join(checks), flush=True)


def classification_identity(tree):
    path = Path(CMD) / "operator_herdr.go"
    base = (BASE / path).read_bytes()
    stage = (tree / path).read_bytes()
    wired = (b"\tif err := classifyOperatorHerdrLaunch(launch, err); err != nil {\n"
             b"\t\treturn err\n\t}\n")
    head = (b"// classifyOperatorHerdrLaunch returns nil when the hand-off receipt must be checked.\n"
            b"func classifyOperatorHerdrLaunch(launch store.OperatorLaunchSnapshot, err error) error {\n")
    tail = b"\treturn nil\n}\n\nfunc (e serviceEnv) runOperatorHerdrWorker"
    _, separator, body = stage.partition(head)
    moved, terminator, _ = body.partition(tail)
    if (not separator or not terminator or not moved or stage.count(wired) != 1
            or stage.replace(head + moved + b"\treturn nil\n}\n\n", b"", 1)
                    .replace(wired, moved, 1) != base):
        raise RuntimeError("moving the classifier back did not restore the exact pristine production file")
    print("CLASSIFIER_INVERSE_COMPARE rc=0", flush=True)


def fast(tree, out, stage):
    classification_identity(tree)
    checks = ["classifier-inverse-compare"]
    base, cmd = compare(tree, out, "fast-operator", ["-run", FAST_CMD, "./" + CMD + "/"])
    require_pass(base, CMD, TICKET, "TestOperatorHerdrObservationWording/accepted",
                 "TestOperatorHerdrAdoptionTuple/lost-reply-exact-receipt")
    required = [TICKET + "/" + row for row in TICKET_ROWS]
    required += [CLASSIFY + "/" + row for row in CLASSIFY_ROWS]
    required += ["TestOperatorHerdrObservationWording/accepted",
                 "TestOperatorHerdrObservationWording/transport-error",
                 "TestOperatorHerdrAdoptionTuple/lost-reply-exact-receipt"]
    require_pass(cmd, CMD, *required)
    checks.extend(required)
    if stage == "M2":
        base, marketing = compare(tree, out, "fast-marketing",
                                   ["-run", FAST_MARKETING, "./" + MARKETING + "/"])
        require_pass(base, MARKETING, "TestMarketingSupervisorFakeChromeSuccess")
        require_pass(marketing, MARKETING, FAKE_CHROME)
        if (MARKETING, FAKE_CHROME) in base.run:
            raise RuntimeError("pristine marketing baseline unexpectedly contains the new row")
        checks.append(FAKE_CHROME)
    paired_command(tree, out, "build", ["go", "build", "./..."], 900)
    checks.append("build")
    paired_command(tree, out, "verify-ail", ["/bin/bash", "scripts/verify_ail.sh"], 600,
                   "verify gate PASSED:")
    checks.append("verify-ail")
    pass_count(f"FAST {stage}", checks)


def stem_inventory(tree, stage):
    discovered = {}
    for path in tree.rglob("*_test.go"):
        rel = path.relative_to(tree)
        if set(rel.parts) & {".git", ".ailang", ".codex", "testdata", "vendor"}:
            continue
        name = str(rel.parent)
        raw = path.read_text()
        names = {test for test in TEST.findall(raw) if NAME_PATTERN[stage].search(test)}
        if name == MARKETING and stage == "M2" and rel.name == "supervisor_test.go":
            names |= set(TEST.findall(raw))  # includes the KillGroup rows in the touched file
        if names:
            discovered.setdefault(name, set()).update(names)
    if not discovered.get(CMD) or "host/daemon" not in discovered:
        raise RuntimeError("stem inventory is empty or incomplete")
    return discovered


def family(tree, out, stage):
    base = stem_inventory(BASE, stage)
    after = stem_inventory(tree, stage)
    if base.keys() != after.keys():
        raise RuntimeError("family package inventory mismatch")
    checks = []
    for package in sorted(after):
        names = sorted(base[package] | after[package])
        selector = "^(" + "|".join(names) + ")$"
        label = "family-" + package.replace("/", "-")
        left, right = compare(tree, out, label, ["-run", selector, "./" + package + "/"],
                              outside=True)
        for arm, expected, seen in (("base", base[package], left), ("stage", after[package], right)):
            runnable = expected - {LIVE_HERDR}
            require_pass(seen, package, *sorted(runnable))
            if LIVE_HERDR in expected and (package, LIVE_HERDR) not in seen.skipped:
                raise RuntimeError("real herdr gate must stay disabled")
            print(f"FAMILY {stage} {arm} {package} count={len(expected)} selector={selector}", flush=True)
        checks.append(package)
    pass_count(f"FAMILY {stage}", checks)


def whole(tree, out, stage):
    packages = [CMD] if stage == "M1" else [CMD, MARKETING]
    checks = []
    for package in packages:
        for mode, flags in (("plain", []), ("race", ["-race"])):
            name = package.replace("/", "-") + "-whole-" + mode
            result = compare(tree, out, name, [*flags, "./" + package + "/"], 25,
                             outside=True, tool=(package == CMD))
            for seen in result:
                if package == CMD:
                    require_pass(seen, CMD, FINISH_CONTROL)
                    if (CMD, LIVE_HERDR) not in seen.skipped:
                        raise RuntimeError("real herdr gate must stay disabled")
                else:
                    require_pass(seen, MARKETING, "TestMarketingSupervisorFakeChromeSuccess")
            if stage == "M2" and package == MARKETING:
                require_pass(result[1], MARKETING, FAKE_CHROME)
            checks.append(name)
    pass_count(f"WHOLE {stage}", checks)


def outside_guards(tree, out, stage):
    compare(tree, out, "verifygate-whole", ["./host/verifygate/"], 20,
            outside=True, verify_retry=True)
    result = compare(tree, out, "broker-subprocess",
                     ["-run", "^" + BROKER_GUARD + "$", "./host/broker/"], outside=True)
    for seen in result:
        require_pass(seen, "host/broker", BROKER_GUARD)
    pass_count(f"GUARDS {stage}", ["verifygate-whole", "broker-subprocess"])


def repo(tree, out, stage):
    compare(tree, out, "repo-whole-plain", ["-p=2", "./..."], 35, outside=True,
            verify_retry=True)
    pass_count(f"REPO {stage}", ["repo-whole-plain"])


if __name__ == "__main__":
    kind, stage, tree = sys.argv[1:]
    if stage not in ("M1", "M2"):
        raise SystemExit("stage must be M1 or M2")
    work = Path(tree).resolve(strict=True)
    if not (work / "go.mod").is_file() or not (BASE / "go.mod").is_file():
        raise SystemExit("expected nonempty staged and pristine trees")
    functions = dict(fast=fast, family=family, whole=whole, guards=outside_guards, repo=repo)
    functions[kind](work, make_out(kind + "-" + stage), stage)
````

````python snapshot.py
#!/usr/bin/env python3
"""Cumulative snapshot and an exact inventory of product changes."""
import argparse
from hashlib import sha256
import os
from pathlib import Path
import shutil

PLAN_FILES = {
    "design_docs/planned/w-world-address-bar-verbs-v4s14-sprint-plan.md",
    "design_docs/planned/sprint_w-world-address-bar-verbs-v4s14.json",
}
SCRATCH = {".git", ".ailang", ".codex", "__pycache__"}


def inventory(root):
    paths = {}
    for parent, directories, filenames in os.walk(root):
        top = Path(parent)
        for name in sorted(directories + filenames):
            if name in SCRATCH:
                if name in directories:
                    directories.remove(name)
                continue
            path = top / name
            rel = str(path.relative_to(root))
            if rel in PLAN_FILES:
                continue
            if path.is_symlink():
                paths[rel] = ("link", os.readlink(path))
                if name in directories:
                    directories.remove(name)
            elif path.is_file():
                paths[rel] = (path.stat().st_mode & 0o777, sha256(path.read_bytes()).hexdigest())
    if not paths:
        raise RuntimeError(f"empty tree inventory {root}")
    return paths


def compare(base, tree):
    before, after = inventory(base), inventory(tree)
    added = set(after) - set(before)
    deleted = set(before) - set(after)
    modified = {p for p in set(before) & set(after) if before[p] != after[p]}
    return [(("A" if p in added else "M"), p) for p in sorted(added | modified)], sorted(deleted)


def restore(base, snapshot, dest):
    shutil.copytree(base, dest, symlinks=True)
    for path in (snapshot / "DELETED").read_text().splitlines():
        (dest / path).unlink()
    records = (snapshot / "STATUS").read_text().splitlines()
    if not records:
        raise RuntimeError("empty cumulative snapshot")
    for record in records:
        mode, path = record.split(" ", 1)
        if mode not in ("A", "M") or Path(path).is_absolute() or ".." in Path(path).parts:
            raise RuntimeError(f"invalid snapshot record: {record}")
        target = dest / path
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(snapshot / path, target)
    print(f"RESTORE_OK {snapshot.name} count={len(records)}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("base", type=Path)
    parser.add_argument("tree", type=Path)
    parser.add_argument("snapshot", type=Path)
    parser.add_argument("expected", type=Path)
    args = parser.parse_args()
    delta, deleted = compare(args.base, args.tree)
    expected = args.expected.read_text().splitlines()
    actual = sorted([path for _, path in delta] + deleted)
    if not expected or actual != expected:
        raise SystemExit(f"snapshot inventory mismatch: expected {expected}, got {actual}")
    dest = args.snapshot
    dest.mkdir(parents=True, exist_ok=False)
    (dest / "STATUS").write_text("".join(f"{mode} {path}\n" for mode, path in delta))
    (dest / "DELETED").write_text("".join(path + "\n" for path in deleted))
    hashes = []
    for _, path in delta:
        source, copy = args.tree / path, dest / path
        if not source.is_file() or source.is_symlink():
            raise SystemExit(f"S14 patch contract expects a regular file: {path}")
        copy.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source, copy)
        digest = sha256(source.read_bytes()).hexdigest()
        if sha256(copy.read_bytes()).hexdigest() != digest:
            raise SystemExit(f"snapshot byte mismatch {path}")
        hashes.append(f"{digest}  {path}\n")
    if not hashes:
        raise SystemExit("empty snapshot manifest")
    (dest / "MANIFEST.sha256").write_text("".join(hashes))
    print(f"SNAPSHOT_OK {dest.name} files={len(delta)} deleted={len(deleted)}")


if __name__ == "__main__":
    import sys

    if len(sys.argv) == 5 and sys.argv[1] == "restore":
        restore(*map(Path, sys.argv[2:]))
    else:
        main()
````

````python named-mutants.py
"""Compile each identified mutation in a private export and run its exact rows."""
from collections import defaultdict
from contextlib import contextmanager
import json
from pathlib import Path
import shutil
import sys

from gates import (BASE, CMD, MARKETING, MODULE, S, TICKET, TICKET_ROWS, bounded,
                   events, isolated, make_out, pass_count, require_pass)

ROWS = json.loads((S / "named-mutants.json").read_text())


@contextmanager
def edited(tree, edits):
    originals = {}
    try:
        for path, before, after in edits:
            src = tree / path
            original = originals.setdefault(src, src.read_bytes())
            text = src.read_text()
            if before == after or text.count(before) != 1:
                raise RuntimeError(f"mutation anchor must match once: {src}")
            src.write_text(text.replace(before, after, 1))
            if src.read_bytes() == original:
                raise RuntimeError(f"mutation left {src} unchanged")
        yield
    finally:
        for src, original in originals.items():
            src.write_bytes(original)


def compile_test(tree, package, target, out, name):
    with isolated() as (env, _):
        if package == MARKETING:
            script = "../marketing_capture.py"
            if bounded(["python3", "-B", "-c",
                        "import sys; p=sys.argv[1]; compile(open(p,'rb').read(),p,'exec')", script],
                       tree / package, env, out / (name + "-python.log"), 30):
                raise RuntimeError(f"{name} failed to compile Python")
        rc = bounded(["go", "test", "-c", "-o", str(target), "./" + package + "/"],
                     tree, env, out / (name + "-compile.log"), 360)
    if rc or not target.is_file() or target.stat().st_size == 0:
        raise RuntimeError(f"{name} failed to compile Go test binary")


def run(tree, package, target, out, name, row, selector):
    with isolated() as (env, _):
        log = out / (name + ".log")
        rc = bounded(["go", "tool", "test2json", "-p", MODULE + package, str(target),
                      "-test.count=1", "-test.v=test2json", "-test.timeout=35s",
                      "-test.run=" + selector], tree / package, env, log, 50)
    result = events(log, rc, False)
    parts = row.split("/")
    allowed = {(package, "/".join(parts[:i])) for i in range(1, len(parts) + 1)}
    if result.run - allowed or any(test not in allowed for test in result.failed):
        raise RuntimeError(f"{name} executed tests outside {row}: {sorted(result.run - allowed)}")
    if result.skipped:
        raise RuntimeError(f"{name} unexpectedly skipped: {result.skipped}")
    return result


def subrows(item):
    return [{"name": item["name"], "selector": item["selector"]}, *item["also"]]


def main(stage, source, requested):
    rows = [item for item in ROWS if item["stage"] == stage and
            (not requested or item["id"] in requested)]
    ids = {item["id"] for item in rows}
    if not rows or len(ids) != len(rows) or set(requested) - ids:
        raise RuntimeError("empty or duplicate mutation inventory")
    out = make_out("mutants-" + stage)
    work = out / "tree"
    shutil.copytree(source, work, symlinks=True)
    by_package = defaultdict(dict)
    for item in rows:
        by_package[item["pkg"]].update((row["name"], row["selector"]) for row in subrows(item))
    killed, survivors = 0, []
    ledger = out / "mutants.ledger"
    matrix = out / "ticket-matrix.tsv"

    def record(line):
        with ledger.open("a") as stream:
            stream.write(line + "\n")
        print(line, flush=True)

    for package, selected in by_package.items():
        key = package.replace("/", "-")
        for arm, tree in (("base", BASE), ("stage", work)):
            target = out / (arm + "-" + key + ".test")
            compile_test(tree, package, target, out, arm + "-" + key)
            for name, selector in sorted(selected.items()):
                seen = run(tree, package, target, out, arm + "-" + name.replace("/", "-"), name, selector)
                if arm == "base" and name.startswith((TICKET + "/", "TestOperatorHerdrLaunchClassification/",
                                                      "TestMarketingSupervisorFakeChromeHome")):
                    if (package, name) in seen.run or seen.failed:
                        raise RuntimeError(f"{name} expected absent at pristine base")
                    record(f"BASE {name} ABSENT")
                else:
                    require_pass(seen, package, name)
                    record(f"{arm.upper()} {name} PASS")
            target.unlink()

    for item in rows:
        package, id = item["pkg"], item["id"]
        target = out / (id + ".test")
        wanted = {row["name"]: row["selector"] for row in subrows(item)}
        probes = wanted
        if id.startswith("TICKET-"):
            probes = {TICKET + "/" + row: f"^{TICKET}$/^{row}$" for row in TICKET_ROWS}
        with edited(work, item["edits"]):
            compile_test(work, package, target, out, id)
            for name, selector in probes.items():
                seen = run(work, package, target, out, id + "-" + name.replace("/", "-"), name, selector)
                key = (package, name)
                fail_here = key in seen.failed and item["marker"] in "".join(seen.output.get(key, []))
                if key not in seen.run or (seen.failed and not fail_here):
                    raise RuntimeError(f"{id} {name} absent or failed before its named assertion")
                if name in wanted:
                    if fail_here:
                        killed += 1
                        record(f"{id} {name} KILLED")
                    else:
                        require_pass(seen, package, name)
                        survivors.append((id, name))
                        record(f"{id} {name} SURVIVED")
                else:
                    require_pass(seen, package, name)
                if id.startswith("TICKET-"):
                    with matrix.open("a") as stream:
                        print(id, name.split("/")[-1], "KILLED" if fail_here else "PASS", sep="\t", file=stream)
        target.unlink()
    if survivors or killed != sum(len(subrows(item)) for item in rows):
        raise RuntimeError(f"mutants survived: {survivors}")
    ticket_count = sum(item["id"].startswith("TICKET-") for item in rows)
    if ticket_count and len(matrix.read_text().splitlines()) != ticket_count * len(TICKET_ROWS):
        raise RuntimeError("incomplete ticket kill matrix")
    shutil.rmtree(work)
    pass_count(f"MUTANTS {stage}", ["named-kills", "pristine-controls"] +
               (["ticket-matrix"] if ticket_count else []))
    print(f"MUTANT_LEDGER {ledger} kills={killed}", flush=True)


def premise():
    """Repeat the old equivalent mutations against the pristine reachable rows."""
    out = make_out("premise-M1")
    work = out / "tree"
    shutil.copytree(BASE, work, symlinks=True)
    exact = ("TestOperatorHerdrObservationWording/accepted",
             "TestOperatorHerdrObservationWording/transport-error",
             "TestOperatorHerdrAdoptionTuple/lost-reply-exact-receipt")
    for id in ("pristine", "OBS-NOSPAWN-ORDER", "OBS-PHASE"):
        item = next((row for row in ROWS if row["id"] == id), None)
        edits = item["edits"] if item else []
        target = out / (id + ".test")
        with edited(work, edits):
            compile_test(work, CMD, target, out, id)
            for name in exact:
                selector = "/".join(f"^{part}$" for part in name.split("/"))
                seen = run(work, CMD, target, out, id + "-" + name.replace("/", "-"), name, selector)
                require_pass(seen, CMD, name)
                print(f"PREMISE {id} {name} PASS", flush=True)
        target.unlink()
    shutil.rmtree(work)
    pass_count("PREMISE M1", ["pristine", "NoSpawn-order-equivalent", "phase-equivalent"])


if __name__ == "__main__":
    if sys.argv[1:] == ["premise"]:
        premise()
    else:
        stage, tree, *requested = sys.argv[1:]
        main(stage, Path(tree).resolve(strict=True), requested)
````

````json named-mutants.json
[
  {
    "stage": "M1",
    "id": "TICKET-HAPPY",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrTicketStat/exact",
    "selector": "^TestOperatorHerdrTicketStat$/^exact$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Reject the exact ticket.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "return st.Mode().IsRegular()",
        "return false && st.Mode().IsRegular()"
      ]
    ],
    "marker": "ticket stat predicate accepted=",
    "also": [],
    "diff_anchor": "existing ticket predicate"
  },
  {
    "stage": "M1",
    "id": "TICKET-UID",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrTicketStat/foreign-uid",
    "selector": "^TestOperatorHerdrTicketStat$/^foreign-uid$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Remove the UID clause while keeping uid referenced.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "int(st.Sys().(*syscall.Stat_t).Uid) == uid && ",
        ""
      ]
    ],
    "marker": "ticket stat predicate accepted=",
    "also": [],
    "diff_anchor": "existing ticket predicate"
  },
  {
    "stage": "M1",
    "id": "TICKET-SIZE",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrTicketStat/size-31",
    "selector": "^TestOperatorHerdrTicketStat$/^size-31$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Remove only the size clause, judge P3.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "st.Size() == 32 &&\n\t\t",
        ""
      ]
    ],
    "marker": "ticket stat predicate accepted=",
    "also": [
      {
        "name": "TestOperatorHerdrTicketStat/size-33",
        "selector": "^TestOperatorHerdrTicketStat$/^size-33$"
      }
    ],
    "diff_anchor": "existing ticket predicate"
  },
  {
    "stage": "M1",
    "id": "TICKET-PERM",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrTicketStat/mode-0644",
    "selector": "^TestOperatorHerdrTicketStat$/^mode-0644$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Remove only the permissions clause.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "st.Mode().Perm() == 0600 && ",
        ""
      ]
    ],
    "marker": "ticket stat predicate accepted=",
    "also": [
      {
        "name": "TestOperatorHerdrTicketStat/mode-0400",
        "selector": "^TestOperatorHerdrTicketStat$/^mode-0400$"
      }
    ],
    "diff_anchor": "existing ticket predicate"
  },
  {
    "stage": "M1",
    "id": "TICKET-KIND",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrTicketStat/fifo",
    "selector": "^TestOperatorHerdrTicketStat$/^fifo$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Remove only IsRegular, judge P4.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "st.Mode().IsRegular() && ",
        ""
      ]
    ],
    "marker": "ticket stat predicate accepted=",
    "also": [],
    "diff_anchor": "existing ticket predicate"
  },
  {
    "stage": "M1",
    "id": "TICKET-NLINK",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrTicketStat/hard-link",
    "selector": "^TestOperatorHerdrTicketStat$/^hard-link$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Remove only the one-link requirement.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        " && st.Sys().(*syscall.Stat_t).Nlink == 1",
        ""
      ]
    ],
    "marker": "ticket stat predicate accepted=",
    "also": [],
    "diff_anchor": "existing ticket predicate"
  },
  {
    "stage": "M1",
    "id": "OBS-NOSPAWN-ORDER",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrLaunchClassification/reserved-no-spawn",
    "selector": "^TestOperatorHerdrLaunchClassification$/^reserved-no-spawn$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Check NoSpawn after reserved, judge M2f.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "\tif err != nil || launch.NoSpawn {\n\t\treturn errOperatorHerdrUncertain\n\t}\n\tif launch.Phase == \"reserved\" {\n\t\treturn errOperatorHerdrPending\n\t}\n",
        "\tif err != nil {\n\t\treturn errOperatorHerdrUncertain\n\t}\n\tif launch.Phase == \"reserved\" {\n\t\treturn errOperatorHerdrPending\n\t}\n\tif launch.NoSpawn {\n\t\treturn errOperatorHerdrUncertain\n\t}\n"
      ]
    ],
    "marker": "want the uncertain sentinel",
    "also": [],
    "diff_anchor": "M1 helper body"
  },
  {
    "stage": "M1",
    "id": "OBS-PHASE",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrLaunchClassification/unknown-phase",
    "selector": "^TestOperatorHerdrLaunchClassification$/^unknown-phase$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Omit the observed-phase guard, judge M2h.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "\tif launch.Phase != \"observed\" {\n\t\treturn errOperatorHerdrUncertain\n\t}\n",
        ""
      ]
    ],
    "marker": "want the uncertain sentinel",
    "also": [],
    "diff_anchor": "M1 helper body"
  },
  {
    "stage": "M1",
    "id": "OBS-READ-ERR",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrLaunchClassification/read-error",
    "selector": "^TestOperatorHerdrLaunchClassification$/^read-error$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Ignore a failed store read with an observed record.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if err != nil || launch.NoSpawn {",
        "if launch.NoSpawn {"
      ]
    ],
    "marker": "want the uncertain sentinel",
    "also": [],
    "diff_anchor": "M1 helper body"
  },
  {
    "stage": "M1",
    "id": "OBS-WIRING",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrObservationWording/accepted",
    "selector": "^TestOperatorHerdrObservationWording$/^accepted$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Ignore the classifier return and proceed to receipt lookup.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if err := classifyOperatorHerdrLaunch(launch, err); err != nil {",
        "if err := classifyOperatorHerdrLaunch(launch, err); err != nil && false {"
      ]
    ],
    "marker": "hand-off log =",
    "also": [],
    "diff_anchor": "M1 observeOperatorHerdr caller"
  },
  {
    "stage": "M1",
    "id": "OBS-RESERVED",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrObservationWording/accepted",
    "selector": "^TestOperatorHerdrObservationWording$/^accepted$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Return uncertainty instead of pending for a successful reserved read.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if launch.Phase == \"reserved\" {\n\t\treturn errOperatorHerdrPending",
        "if launch.Phase == \"reserved\" {\n\t\treturn errOperatorHerdrUncertain"
      ]
    ],
    "marker": "hand-off log =",
    "also": [],
    "diff_anchor": "M1 helper body"
  },
  {
    "stage": "M1",
    "id": "OBS-TRANSPORT",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrObservationWording/transport-error",
    "selector": "^TestOperatorHerdrObservationWording$/^transport-error$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Leave a reserved launch pending after a failed pane run.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if runErr != nil && errors.Is(observed, errOperatorHerdrPending) {",
        "if runErr != nil && false {"
      ]
    ],
    "marker": "hand-off log =",
    "also": [],
    "diff_anchor": "existing one-shot caller"
  },
  {
    "stage": "M1",
    "id": "OBS-ADOPTION",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrAdoptionTuple/lost-reply-exact-receipt",
    "selector": "^TestOperatorHerdrAdoptionTuple$/^lost-reply-exact-receipt$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Discard a verified receipt after a failed pane transport.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if runErr != nil && errors.Is(observed, errOperatorHerdrPending) {",
        "if runErr != nil {"
      ]
    ],
    "marker": "lost reply with an exact receipt:",
    "also": [],
    "diff_anchor": "existing one-shot caller"
  },
  {
    "stage": "M1",
    "id": "OBS-READ-ONCE",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrObservationWording/accepted",
    "selector": "^TestOperatorHerdrObservationWording$/^accepted$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Perform a second observation after the single dispatch.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "observed := observeOperatorHerdr(ctx, job, call)",
        "observed := observeOperatorHerdr(ctx, job, call)\n\t_ = observeOperatorHerdr(ctx, job, call)"
      ]
    ],
    "marker": "want one run then one snapshot",
    "also": [],
    "diff_anchor": "existing one-shot caller"
  },
  {
    "stage": "M2",
    "id": "CHROME-ENV-FORWARD",
    "pkg": "scripts/marketingcheck",
    "name": "TestMarketingSupervisorFakeChromeHome",
    "selector": "^TestMarketingSupervisorFakeChromeHome$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Discard the shot-specific env in the common spawn boundary.",
    "edits": [
      [
        "scripts/marketing_capture.py",
        "start_new_session=True, env=env)",
        "start_new_session=True, env=None)"
      ]
    ],
    "marker": "Chrome child CFFIXED_USER_HOME =",
    "also": [],
    "diff_anchor": "M2 spawn forwards env"
  },
  {
    "stage": "M2",
    "id": "CHROME-CFFIXED",
    "pkg": "scripts/marketingcheck",
    "name": "TestMarketingSupervisorFakeChromeHome",
    "selector": "^TestMarketingSupervisorFakeChromeHome$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Leave the inherited CFFIXED_USER_HOME in the shot environment.",
    "edits": [
      [
        "scripts/marketing_capture.py",
        "env={**os.environ, 'CFFIXED_USER_HOME': profile}",
        "env=os.environ"
      ]
    ],
    "marker": "Chrome child CFFIXED_USER_HOME =",
    "also": [],
    "diff_anchor": "M2 shot builds env"
  },
  {
    "stage": "M2",
    "id": "CHROME-HOME",
    "pkg": "scripts/marketingcheck",
    "name": "TestMarketingSupervisorFakeChromeHome",
    "selector": "^TestMarketingSupervisorFakeChromeHome$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Relocate HOME with CFFIXED_USER_HOME.",
    "edits": [
      [
        "scripts/marketing_capture.py",
        "env={**os.environ, 'CFFIXED_USER_HOME': profile}",
        "env={**os.environ, 'CFFIXED_USER_HOME': profile, 'HOME': profile}"
      ]
    ],
    "marker": "Chrome child HOME and profile =",
    "also": [],
    "diff_anchor": "M2 shot builds env"
  },
  {
    "stage": "M2",
    "id": "CHROME-PRISTINE",
    "pkg": "scripts/marketingcheck",
    "name": "TestMarketingSupervisorFakeChromeHome",
    "selector": "^TestMarketingSupervisorFakeChromeHome$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Run the new fake row with the pristine Python implementation.",
    "edits": [
      [
        "scripts/marketing_capture.py",
        "def spawn(argv: list[str], log, *, env: dict[str, str] | None = None) -> subprocess.Popen:\n    # Inherit the caller environment unless a child has an explicit override.\n    return subprocess.Popen(argv, stdin=subprocess.DEVNULL, stdout=log, stderr=log,\n                            start_new_session=True, env=env)\n\n\n",
        "def spawn(argv: list[str], log) -> subprocess.Popen:\n    # Inherit HOME and the rest of the environment; never inherit interactive input.\n    return subprocess.Popen(argv, stdin=subprocess.DEVNULL, stdout=log, stderr=log,\n                            start_new_session=True)\n\n\n"
      ],
      [
        "scripts/marketing_capture.py",
        "    with tempfile.TemporaryDirectory(prefix='marketing-chrome-') as temp_profile, \\\n            tempfile.TemporaryFile() as log:\n        profile = str(Path(temp_profile).resolve())\n        argv = [args.chrome, '--headless=new', '--no-first-run',\n                '--no-default-browser-check', '--disable-background-networking',\n                f'--user-data-dir={profile}', f'--screenshot={path}',\n                f'--window-size={args.width},{args.height}',\n                '--force-device-scale-factor=1', '--lang=en-US',\n                '--blink-settings=preferredColorScheme=' + ('0' if args.scheme == 'dark' else '1'),\n                args.url]\n        # macOS Chrome uses this override for Library writes and still inherits HOME.\n        process = spawn(argv, log, env={**os.environ, 'CFFIXED_USER_HOME': profile})\n",
        "    with tempfile.TemporaryDirectory(prefix='marketing-chrome-') as profile, \\\n            tempfile.TemporaryFile() as log:\n        argv = [args.chrome, '--headless=new', '--no-first-run',\n                '--no-default-browser-check', '--disable-background-networking',\n                f'--user-data-dir={Path(profile).resolve()}', f'--screenshot={path}',\n                f'--window-size={args.width},{args.height}',\n                '--force-device-scale-factor=1', '--lang=en-US',\n                '--blink-settings=preferredColorScheme=' + ('0' if args.scheme == 'dark' else '1'),\n                args.url]\n        process = spawn(argv, log)\n"
      ]
    ],
    "marker": "Chrome child CFFIXED_USER_HOME =",
    "also": [],
    "diff_anchor": "both M2 production hunks (pristine overlay)"
  }
]
````

````python chrome.py
"""Controller-only marketing A/B. The browser wrapper also checks private paths."""
from hashlib import sha256
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
import plistlib
import signal
import stat
import subprocess
import sys
import threading
import time
import uuid

from gates import BASE, S, bounded, check_socket, epoch, isolated, make_out, pass_count

CHROME = Path("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")
HTML = b"""<!doctype html><meta charset=utf-8><title>S14 marketing capture probe</title>
<style>html{min-height:100%;background:linear-gradient(to right,#186c48 50%,#643bc4 50%)}</style>"""


def json_file(path, data):
    temporary = path.with_suffix(".tmp")
    temporary.write_text(json.dumps(data, indent=2) + "\n")
    temporary.replace(path)


def library_files(home):
    library = home / "Library"
    if not library.exists():
        return []

    def fail(error):
        raise error

    return sorted(str((Path(parent) / name).relative_to(home))
                  for parent, directories, files in os.walk(library, onerror=fail)
                  for name in files + [name for name in directories if (Path(parent) / name).is_symlink()])


def crashpad_or_rlz(paths):
    return [p for p in paths if p.startswith("Library/Application Support/Google/Chrome/")
            and p.endswith(("/Crashpad/settings.dat", "/RlzStore.plist", "/flockfile"))]


def run_wrapper(argv):
    root, out = Path(os.environ["S14_PROBE_ROOT"]), Path(os.environ["S14_PROBE_OUT"])
    home, fixed = Path(os.environ["HOME"]), Path(os.environ["CFFIXED_USER_HOME"])
    profiles = [Path(arg.split("=", 1)[1]) for arg in argv if arg.startswith("--user-data-dir=")]
    if len(profiles) != 1:
        raise RuntimeError("expected exactly one shot profile")
    profile = profiles[0]
    if (root.resolve(strict=True) != root or root.parent != Path("/private/tmp") or home != root / "h"
            or profile.parent != root / "t" or not profile.name.startswith("marketing-chrome-")
            or fixed not in (root / "outer", profile)):
        raise RuntimeError("Chrome escape from the private arm layout")
    for path in (root, home, fixed, profile):
        info = path.stat()
        if path.resolve(strict=True) != path or info.st_uid != os.getuid() or stat.S_IMODE(info.st_mode) != 0o700:
            raise RuntimeError(f"unsafe probe directory: {path}")
    check_socket(profile / "SingletonSocket")
    check_socket(root / "t/.com.google.Chrome.XXXXXX/SingletonSocket")
    json_file(out / "child.json", {"home": str(home), "fixed": str(fixed), "profile": str(profile),
                                  "wrapper": os.getpid(), "pgid": os.getpgrp()})
    deadline = epoch() + 26
    with (out / "browser.log").open("wb") as stream:
        child = subprocess.Popen([str(CHROME), "--use-mock-keychain", *argv],
                                 stdin=subprocess.DEVNULL, stdout=stream, stderr=stream)
        try:
            rc = child.wait(timeout=max(0.01, deadline - epoch()))
        except subprocess.TimeoutExpired:
            child.kill()
            reap_deadline = epoch() + 3
            child.wait(timeout=max(0.01, reap_deadline - epoch()))
            rc = 124
    json_file(out / "private-library.json", library_files(profile))
    return rc


def process_table():
    raw = subprocess.check_output(["/bin/ps", "-axww", "-o", "pid=", "-o", "ppid=", "-o", "pgid=",
                                   "-o", "lstart=", "-o", "command="], text=True, timeout=5)
    result = {}
    for line in raw.splitlines():
        fields = line.split(None, 8)
        if len(fields) == 9 and all(part.isdigit() for part in fields[:3]):
            result[int(fields[0])] = (int(fields[1]), int(fields[2]), " ".join(fields[3:8]), fields[8])
    if not result:
        raise RuntimeError("empty process census")
    return result


def census(table, root, discovered, browsers):
    profile_prefix = "--user-data-dir=" + str(root / "t") + "/"
    tags = (str(root / "outer") + "/", str(root / "t") + "/")
    groups = {pgid for parent, pgid, birth, cmd in table.values()
              if profile_prefix in cmd and (cmd.startswith(str(CHROME) + " ") or "chrome.py wrapper" in cmd)}
    for pid, (parent, pgid, birth, cmd) in table.items():
        chrome = cmd.startswith(str(CHROME) + " ") and profile_prefix in cmd
        if chrome:
            browsers[pid] = birth
        if chrome or pgid in groups or any(tag in cmd and ("Chrome" in cmd or "crashpad" in cmd) for tag in tags):
            discovered[pid] = birth
    # Cover children with argv that do not repeat the tag.
    while True:
        added = {pid: birth for pid, (parent, _, birth, _) in table.items()
                 if parent in discovered and parent in table and table[parent][2] == discovered[parent]
                 and pid not in discovered}
        if not added:
            break
        discovered.update(added)


def capture_response(log):
    try:
        row = json.loads(log.read_text())
    except json.JSONDecodeError:
        return None
    if isinstance(row, dict) and isinstance(row.get("verdict"), str):
        return row
    return None


def shot_one(arm, src, out, env, root):
    outer, home = root / "outer", root / "h"
    outer.mkdir(mode=0o700)
    env.update(CFFIXED_USER_HOME=str(outer), S14_PROBE_ROOT=str(root), S14_PROBE_OUT=str(out),
               S14_PROBE_DRIVER=str(S / "chrome.py"))
    wrapper = root / "chrome"
    wrapper.write_text('#!/bin/bash\nset -euo pipefail\n'
                       'exec python3 -B "$S14_PROBE_DRIVER" wrapper "$@" '
                       '>"$S14_PROBE_OUT/wrapper.log" 2>&1\n')
    wrapper.chmod(0o700)
    for target in (home, outer):
        if library_files(target):
            raise RuntimeError(f"dirty initial library census: {target}")

    path = "/s14-capture/" + uuid.uuid4().hex

    class Handler(BaseHTTPRequestHandler):
        def log_message(self, *_):
            pass

        def do_GET(self):
            if self.path != path:
                self.send_error(404)
                return
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.send_header("Content-Length", str(len(HTML)))
            self.send_header("Cache-Control", "no-store")
            self.end_headers()
            self.wfile.write(HTML)
            json_file(out / "http.json", {"method": "GET", "path": self.path, "status": 200})

    server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    server.timeout = 0.1
    stop = threading.Event()
    server_deadline = epoch() + 57

    def serve():
        while not stop.is_set() and epoch() < server_deadline:
            server.handle_request()

    def sample(deadline, log):
        while epoch() < deadline:
            census(process_table(), root, discovered, browsers)
            if capture_response(log) is not None:
                return
            time.sleep(0.10)
        raise RuntimeError(f"shot verdict artifact absent at deadline: {log}")

    thread = threading.Thread(target=serve, daemon=True)
    thread.start()
    discovered, browsers = {}, {}
    log, png = out / "capture.log", out / "page.png"
    url = f"http://127.0.0.1:{server.server_port}{path}"
    try:
        rc = bounded(["python3", "-B", "scripts/marketing_capture.py", "shot", "--chrome", str(wrapper),
                      "--url", url, "--out", str(png), "--width", "320", "--height", "240"],
                     src, env, log, 45, sample=sample)
    finally:
        stop.set()
        deadline = epoch() + 3
        thread.join(timeout=max(0.01, deadline - epoch()))
        if thread.is_alive():
            raise RuntimeError("HTTP probe listener did not stop")
        server.server_close()
        # The shot finished emitting its verdict. Take a final census after a fixed drain.
        drain = epoch() + 3
        while epoch() < drain:
            census(process_table(), root, discovered, browsers)
            time.sleep(0.1)
        table = process_table()
        census(table, root, discovered, browsers)
        survivors = {pid: birth for pid, birth in discovered.items() if pid in table and table[pid][2] == birth}
        json_file(out / "processes.json", {"browser_pids": browsers, "owned_pids": discovered,
                                          "remaining_pids": survivors})
        # Clean up only the processes identified by this arm and still at their original birth.
        for pid, birth in survivors.items():
            current = process_table().get(pid)
            if current is not None and current[2] == birth:
                try:
                    os.kill(pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
        if survivors:
            raise RuntimeError(f"owned fixture processes survived: {survivors}")
    status = capture_response(log)
    if rc or not status or status["verdict"] != "ok" or not browsers:
        raise RuntimeError(f"{arm} did not complete a witnessed Chrome screenshot: {log}")
    if json.loads((out / "http.json").read_text()) != {"method": "GET", "path": path, "status": 200}:
        raise RuntimeError(f"{arm} lacked the exact loopback navigation")

    child = json.loads((out / "child.json").read_text())
    login, inherited = library_files(home), library_files(outer)
    private = json.loads((out / "private-library.json").read_text())
    json_file(out / "libraries.json", {"login": login, "inherited_cffixed": inherited, "shot": private})
    profile = Path(child["profile"])
    if child["home"] != str(home) or login or os.path.lexists(profile):
        raise RuntimeError(f"{arm} changed HOME, wrote into its Library, or retained its profile")
    pixel_log = out / "pixel.log"
    if (bounded(["go", "run", str(S / "chrome-pixel.go"), str(png)], src, env, pixel_log, 120)
            or "FIXTURE_RASTER_OK" not in pixel_log.read_text()):
        raise RuntimeError(f"{arm} lacked the fixture raster: {pixel_log}")

    if arm == "base":
        if child["fixed"] != str(outer) or not crashpad_or_rlz(inherited):
            raise RuntimeError("missing positive baseline leak into synthetic ~/Library; N2 unresolved")
        return "BASE_LEAK_DETECTED"
    if child["fixed"] != str(profile) or inherited or not crashpad_or_rlz(private):
        raise RuntimeError("stage did not move the positive write into the private profile; N2 unresolved")
    return "STAGE_OUTER_HOME_CLEAN"


def chrome_identity():
    metadata = CHROME.parent.parent / "Info.plist"
    with metadata.open("rb") as stream:
        version = plistlib.load(stream)["CFBundleShortVersionString"]
    return {"path": str(CHROME), "version": version, "sha256": sha256(CHROME.read_bytes()).hexdigest()}


def main(tree):
    if sys.platform != "darwin" or not CHROME.is_file() or not os.access(CHROME, os.X_OK):
        raise RuntimeError("PENDING-OUTSIDE installed macOS Google Chrome required")
    out = make_out("chrome-M2")
    identity = chrome_identity()
    json_file(out / "browser.json", identity)
    checks = []
    for i, arms in enumerate((("base", "stage"), ("stage", "base"), ("base", "stage")), 1):
        for arm in arms:
            label = f"{i}-{arm}"
            data = out / label
            data.mkdir()
            with isolated(outside=True) as (env, root):
                src = BASE if arm == "base" else tree
                result = shot_one(arm, src, data, env, root)
            if chrome_identity() != identity:
                raise RuntimeError("installed Chrome changed during A/B")
            print(f"{label} {result} NAVIGATION_AND_RASTER_OK {data}", flush=True)
            checks.append(label)
    pass_count("CHROME M2", checks)


if __name__ == "__main__":
    if sys.argv[1] == "wrapper":
        raise SystemExit(run_wrapper(sys.argv[2:]))
    main(Path(sys.argv[1]).resolve(strict=True))
````

````go chrome-pixel.go
package main

import (
	"fmt"
	"image/png"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		panic("expected a single screenshot")
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		panic(err)
	}
	if im.Bounds().Dx() != 320 || im.Bounds().Dy() != 240 {
		panic(im.Bounds())
	}
	for _, probe := range []struct {
		x, y int
		rgb  [3]int
	}{
		{40, 100, [3]int{24, 108, 72}},
		{280, 100, [3]int{100, 59, 196}},
	} {
		r, g, b, a := im.At(probe.x, probe.y).RGBA()
		for i, value := range []uint32{r, g, b} {
			delta := int(value>>8) - probe.rgb[i]
			if delta < -6 || delta > 6 || a != 65535 {
				panic(fmt.Sprintf("fixture raster mismatch at (%d,%d), rgba=%d,%d,%d,%d",
					probe.x, probe.y, r>>8, g>>8, b>>8, a>>8))
			}
		}
	}
	fmt.Println("FIXTURE_RASTER_OK samples=2 dimensions=320x240")
}
````

````text stem-list-M1
cmd/ailang-worldd TestOperatorHerdrAdoptionTuple
cmd/ailang-worldd TestOperatorHerdrDispatchTicket
cmd/ailang-worldd TestOperatorHerdrHandoffAdapter
cmd/ailang-worldd TestOperatorHerdrLaunchClassification
cmd/ailang-worldd TestOperatorHerdrLiveGuard
cmd/ailang-worldd TestOperatorHerdrLiveHandoff
cmd/ailang-worldd TestOperatorHerdrLiveSocketLength
cmd/ailang-worldd TestOperatorHerdrObservationWording
cmd/ailang-worldd TestOperatorHerdrPaneRun
cmd/ailang-worldd TestOperatorHerdrTTYBinding
cmd/ailang-worldd TestOperatorHerdrTerminalFence
cmd/ailang-worldd TestOperatorHerdrTicketStat
cmd/ailang-worldd TestOperatorHerdrUnavailable
cmd/ailang-worldd TestOperatorHerdrWindow
cmd/ailang-worldd TestOperatorHerdrWorkerTicket
host/daemon TestOperatorHerdrSurface
host/store TestOperatorHerdrAdmission
host/store TestOperatorHerdrHandoff
host/store TestOperatorHerdrReviewAbsent
host/surfacepage TestOperatorHerdrBar
````

````text stem-list-M2
cmd/ailang-worldd TestOperatorHerdrAdoptionTuple
cmd/ailang-worldd TestOperatorHerdrDispatchTicket
cmd/ailang-worldd TestOperatorHerdrHandoffAdapter
cmd/ailang-worldd TestOperatorHerdrLaunchClassification
cmd/ailang-worldd TestOperatorHerdrLiveGuard
cmd/ailang-worldd TestOperatorHerdrLiveHandoff
cmd/ailang-worldd TestOperatorHerdrLiveSocketLength
cmd/ailang-worldd TestOperatorHerdrObservationWording
cmd/ailang-worldd TestOperatorHerdrPaneRun
cmd/ailang-worldd TestOperatorHerdrTTYBinding
cmd/ailang-worldd TestOperatorHerdrTerminalFence
cmd/ailang-worldd TestOperatorHerdrTicketStat
cmd/ailang-worldd TestOperatorHerdrUnavailable
cmd/ailang-worldd TestOperatorHerdrWindow
cmd/ailang-worldd TestOperatorHerdrWorkerTicket
cmd/ailang-worldd TestOperatorSupervisorCap
host/daemon TestMarketingCaptureInventoryMutation
host/daemon TestOperatorHerdrSurface
host/store TestOperatorHerdrAdmission
host/store TestOperatorHerdrHandoff
host/store TestOperatorHerdrReviewAbsent
host/surfacepage TestOperatorHerdrBar
scripts/marketingcheck TestMarketingCaptureFakeChromeSixShots
scripts/marketingcheck TestMarketingCapturePassFakeChrome
scripts/marketingcheck TestMarketingKillGroupStress
scripts/marketingcheck TestMarketingKillGroupTolerance
scripts/marketingcheck TestMarketingSupervisorFakeChromeHome
scripts/marketingcheck TestMarketingSupervisorFakeChromeNoFile
scripts/marketingcheck TestMarketingSupervisorFakeChromeSuccess
scripts/marketingcheck TestMarketingSupervisorFakeChromeTimeoutKillsGroup
scripts/marketingcheck TestMarketingSupervisorFakeDaemonCleanup
````

