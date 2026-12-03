# V4 S15 sprint plan — Address-bar verbs, queue row 243

Iteration 476, planner codex:gpt-6.2-sol. The detached base is `40937a5d6643bc20a99640ab4c654032020d867f` (`origin/dev`). S14 landed in PR #804 at `34bcddfa`. D-WORLD-119 = A is resolved.

## Scope

V4 §8 S1–S12 is complete. S15 closes the carries from iteration 475’s judge report (PASS 88) at `$HOME/.ailang/state/world-iter475/evaluator-r1.md`. This is the last carry sprint for row 243 V4. Log subsequent non-blocking findings under D-WORLD-109 (2). The pending-versus-failed-worker note stays in the iteration record. The single-observation contract is from [V4 §4.4](w-world-address-bar-verbs-v4.md#44-interactive-hand-off) and [S12 M2](w-world-address-bar-verbs-v4s12-sprint-plan.md#m2--window-tty-and-verbatim-runbook), exercised by `TestOperatorHerdrWindow`. E4 requires stop or adoption from the exact receipt and uncertainty on ambiguity.

## M1 — Chrome version confinement and carry tests

| Carry | Compiled change and evidence |
|---|---|
| C1 | `chrome_version()` gives the child a fresh, canonical `CFFIXED_USER_HOME` in a `TemporaryDirectory`, through the same `spawn` used by shots. It copies the inherited environment, preserves HOME, and removes the private directory on exit. The fake invokes the public `chrome-version` CLI twice, records its actual environment, and checks both runs get distinct live directories that are removed afterward. Existing version parsing, deadline and process-group handling stay on the same path. |
| C2 | `host/store/operator_launch.go` returns the decoded snapshot and error together. After SQL scan and receipt decode, an observed `launched` row with version 2 falls through to `ErrOperatorConflict`. The new `TestOperatorHerdrAdoptionTuple/launch-read-conflict` uses that real SQLite path with both receipts intact and confirms the snapshot is observed, carries the exact receipt and has a non-nil conflict. The production observer returns uncertainty. Q5f instead adopts and returns nil. The fake callback only answers the metadata snapshot. |
| C3 | The existing shot test now puts a symlink in TMPDIR. Stage passes with both child paths rooted at the physical directory. Q3f passes the alias in both `CFFIXED_USER_HOME` and `--user-data-dir`, and the child's recorded path fails the physical-directory assertion. This measures the canonical path passed to Chrome. |
| C4 | Correct the S14 scope paragraph to attribute one observation to V4 §4.4 and S12, and cite E4 for exact receipt recovery. See Appendix P for the docs-only hunk. |

One milestone, 63 changed lines across four paths. The production change is the single `chrome_version()` hunk in `scripts/marketing_capture.py`. Fixture scripts, symlink, database edits and logs are generated in private temporary directories. There are zero new tracked fixture files. `.gitignore` matches `*.out`. The existing `cmd/ailang-worldd/testdata/herdr-e4/missing.out` is tracked at the base. No `git add -f` is needed.

## Named rows and mutations

| Exact row | Mutant | Assertion |
|---|---|---|
| `TestMarketingSupervisorFakeChromeVersionHome` | `VERSION-INHERITED` | Revert the sole production hunk. The child's actual override must be a live version-specific directory in TMPDIR. |
| `TestMarketingSupervisorFakeChromeVersionHome` | `VERSION-HOME` | The child's actual HOME must equal the caller's HOME. |
| `TestMarketingSupervisorFakeChromeVersionHome` | `VERSION-LEAK` | Skip removal of the version-specific directory. The private home must be gone when the CLI exits. |
| `TestOperatorHerdrAdoptionTuple/launch-read-conflict` | `Q5f` | Replace `classifyOperatorHerdrLaunch(launch, err)` with `classifyOperatorHerdrLaunch(launch, nil)`. The observer must return the uncertain sentinel. |
| `TestMarketingSupervisorFakeChromeHome` | `Q3f` | Replace `profile = str(Path(temp_profile).resolve())` with `profile = temp_profile`. The child's paths must name the physical shot profile even through the TMPDIR alias. |
| Real Chrome version A/B | `VERSION-INHERITED` (pristine arm) | Base forwards the synthetic outer CFFIXED home. Stage forwards a private home, removes it and leaves both outer Libraries empty. Both arms return the same accepted version. **PENDING-OUTSIDE**. |

`bash "$S/named-mutants.sh" M1` uses the compiled edits in `named-mutants.json`. It compiles and runs the same exact Go selector on base, stage and each mutated stage. The two new rows are absent at base, and the shot row passes there. The mutated test must reach and fail its named assertion. The script records `KILLED` or `SURVIVED` in its ledger and rejects build failures, skips, unexpected selectors and off-target failures. In the rehearsal all five were killed. `mutants.disposition.ledger` and `mutants-rehearsal.log` are under `$S`.

## Paired acceptance

Set `S="$HOME/.ailang/state/world-iter476/plan-scratch"`. `$S/st-base` is a pristine git archive of the pinned HEAD. `$S/st-M1` is the cumulative stage, checked byte-for-byte against the applied snapshot. Each command runs with its own synthetic HOME, AILANG state and cache. Both `AILANG_BIN` and `WORLD_PKG_AILANG_BIN` point to the real account’s `$HOME/.pinned-ailang/v0.64.1/ailang`, resolved before changing HOME. Go uses the real account’s GOPATH and GOMODCACHE and the scratch-local Go build cache. The gate pins Go 1.26.6 from the local toolchain cache.

| Leg | Paired command and evidence |
|---|---|
| Commit gate | `bash "$S/pre-commit.sh" M1 "$WT"` with the applied commit tree at `WT`. The extracted gate runs the three named rows above, `go build ./...` and `bash scripts/verify_ail.sh` against base and candidate. |
| Whole affected suites | `bash "$S/outside.sh" M1` runs unfiltered `go test -count=1 ./cmd/ailang-worldd/` and `go test -count=1 ./scripts/marketingcheck/`, each plain and with `-race`. **PENDING-OUTSIDE** for the socket and listener fixtures. |
| Touched family | The same `outside.sh M1` runs every test with `MarketingCapture`, `Supervisor`, or `OperatorHerdr` in its name, plus all tests declared in the two edited test files. Discovery is repo-wide (31 pristine and 32 stage names across five packages). Each selected name must appear in both arms where it exists. The live Herdr row must skip. **PENDING-OUTSIDE**. |
| Repo guards | The same `outside.sh M1` pairs `go test -count=1 ./host/verifygate/` and `go test -count=1 -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/`. **PENDING-OUTSIDE**. |
| Whole repo | `bash "$S/outside.sh" repo M1` pairs `go test -count=1 -p=2 ./...`. The archive lacks Git metadata, so for the exact `git -C ARM ls-files -z` query the read-only wrapper supplies the pinned tracked inventory. Both arms have the same tracked path set. Other Git invocations go to the installed Git. **PENDING-OUTSIDE**. |
| Real version A/B | `bash "$S/outside.sh" chrome M1`. Each arm invokes the same `chrome-version --chrome WRAPPER` and the wrapper invokes installed Google Chrome with exactly `--version`. It checks the child's observed HOME and CFFIXED paths before starting Chrome. The controller records entries under synthetic `HOME/Library`, inherited `CFFIXED_USER_HOME/Library` and the child's private Library. Stage requires both outer Libraries absent and the private directory removed. The base records whether it writes, including a zero-write result. **PENDING-OUTSIDE**. |

All Go test legs use `-json` and a finite timeout. Run controller legs sequentially. The outside arms use 0700 physical roots under `/private/tmp`; version arms have separate synthetic HOME and inherited CFFIXED directories. Live Herdr stays disabled. Any sandbox-denied result is **UNINFORMATIVE UNDER SANDBOX**.

The paired runner prints `PAIRED <leg> base_red=[...] stage_red=[...] new_red=[...]` with additional base-only and shared lists, then continues through the remaining legs. A base-only or shared failed test is evidence for the record. Only a new stage red or an instrument failure returns nonzero. Record exact package/test/subtest names, logs and exit codes. The row-271 se-tools reds can occur in whole worldd with its separate pinned tool role. The finish named-decision row has failed under race load, and the verifygate default-flow integration row has timed out under concurrent load. A stage-only occurrence remains a new red. The intentional absence of two new selectors at pristine is recorded separately as `BASE_ABSENT`.

## Executor and snapshot contract

Run from the assigned detached worktree. The SHA-256 of `$S/TOOLS.sha256` is `f01ca5aeaf6016245ba75fff2d9b5d51201ff4f9f74cb7e740d7c5bb2fa0361e`. The manifest covers every controller tool, the compiled patch and the changed-file inventory.

```bash
S="$HOME/.ailang/state/world-iter476/plan-scratch"
P="$PWD/design_docs/planned/w-world-address-bar-verbs-v4s15-sprint-plan.md"
/bin/bash "$S/extract.sh" "$P" 'bash apply' "$S/executor-apply.sh"
/bin/bash "$S/executor-apply.sh"
```

The apply entry point verifies the tool manifest and detached HEAD. It extracts the compiled patch, checks its bytes and applies it with `/usr/bin/patch -p1 -E`. Reject offsets, fuzz and rejects. It runs the extracted M1 gate, checks its extracted line count and positive PASS count, then writes cumulative `$HOME/.ailang/state/world-iter476/snap/M1` with `STATUS`, `DELETED` and `MANIFEST.sha256`. It restores the snapshot against a fresh pristine archive and verifies the result against the stage.

The controller owns commits. Require all paired legs, named mutation evidence and the real Chrome A/B before the M1 commit. Materialize the cumulative M1 snapshot with the plan present and run `bash "$S/pre-commit.sh" M1 "$WT"`. It compares inventory and bytes, checks the extracted gate is nonempty and prints `COMMIT M1 PASS count=… extracted_lines=…`. Verify the manifest and compare committed file bytes for every snapshot path. The milestone commit inventory is `$S/changed-M1`; the two S15 plan deliverables follow the controller’s plan commit boundary.

## Rehearsal

macOS Bash 3.2 extracted the final fences and applied M1 to a fresh archive of the detached base. Apply rc 0. Pristine, staged and independently restored trees matched their references with `diff -r` rc 0. All four snapshot files passed the SHA-256 manifest. The commit gate printed `COMMIT M1 PASS count=5 extracted_lines=6`. The zero-line gate control returned rc 1.

The exact selectors, Go build and pinned AILANG gate passed their paired checks. Five mutants failed the intended assertions. The archive tracked-inventory control passed at both arms. The paired-gate controls continued after base-only and shared reds, and returned rc 1 for a new red and an instrument failure. The version A/B tool’s synthetic controls covered a write redirected to the private Library, a zero-write base, and a deliberately rejected stage write to the outer Library.

Logs are `$S/apply-final.log`, `$S/mutants-final.log`, `$S/pins-final.log`, `$S/gate-selfcheck.log` and `$S/chrome-shape-audit.log`. The rehearsal snapshot is `$HOME/.ailang/state/world-iter476/apply.d4CjJT/snap/M1`. The three outside commands remain pending.

## Appendix P. Compiled incremental patch

````diff M1
--- a/cmd/ailang-worldd/operator_herdr_guards_test.go
+++ b/cmd/ailang-worldd/operator_herdr_guards_test.go
@@ -216,6 +216,22 @@
 		}
 		if err := f.env.runHerdrPane(f.ctx, job, lose); err != nil || runs != 1 {
 			t.Fatalf("lost reply with an exact receipt: error=%v runs=%d", err, runs)
+		}
+	})
+	t.Run("launch-read-conflict", func(t *testing.T) {
+		// Keep both receipts exact but give the observed launch a version that
+		// ReadOperatorLaunch rejects after decoding the receipt.
+		t.Cleanup(func() {
+			f.exec(t, "UPDATE operator_action_steps SET version=3 WHERE action_id=? AND kind='launch'", id)
+		})
+		f.exec(t, "UPDATE operator_action_steps SET version=2 WHERE action_id=? AND kind='launch'", id)
+		launch, err := f.db.ReadOperatorLaunch(f.ctx, id)
+		if !errors.Is(err, store.ErrOperatorConflict) || launch.Phase != "observed" ||
+			launch.Key.Version != 2 || launch.Receipt != exact || launch.NoSpawn {
+			t.Fatalf("want an observed launch with exact receipt and a read conflict: %+v, %v", launch, err)
+		}
+		if err := observeOperatorHerdr(f.ctx, job, call); !errors.Is(err, errOperatorHerdrUncertain) {
+			t.Fatalf("observed launch with read conflict must remain uncertain: %v", err)
 		}
 	})
 	for _, row := range []struct {
--- a/design_docs/planned/w-world-address-bar-verbs-v4s14-sprint-plan.md
+++ b/design_docs/planned/w-world-address-bar-verbs-v4s14-sprint-plan.md
@@ -4,7 +4,7 @@
 
 ## 0. Scope
 
-Carry N1, N4 and N2 from the iteration-474 judge’s PASS 84. M1 spends 110 changed lines on ticket predicates and the observation classifier. M2 spends 52 on confining Chrome Library writes from marketing shots. The compiled sprint totals 162 changed lines. N3 goes to a later sprint. The immediate pending-confirmation path is a design limit the judge observed, and E4’s recovery performs one read-only observation after one pane dispatch.
+Carry N1, N4 and N2 from the iteration-474 judge’s PASS 84. M1 spends 110 changed lines on ticket predicates and the observation classifier. M2 spends 52 on confining Chrome Library writes from marketing shots. The compiled sprint totals 162 changed lines. N3 goes to a later sprint. The immediate pending-confirmation path is the design limit the judge observed. V4 §4.4 and S12’s hand-off contract, exercised by `TestOperatorHerdrWindow`, require one read-only observation after one pane dispatch. E4 requires stop or adoption from the exact receipt and uncertainty on ambiguity.
 
 | Evidence | Decision |
 |---|---|
--- a/scripts/marketing_capture.py
+++ b/scripts/marketing_capture.py
@@ -201,8 +201,10 @@
 
 
 def chrome_version(args: argparse.Namespace) -> dict:
-    with tempfile.TemporaryFile() as log:
-        process = spawn([args.chrome, '--version'], log)
+    with tempfile.TemporaryDirectory(prefix='marketing-chrome-version-') as temp_home, \
+            tempfile.TemporaryFile() as log:
+        process = spawn([args.chrome, '--version'], log,
+                        env={**os.environ, 'CFFIXED_USER_HOME': str(Path(temp_home).resolve())})
         try:
             if not wait_bounded(process, SHOT_TIMEOUT_S, None):
                 kill_group(process, signal.SIGKILL)
--- a/scripts/marketingcheck/supervisor_test.go
+++ b/scripts/marketingcheck/supervisor_test.go
@@ -390,7 +390,11 @@
 	}
 	t.Setenv("HOME", home)
 	t.Setenv("CFFIXED_USER_HOME", outer)
-	t.Setenv("TMPDIR", tmp)
+	alias := filepath.Join(dir, "tmp-alias")
+	if err := os.Symlink(tmp, alias); err != nil {
+		t.Fatal(err)
+	}
+	t.Setenv("TMPDIR", alias)
 	record := filepath.Join(dir, "record")
 	t.Setenv("FAKE_RECORD", record)
 	chrome := fakeScript(t, dir, "chrome", `for arg do
@@ -417,6 +421,39 @@
 			t.Fatalf("shot profile %q survived cleanup: %v", profile, err)
 		}
 		previous = profile
+	}
+}
+
+func TestMarketingSupervisorFakeChromeVersionHome(t *testing.T) {
+	home, outer, dir := t.TempDir(), t.TempDir(), t.TempDir()
+	tmp, err := filepath.EvalSymlinks(t.TempDir())
+	pngOK(t, err)
+	t.Setenv("HOME", home)
+	t.Setenv("CFFIXED_USER_HOME", outer)
+	t.Setenv("TMPDIR", tmp)
+	record := filepath.Join(dir, "version-env")
+	t.Setenv("FAKE_RECORD", record)
+	chrome := fakeScript(t, dir, "chrome", `[ "$#" -eq 1 ] && [ "$1" = --version ] || exit 4
+printf '%s\n' "$HOME" "${CFFIXED_USER_HOME-}" > "$FAKE_RECORD"
+[ -d "${CFFIXED_USER_HOME-}" ] && printf 'directory\n' >> "$FAKE_RECORD"
+printf 'Google Chrome 155.0.8059.41\n'
+`)
+	var previous string
+	for range 2 {
+		runCapture(t, "ok", "Chrome version probe succeeds", "chrome-version", "--chrome", chrome)
+		fields := strings.Split(strings.TrimSuffix(readFile(t, record), "\n"), "\n")
+		if len(fields) < 2 || fields[0] != home {
+			t.Fatalf("version child HOME = %q, want caller HOME %q", fields, home)
+		}
+		fixed := fields[1]
+		if len(fields) != 3 || fields[2] != "directory" || filepath.Dir(fixed) != tmp ||
+			!strings.HasPrefix(filepath.Base(fixed), "marketing-chrome-version-") || fixed == previous {
+			t.Fatalf("version child CFFIXED_USER_HOME = %q, want a fresh private directory in %q", fields, tmp)
+		}
+		if _, err := os.Lstat(fixed); !os.IsNotExist(err) {
+			t.Fatalf("version private home survived cleanup: %q, %v", fixed, err)
+		}
+		previous = fixed
 	}
 }
 
````

## Appendix T. Executor and per-commit entries

````bash apply
#!/bin/bash
set -euo pipefail
S="$HOME/.ailang/state/world-iter476/plan-scratch"
expected=f01ca5aeaf6016245ba75fff2d9b5d51201ff4f9f74cb7e740d7c5bb2fa0361e
actual=$(/usr/bin/shasum -a 256 "$S/TOOLS.sha256" | awk '{print $1}')
test "$actual" = "$expected"
(cd "$S" && /usr/bin/shasum -a 256 -c TOOLS.sha256)
exec /bin/bash "$S/apply.sh"
````

````bash commit-M1
#!/bin/bash
set -euo pipefail
test "$#" -eq 2
test -s "$1/go.mod"
test -s "$2/gates.py"
exec /bin/bash "$2/run-gate.sh" fast "$1"
````
