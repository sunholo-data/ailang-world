# Row 269 Phase 2a · Exact-byte Go preview (terminal-only) · S1

- **Design** [`w-ui-profile-propose-and-presets.md`](w-ui-profile-propose-and-presets.md) r2 (quorum-reviewed, judged
  PASS 87 at iteration 521). This plan does not re-design; where it has to make the design concrete, it says so
  in **Plan decisions** below.
- **Iteration** 522 (unattended). Planner `agent-tool opus fail-closed:env-pin` (claude-opus-5-5).
- **Base** `87f507f59a58da7ee4e835359c458fc801d068ec` (= origin/dev). Branch `plan/world-iter522-row269-s1`.
- **Scope** design §6 S1: **M1** `profile preview` plus the shared Go seam with init; **M2** `goPreviewRefusal` in a new
  `design_docs/sketches/onboarding.ail`, the drift test and a runnable quickstart. No runner, passkey, daemon,
  service, credentials migration, route, Repos UI, activation or pin bump (S2+).
- **Size** The design target was 350–500 changed lines. A witness-complete scratch trial measured **813** (numstat
  below), about 1.6× the top of that range. The overrun is witness rows, as forecast: 36 refusal sub-rows, the
  exact-byte block and the quickstart test. The trial splits into four checkpoints of at most 250 lines each.
  **Sprint cap: 1,000** (E6; was 950 = the four-checkpoint estimate of 865 plus a 10% margin).

## Plan decisions (design made concrete; each is measured in the trial)

1. **Shared seam: extract, do not copy.** `profile_init.go` gains three functions, and init and preview both call them:
   - `proposalBytes(p initProposal) ([]byte, *broker.ExecProfile, error)`: `marshalProposal` followed by
     `broker.ParseExecProfile`. Init's inline marshal+parse at `profile_init.go:300–307` becomes one call.
   - `assembleProposal(project, root string, found []initDetected, notes []string, resolve func(initDetected) (initResolved, error))`:
     the toolchain loop that was the body of `proposeProfile` (`:381–451`). `proposeProfile` keeps detection,
     Makefile notes and the no-toolchain refusal, then passes a closure over its four resolvers.
   - `goResolved(goroot, modcache, version, source string) initResolved`: the `initResolved` literal from
     `resolveInitGo` (`:582–614`). `resolveInitGo` keeps `exec.LookPath` + `toolprobe.Output` + the 3-line
     parse, then calls `goResolved(filepath.Clean(goroot), filepath.Clean(modcache), version, "go env in the root gave")`.

   Preview passes a resolver that returns `goResolved(<pinned facts>, "pinned facts gave")`. The JSON bytes
   therefore come from the same `assembleProposal` → `marshalProposal` → `ParseExecProfile` path as init. The
   `source` argument changes only the stdout note, never the file bytes.
2. **Supported input.** Preview handles a repo whose **root** holds `go.mod`, with no `pyproject.toml`, `uv.lock`,
   `package.json` or `ailang.toml` at the root. For such a repo init proposes exactly the Go command shape
   (`go-test`, `go-vet`, `gofmt-l`). If any of those other files is present, init would add commands, so preview
   refuses (`marker-unsupported`) rather than print different bytes. A missing root `go.mod` is `marker-missing`
   even when a child directory has one. Init would pick that child as root, and preview does not support that layout.
3. **Toolchain facts** (design §2.1 "unpinned or changed toolchain", made static):
   - **Pinned** means `--go-root/bin/go` and `--go-root/bin/gofmt` are regular executables reached without
     following a link at the last component, `--go-mod-cache` is a directory, and `--go-root/VERSION` is a regular
     file under the read cap.
   - **Changed** means one of these:
     - The first line of `VERSION` is not `--go-version`.
     - `go.mod` has a `toolchain goX` line that differs from `--go-version`.
     - `go.mod` has a `go X` line newer than `--go-version` (`go/version.Compare`). In both `go.mod` cases a real
       `go env GOVERSION` in that root would not report the pinned version.
   - `--go-version` must be a full release (`go/version.IsValid` and not language-only, so `go1.26` is refused).
4. **Reads.** Each read opens the file with `O_RDONLY|O_NOFOLLOW|O_NONBLOCK`, checks `fstat` is a regular file,
   and uses `io.LimitReader(cap+1)`. The cap is 65536 bytes (`previewReadCap`, equal to `previewSizeOk` in the sketch).
   - `O_NONBLOCK` means a FIFO `go.mod` is refused at once instead of hanging.
   - The repo itself must be a directory under `Lstat`, so a symlinked repo is refused.
   - S1 checks only the last component of each path. The full root-FD walk with case and identity checks
     (design §2.1) is `onboardingPathRefusal`, which belongs to S3. S1 does not claim it.
5. **Refusal class comes only from the law.** `previewCheck` starts with every fact true. The first failed check
   clears its own fact, and `goPreviewRefusal(facts)` (the Go mirror) chooses the class.
   - Production check order must match the law's precedence. The four precedence rows in O01 (P1–P4 below)
     enforce that.
   - A flag-parse failure (unknown flag) decides before presence. Presence cannot be known past the failing
     token, so the fact recorded is `argsValid=false`.
6. **Output and exit codes.** On success, stdout holds exactly the proposal bytes, including the final LF; stderr
   is empty; exit 0. On refusal, stdout is empty; stderr is one line,
   `ailang-worldd profile preview: refused (<class>: <why>)`; exit `exitUsage`.
7. **No new exec site.** Preview never reaches `toolprobe` or `exec`. `exec.LookPath` stays only in `resolveInitGo`.
   `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential` scans `host` and `cmd` (B9) and must stay
   green with no new driver entry. The runner's `no-exec-site` leg also greps `profile_preview.go` for
   `exec.Command|os/exec|toolprobe.|syscall.Exec|os.StartProcess`. The required count is 0, with the positive
   control that `profile_init.go` still contains `toolprobe.Output` at least once.
8. **No new `context.Background()`.** `host/store` `TestProductionContextRoots` pins those calls per function
   (40 `cmd/ailang-worldd` entries). Preview takes no context. The `context-roots` leg checks this.

## Allocation and checkpoint order

**Trial numstat.** The scratch trial was the full S1, applied to `git archive 87f507f5` in `$S/git-tree`
(patch `$S/trial-s1.patch`, sha256 `9ba708a4…01f6`). `git diff --cached --numstat`:

| File | + | − | changed |
|---|---|---|---|
| `cmd/ailang-worldd/profile_init.go` | 51 | 22 | 73 |
| `cmd/ailang-worldd/profile_init_test.go` | 2 | 1 | 3 |
| `cmd/ailang-worldd/profile_preview.go` (new) | 231 | 0 | 231 |
| `cmd/ailang-worldd/profile_preview_test.go` (new) | 376 | 0 | 376 |
| `design_docs/sketches/onboarding.ail` (new) | 59 | 0 | 59 |
| `scripts/verify_ail.sh` | 33 | 2 | 35 |
| `host/verifygate/module_manifest_gate_test.go` | 8 | 7 | 15 |
| `design_docs/semantic-laws.json` | 3 | 1 | 4 |
| `docs/QUICKSTART.md` | 17 | 0 | 17 |
| **total** | **780** | **33** | **813** |

**Checkpoints.** Each has a hard cap of 250 own changed lines (adds + deletes, tests and fixtures included). Each is
one executor run of at most 30 minutes and leaves the tree green with its own witnesses in the same commit. The
estimates take the trial's per-component sizes and add the split overhead, which is repeated imports and the S1b
direct-call scaffolding that S1c keeps rather than rewrites.

| Checkpoint | Scope | Estimate | Cap | Running total |
|---|---|---|---|---|
| **S1a** law floor | sketch, `verify_ail.sh`, five verifygate pins, semantic binding, Go mirror, `TestProfilePreviewLaws` | 237 | 250 | 237 |
| **S1b** shared seam + generator core | the three extractions, `previewGoProposal` assemble/parse, exact-byte O01 core through the direct generator call, parser-refusal row | 232 | 250 | 469 |
| **S1c** CLI + argument shape + quickstart | dispatch/help, `runProfilePreview`, argument facts, inventory non-mutation, 13 argument rows + P1, QUICKSTART block + verbatim test | 221 | 250 | 690 |
| **S1d** pinned toolchain + marker + version + output cap | toolchain/marker/version checks, `previewRead`, output cap, 23 refusal rows + P2–P4 | 175 | 250 | 865 |

**Sprint cap 1,000** (E6; was 950 = 865 + 85 margin). The margin covers estimate error only. If a checkpoint measures over its
250 cap, the executor **stops and reports** with its numstat. It never trims an assertion, row or mutant
witness to fit, and the controller re-splits.

### Per-file allocations (adds/deletes, estimated from the trial)

| File | S1a | S1b | S1c | S1d |
|---|---|---|---|---|
| `design_docs/sketches/onboarding.ail` | +59 | | | |
| `scripts/verify_ail.sh` | +33/−2 | | | |
| `host/verifygate/module_manifest_gate_test.go` | +8/−7 | | | |
| `design_docs/semantic-laws.json` | +3/−1 | | | |
| `cmd/ailang-worldd/profile_preview.go` | +68 (header, cap consts, codes, `previewClass`, `goPreviewFacts`, `previewSizeOk`, `goPreviewRefusal`) | +56 (`pinnedGo`, `previewRefusal`, `previewCheck`, `previewGoProposal` assemble+parse) | +56 (`runProfilePreview`, argument checks, imports) | +60 (toolchain checks, `previewRead`, markers, version, output cap) |
| `cmd/ailang-worldd/profile_preview_test.go` | +56 (`TestProfilePreviewLaws`) | +125 (`previewFix`, counter, exact-byte success, unclean-go-env init block, parser row) | +143 (inventory, `runPreviewCLI`, CLI success + inventory, row table/loop, argument rows, P1, quickstart test) | +109 (23 rows, P2–P4, `symlink`/`remove`/`moveAside`) |
| `cmd/ailang-worldd/profile_init.go` | | +41/−21 (seam) | +10/−1 (dispatch + help) | |
| `cmd/ailang-worldd/profile_init_test.go` | | +2/−1 (M38 witness) | | |
| `docs/QUICKSTART.md` | | | +11 | +6 (refusal-class sentence) |
| **checkpoint total** | **237** | **232** (seam 62 + init test 3 + 56 + 125, less the output cap moved to S1d) | **221** | **175** |

## S1a · Law floor

- **Files.** `design_docs/sketches/onboarding.ail` (new), `scripts/verify_ail.sh`,
  `host/verifygate/module_manifest_gate_test.go`, `design_docs/semantic-laws.json`,
  `cmd/ailang-worldd/profile_preview.go` (new; mirror only), `cmd/ailang-worldd/profile_preview_test.go` (new;
  laws test only).
- **Sketch.** Use the trial file verbatim (`$S/trial-tree/design_docs/sketches/onboarding.ail`, sha256 `80e812e1…ded8`).
  - Module `sketches/onboarding`.
  - `export func previewSizeOk(n: int) -> bool ! {}` with `ensures { result == (n >= 0 && n <= 65536) }` and 5 rows.
  - `export func goPreviewRefusal(argsPresent, argsValid, toolPinned, markerPresent, markerRegular, markerBytes: int, otherMarkers, toolSame, parses, outBytes: int) -> int ! {}`.
    It returns codes 0–9 in precedence order, with 20 rows that cover every code plus 9 multi-fault precedence rows.
  - The `ensures` states three things: the range 0–9; `result == 0` exactly when every fact holds; and precedence
    for codes 1–3, plus the condition that a result of 9 implies every earlier fact held.
  - Search the registry first (`ailang pkg search` for "go toolchain", "exec profile", "refusal", "gomod"): none
    found (positive control: "core" lists `world/core@0.1.4`). Depend on nothing. This is a product-specific
    refusal law, and `world/core` has no onboarding concept.
- **`verify_ail.sh`.**
  - Add `design_docs/sketches/onboarding.ail` to `LEG1_MODULES` after `narrow.ail` (sketch lines 17 → 18, total 43 → 44).
  - Add `REQUIRED_VERIFIED["design_docs/sketches/onboarding.ail"] = {"previewSizeOk", "goPreviewRefusal"}`.
  - Add **Leg 2j**, a copy of Leg 2i with `rows = {"previewSizeOk": 5, "goPreviewRefusal": 20}` (25 exact names).
  - Add the onboarding sketch to the header comment.
- **Five module-set pins** in `module_manifest_gate_test.go`, each moving deliberately:
  - `:96–97` `files != 45 || ailFiles != 43` → **46 / 44**, with the message text to match.
  - `:221` `pristineMarker … across 43 module(s)` → **44**.
  - `:231–232` `files != 45` → **46**.
  - `:335–336` `got != 43` → **44**.
  - The verbatim `LEG1_MODULES` copy (`:591–635`) gets the inserted line.

  The precedent is `4b40af6c` (+8/−7, messagesauthority), whose pins were missed in its sketch commit and
  turned up as 24 FAIL lines. S1a moves them in the **same** commit.
- **`semantic-laws.json`.**
  - Add one `bindings` row: `{"source": "design_docs/sketches/onboarding.ail", "laws": ["previewSizeOk", "goPreviewRefusal"], "test": "cmd/ailang-worldd/profile_preview_test.go", "func": "TestProfilePreviewLaws", "go": "cmd/ailang-worldd/profile_preview.go"}`.
  - Add one `sources` row: `{"path": "design_docs/sketches/onboarding.ail", "role": "mirrored"}`.
  - Leave the ratchet scope unchanged. It has no `cmd/` glob (B8), so `host/lawratchet` does not scan
    `profile_preview.go`. Adding `cmd/` to the scope is out of S1's scope.
- **New test** `TestProfilePreviewLaws` (O12):
  - It calls `sketchtest.Load` + `Pick("previewSizeOk", "goPreviewRefusal")` + `Replay` with `minRows 25`, and
    requires the rows to cover all 10 classes.
  - It requires `previewReadCap == 65536`.
  - It strips `--` comment lines from `goPreviewRefusal`'s `ensures`, then requires the result to name all ten
    facts and `result == 0..3`. This is the vacuity probe: `ensures { true }` would still verify.
- **Modified existing tests.** Only the verifygate pins (they are census values, not assertions).
- **Mutants**, observed by the executor in a throwaway copy:
  - M29 (reorder the mirror): sole killer `TestProfilePreviewLaws`.
  - M30 (change a code only in Go): `TestProfilePreviewLaws` in S1a; from S1d also the toolchain rows.
  - M31 (un-export a law): sole killer `TestProfilePreviewLaws`.
  - M32b (whole `ensures` → `true`): sole killer `TestProfilePreviewLaws`.
  - M32c (`ensures { true }` with the old text left as a comment): `ailang check` parse error → verify_ail Leg 1.
  - M33 (delete a sketch row): `TestProfilePreviewLaws` (minRows) **and** verify_ail Leg 2j (exact names).
  - Leg-2j sentinel: drop one name from `rows`, and `verify_ail.sh` must fail.
- **Executor fast gate (S1a).**
  - `ai-check`, `verify`, `test --format json` on the sketch with the pin.
  - `scripts/semantic_share.sh --check`.
  - `onboarding_gate TestProfilePreviewLaws ./cmd/ailang-worldd`.
  - The common compile/vet/fmt lines (Run contract).
- **Controller legs.** `outside-s1.sh <tree> named-s1a profileinit verify_ail verifygate semantic-share lawratchet fmt vet vet-linux compile`.

## S1b · Shared seam and generator core

- **Files.** `cmd/ailang-worldd/profile_init.go` (seam only: the three extractions; init's call sites use them),
  `cmd/ailang-worldd/profile_init_test.go` (one string added to `TestProfileInitGoRepo`'s `want` list),
  `profile_preview.go`, `profile_preview_test.go`.
- **Production.** `pinnedGo`, `previewRefusal`, `previewCheck`/`newPreviewCheck`/`refuse`, and
  `previewGoProposal(c, repo, project, g)`, which here only assembles, then parses with `proposalBytes`. A parse
  failure clears `parses` → `unrepresentable`. The CLI does not exist yet.
- **New test** `TestProfilePreview` (O01 core). Later checkpoints extend it; they never rewrite these lines.
  - `newPreviewFix` = `goFixture` + a counting fake `go`/`gofmt` + `GOROOT/VERSION` + a temp `HOME` holding the
    default profiles dir.
  - **The expected bytes come from real init.**
    `run([]string{"profile","init","--repo",<fixture>,"--project","go-fixture","--profiles-dir",<tmp>})`, with the
    fake go answering `go env` (the counter must read **1**, which is the instrument's positive control). The
    test then reads `<tmp>/go-fixture.proposed.json`. No expected JSON is typed by hand.
  - `previewGoProposal(newPreviewCheck(), …)` must equal those bytes, ending in `}\n`.
  - `proposalBytes(assembleProposal(<Go detected>, goResolved(<facts>)))` must equal them too (the same builder).
  - The counter must read 0 after the preview call.
  - **Unclean go env:** rewrite the fake go to print `<goroot>/` and `<mod>/./`. Init's file must still equal the
    preview bytes for the clean facts. This witnesses the seam's `filepath.Clean` move.
  - **Parser row (direct call):** a `--go-root` of `<mod>/go:root`, holding executables and `VERSION`, gives
    `unrepresentable`. The parser rejects a `path` entry containing `:` (`exec_profile.go:263`).
- **Modified existing test.** `TestProfileInitGoRepo` adds `"go: go env in the root gave GOROOT "` to its stdout
  `want` list. Why: the seam threads a `source` string into init's note, and without this line M38 survives
  (observed). It is +1/−1, with no assertion removed.
- **Seam mutants.** The existing `^TestProfileInit` family must kill the init-only mutants (observed in the trial):
  - M34 (wrong shape in `assembleProposal`): killed by `TestProfileInitShapesMatchTheMeasuredProfiles`,
    `…PackageJSON`, `…PythonUvRepo` and `…AilangAndLifecycle`. Not a sole killer.
  - M35 (resolver closure swaps node for ailang): sole killer `TestProfileInitPackageJSON`.
  - M36 (`proposalBytes` ignores the parse error): sole killer is the parser row; the init family does **not**
    kill it.
  - M37 (`resolveInitGo` drops `filepath.Clean`): sole killer is the unclean-go-env block.
  - M38 (init's note source string): sole killer `TestProfileInitGoRepo` with the added string.
  - M19 (preview switches the detected command shape): sole killer `TestProfilePreview`, through the byte compare.
- **Executor fast gate.** `onboarding_gate TestProfilePreview`, `onboarding_gate TestProfilePreviewLaws`, then
  `go test -count=1 -v -run '^TestProfileInit' ./cmd/ailang-worldd`. That run must show 10 top-level `^--- PASS`
  (18 `--- PASS` including subtests, measured at base) and 0 FAIL.
- **Controller legs.** `named-s1b profileinit broker-guard context-roots no-exec-site boundary cmdworldd fmt vet vet-linux compile`.

## S1c · CLI, argument shape, non-mutation, quickstart

- **Files.** `profile_init.go`:
  - `profileHelp` usage line `<init|preview|list|activate>`
  - the preview synopsis line
  - a five-line help paragraph
  - `case "preview"` in `runProfile`

  Also `profile_preview.go` (`runProfilePreview`; argument checks in `previewGoProposal`: project grammar, clean
  absolute `--repo`/`--go-root`/`--go-mod-cache`, full release `--go-version`, and `--repo` an `Lstat` directory),
  `profile_preview_test.go` and `docs/QUICKSTART.md`.
- **Extend `TestProfilePreview`.**
  - The CLI success path: `run(profile preview …)` gives exit 0, empty stderr, and stdout equal to init's bytes.
  - `inventory()` (every entry's path, mode and size, with a sha256 for files and the target for links) is
    unchanged over the repo, the module cache including GOROOT, and `HOME`, which holds the default profiles dir.
  - The row table and loop. Every row asserts four things:
    - exit `exitUsage`
    - empty stdout
    - stderr prefix `refused (<class>: `
    - invocation counter 0 and the inventory unchanged
- **Argument rows** (13, from the trial; each kills its own mutant):

  | Row | Class | Mutant (sole killer unless noted) |
  |---|---|---|
  | no --repo | missing-argument | M03 |
  | no --project | missing-argument | M04 |
  | no --go-root | missing-argument | M05 |
  | no --go-mod-cache | missing-argument | M06 |
  | no --go-version | missing-argument | M02 (also P1) |
  | relative --repo | invalid-argument | (backstop) |
  | unclean --go-root (`<goroot>/`) | invalid-argument | M08 |
  | relative --go-mod-cache | invalid-argument | M07 |
  | project grammar (`Go_Fixture`) | invalid-argument | M11 |
  | language-only version (`go1.26`) | invalid-argument | M09 |
  | unprefixed version (`1.26.6`) | invalid-argument | (backstop) |
  | positional | invalid-argument | M10 |
  | profiles-dir flag | invalid-argument | (flag-set closed) |
  | repo is a link | invalid-argument | M12 |

  **P1** (precedence): no `--go-version` + a relative `--repo` + a positional gives `missing-argument`.
- **Quickstart.**
  - Add one block after QUICKSTART `:408` (the `profile init --help` sentence). It explains how to pin the facts
    and gives exactly one command line:
    `/tmp/ailang-worldd profile preview --repo "$HOME/dev/my-project" --project my-project \` /
    `--go-root "$GOROOT_PIN" --go-mod-cache "$GOMODCACHE_PIN" --go-version "$GOVERSION_PIN"`.
  - **New test** `TestProfilePreviewQuickstartLineRunsVerbatim`:
    - It extracts the single `/tmp/ailang-worldd profile preview ` line with `quickstartCommandLines` and
      requires exactly one.
    - It has `/bin/sh -c "printf '%s\0' <rest of the line>"` expand **exactly that line's arguments**. The
      environment is `HOME`, `GOROOT_PIN`, `GOMODCACHE_PIN` and `GOVERSION_PIN`, pointing at a disposable fixture
      moved to `$HOME/dev/my-project`.
    - It runs the argv in-process through `run`, and requires exit 0, bytes equal to the generator's, and a
      counter of 0.
  - Rule kept: the product hands the human this command, and a test runs that command.
  - `TestProfileInitQuickstartLineMatchesTheCLI` still sees exactly one `profile init` line. It is unaffected
    because its prefix is `profile init `.
- **Mutants.** M01 (subprocess on the preview path: the resolver calls `resolveInitGo`): killed by
  `TestProfilePreview` (bytes/counter) and `TestProfilePreviewQuickstartLineRunsVerbatim`. Not a sole killer.
  M18 (trim the LF at `stdout.Write`): killed by both of those tests.
- **Executor fast gate.** The S1b lines plus `onboarding_gate TestProfilePreviewQuickstartLineRunsVerbatim ./cmd/ailang-worldd`.
- **Controller legs.** `named-s1c profileinit broker-guard no-exec-site context-roots cmdworldd fmt vet vet-linux compile`.

## S1d · Pinned toolchain, marker, version, output cap

- **Files.** `profile_preview.go`:
  - the toolchain checks: `bin/go` and `bin/gofmt` regular executables under `Lstat`; the module cache a directory
  - `GOROOT/VERSION` through `previewRead` with a fresh check
  - `go.mod` through `previewRead(c, …)`
  - the four other-marker `Lstat`s
  - the VERSION / `toolchain` / `go` line comparison
  - the output cap

  Also `profile_preview_test.go` and the QUICKSTART refusal-class sentence.
- **Rows** (23 + P2–P4, from the trial; each kills the named mutant, observed):

  | Row | Class | Mutant |
  |---|---|---|
  | no gofmt | toolchain-unpinned | M24 (also P2) |
  | go is a link | toolchain-unpinned | M25 |
  | no VERSION | toolchain-unpinned | M27 |
  | no module cache | toolchain-unpinned | M26 |
  | no go.mod | marker-missing | — |
  | go.mod is a link | marker-linked | M13 (follow the marker link) |
  | go.mod is a directory | marker-linked | M14b (with fifo) |
  | go.mod is a fifo | marker-linked | M14b |
  | go.mod over the cap (65 573 bytes) | marker-oversize | M15 (remove the read cap) |
  | pyproject.toml / uv.lock / package.json / ailang.toml too | marker-unsupported | M20 (uv.lock; one row per name) |
  | VERSION differs | toolchain-changed | M21 |
  | go.mod toolchain line | toolchain-changed | M22 |
  | go.mod newer go line | toolchain-changed | M23 |
  | go-root the parser refuses (moved here from S1b's direct row into the table) | unrepresentable | M17 / M36 |
  | output over the cap (`previewReadCap = 600`, restored by `t.Cleanup`) | unrepresentable | M16 |

  **P2**: no gofmt + no go.mod gives toolchain-unpinned. **P3**: no VERSION + no go.mod gives toolchain-unpinned
  (kills M28b, the swapped read order, sole killer). **P4**: uv.lock + a different VERSION gives marker-unsupported.
- **Executor fast gate.** As S1c.
- **Controller legs.** `named-s1d profileinit broker-guard no-exec-site context-roots verify_ail verifygate semantic-share cmdworldd fmt vet vet-linux compile`.

## O01 and O12: how each is discharged

**O01 `TestProfilePreview`.** It covers the design's §5 O01 sentence clause by clause:
- **Byte identity, including the LF.** Preview's output is compared with real init's file (generated in-test by
  `ailang-worldd profile init --repo <fixture> --project go-fixture --profiles-dir <tmp>`). It is also compared
  with the shared builder's bytes, and with init's file when `go env` prints unclean paths.
- **One parseable document.** The output passes through `proposalBytes`, the parser itself, and is compared with
  bytes init has already parsed.
- **Inventories unchanged** for the repo, the module cache with GOROOT, and the default profiles dir under `HOME`,
  on success and on all 36 refusal rows.
- **Fake tool invocation counter** at 0 on success and on every row. Its positive control is init's run, which
  reads 1.
- **Each missing or invalid argument separately:** 5 + 9 rows.
- **Unpinned or changed toolchain:** 4 + 3 rows.
- **Missing, oversize, non-regular or linked marker:** 1 + 1 + 2 + 1 rows, plus four unsupported-marker rows.
- **Unrepresentable result:** the parser row and the output-cap row.
- **Required mutants,** all observed killed:
  - subprocess on the path: M01
  - each invalid input accepted: M02–M12
  - follow the marker link: M13
  - remove the read cap: M15
  - remove the output cap: M16
  - remove the parse guard: M17
  - trim the LF: M18
  - switch the command shape: M19

**O12 `TestProfilePreviewLaws`.** It replays the sketch's own rows through the Go mirrors (25 rows, 10 classes)
and checks `previewReadCap`.
- The design's "delete a required law, check or test identity" mutants: M31 for the law; verify_ail
  `REQUIRED_VERIFIED` for the check; M33 together with Leg 2j for the test identity.
- "Change a refusal only in Go": M29, M30, and M28b for the production order.
- "Replace a proof predicate with true": M32b (the ensures-names probe) and M32c (verify_ail Leg 1).

The design's gate lists `onboarding_gate TestProfilePreviewLaws ./cmd/ailang-worldd`, and this plan keeps it.

## Refusal witnesses and mutants (observed in the scratch trial)

Each mutant was applied singly to a copy of the trial tree (`$S/mut`, driver `$S/mutants.py`). The driver ran
`go test -count=1 -json -run '^(TestProfilePreview|TestProfilePreviewLaws|TestProfilePreviewQuickstartLineRunsVerbatim|TestProfileInit.*)$' ./cmd/ailang-worldd`
and restored the file afterwards. Logs: `$S/mutants.log` and `$S/mutants2.log`. The executor must **re-observe**
each mutant against its own checkpoint's diff. Copying these verdicts is not observing them.

| Id | Anchor (file: expression) | Verdict | Killer(s) | Sole? |
|---|---|---|---|---|
| M01 | `profile_preview.go`: resolver `return goResolved(…)` → `return resolveInitGo(context.TODO(), repo)` | KILLED | TestProfilePreview, …QuickstartLineRunsVerbatim | no |
| M02 | missing-loop drops `--go-version` | KILLED | /no_--go-version, /precedence:_missing_before_invalid | no (2 rows) |
| M03–M06 | missing-loop drops `--repo` / `--project` / `--go-root` / `--go-mod-cache` | KILLED | the matching `/no_--…` row | yes |
| M07 | `!filepath.IsAbs(p.v) \|\|` removed | KILLED | /relative_--go-mod-cache | yes |
| M08 | `\|\| filepath.Clean(p.v) != p.v` removed | KILLED | /unclean_--go-root | yes |
| M09 | `\|\| version.Lang(g.version) == g.version` removed | KILLED | /language-only_version | yes |
| M10 | `if fs.NArg() > 0` → `if false` | KILLED | /positional | yes |
| M11 | `!broker.ExecProjectOk(project)` → `false` | KILLED | /project_grammar | yes |
| M12 | `os.Lstat(repo)` → `os.Stat(repo)` | KILLED | /repo_is_a_link | yes |
| M13 | `O_NOFOLLOW` dropped from `previewRead` | KILLED | /go.mod_is_a_link | yes |
| M14b | `!info.Mode().IsRegular()` → `info == nil` | KILLED | /go.mod_is_a_directory, /go.mod_is_a_fifo | no (2 rows) |
| M15 | `io.LimitReader(f, cap+1)` + length guard removed | KILLED | /go.mod_over_the_cap | yes |
| M16 | output cap `if len(data) > previewReadCap` → `if false` | KILLED | /output_over_the_cap | yes |
| M17 | `proposalBytes(p)` → `marshalProposal(p)` (parse guard) | KILLED | /go-root_the_parser_refuses | yes |
| M18 | `stdout.Write(data)` → `data[:len(data)-1]` (LF) | KILLED | TestProfilePreview, …QuickstartLineRunsVerbatim | no |
| M19 | preview commands `{"go-test","go-vet","gofmt-l"}` → drop `gofmt-l` | KILLED | TestProfilePreview (exact bytes) | yes |
| M20 | other-marker list drops `uv.lock` | KILLED | /uv.lock_too, /precedence:_marker_before_changed | no (2 rows) |
| M21 | VERSION comparison → `false` | KILLED | /VERSION_differs | yes |
| M22 | `toolchain` line comparison → `false` | KILLED | /go.mod_toolchain_line | yes |
| M23 | `go` line comparison removed | KILLED | /go.mod_newer_go_line | yes |
| M24 | `[]string{"go","gofmt"}` → `{"go"}` | KILLED | /no_gofmt, /precedence:_unpinned_before_marker | no (2 rows) |
| M25 | GOROOT `os.Lstat` → `os.Stat` | KILLED | /go_is_a_link | yes |
| M26 | module-cache check disabled | KILLED | /no_module_cache | yes |
| M27 | missing VERSION accepted | KILLED | /no_VERSION | yes |
| M28 | `\|\| false` appended (semantics-preserving null mutant) | SURVIVED (expected) | — | instrument control: no flakiness |
| M28b | read go.mod before GOROOT/VERSION (check order) | KILLED | /precedence:_VERSION_before_go.mod | yes |
| M29 | mirror swaps `otherMarkers` / `toolSame` cases | KILLED | TestProfilePreviewLaws | yes |
| M30 | mirror maps `!toolPinned` → `previewInvalidArg` | KILLED | TestProfilePreviewLaws + 5 toolchain rows | no |
| M31 | sketch `export func previewSizeOk` → `func` | KILLED | TestProfilePreviewLaws (+ verify_ail REQUIRED_VERIFIED) | yes in Go |
| M32b | sketch `ensures {…}` (whole) → `ensures { true }` | KILLED | TestProfilePreviewLaws | yes |
| M32c | `ensures { true }` with the old text kept as a comment | survives Go; `ailang check` parse error | verify_ail Leg 1 | yes (AILANG leg) |
| M33 | sketch's last `goPreviewRefusal` row deleted | KILLED | TestProfilePreviewLaws (minRows 25) | no (+ Leg 2j) |
| M34 | seam: `p.Commands[name] = s.cmd` → go-vet's shape | KILLED | 4 `TestProfileInit*` | no |
| M35 | seam: resolver closure node → ailang | KILLED | TestProfileInitPackageJSON | yes |
| M36 | seam: `proposalBytes` ignores parse error | KILLED | /go-root_the_parser_refuses | yes (init family does not kill it) |
| M37 | seam: `resolveInitGo` drops `filepath.Clean` | KILLED | TestProfilePreview (unclean-go-env block) | yes |
| M38 | seam: init note source string | KILLED | TestProfileInitGoRepo (+1 want string) | yes |

Instrument health:
- The first M14 anchor produced a build failure (an unused variable), which counts as an instrument error, not
  a kill. It was replaced by M14b.
- M32 was first run with a comment-retaining anchor and survived the Go test. The test was then hardened to strip
  comments, and the mutant was split into M32b and M32c.
- M37 and M38 **survived** the first trial. The unclean-go-env block and the `TestProfileInitGoRepo` string were
  added because of them.
- M28b **survived** until P3 was added.

## Existing assertions and migration ledger

- `^TestProfileInit` family (10 top-level, 18 `--- PASS` including subtests at base). All keep passing **unchanged**,
  except `TestProfileInitGoRepo`, which gains one `want` string (+1/−1, S1b, the M38 witness).
- `TestProfileInitQuickstartLineMatchesTheCLI` still sees one `profile init` line. Its flag check reads
  `profileHelp`, which gains the preview synopsis and paragraph, so the init flags are still listed.
- `TestProfileInitHelp` requires `ailang-worldd profile init --repo` in the help text, which is still present.
- No CLI census forces an edit (B17): `help_test.go` `everyVerb` has no `profile` entry, and `host/verbs/lookup.go:39`
  classes any `profile …` as Other, with `profile list` alone as Read. `profile preview` is a pure terminal read,
  but adding it to `lookup.go`'s Read set is S3's surface work, not S1's.
- Five verifygate pins and `LEG1_MODULES` move (S1a). These are census values, not assertions.

## Censuses that move or must stay green

| Census | Base value (positive control) | After S1 |
|---|---|---|
| `verify_ail.sh` `LEG1_MODULES` sketch lines / total | 17 / 43 (B4) | 18 / 44 |
| `verify_ail.sh` swept module set | "43 modules" in the base log | "44 modules" (trial log line 3) |
| `verify_ail.sh` per-sketch test legs | 8 `Leg 2[a-z]` headers (B5), last 2i at :787 | + Leg 2j, 25 exact names |
| `REQUIRED_VERIFIED` sketch entries | messagesauthority … (9 sketches) | + onboarding {previewSizeOk, goPreviewRefusal} |
| world/ total `EXACT_TOTAL_VERIFIED` | 16 | 16 (sketches never count) |
| verifygate pin `files/ailFiles` (:96) | 45 / 43 | 46 / 44 |
| verifygate `pristineMarker` (:221) | across 43 module(s) | across 44 module(s) |
| verifygate pristine `files` (:231) | 45 | 46 |
| verifygate `ai-check` line count (:335) | 43 | 44 |
| verifygate verbatim `LEG1_MODULES` (:591–635) | 43 lines | 44 lines |
| semantic-laws bindings / sources | 27 / 21 (B8) | 28 / 22 |
| semantic-laws bound laws | 197 (unpinned; the test asserts > 0) | 199 |
| lawratchet scope | no `cmd/` glob | unchanged |
| subprocess census drivers (`host/broker`) | 15 files, 0 production `exec.Command` in `cmd/` (B10) | unchanged (gate) |
| `TestProductionContextRoots` | 40 `cmd/ailang-worldd` entries | unchanged (gate) |

## CI fan-out (`.github/workflows/ci.yml`)

| Job | Step that reads S1 | What it exercises |
|---|---|---|
| `ailang-verify` | `./scripts/verify_ail.sh` | Leg 1 (onboarding in the sweep, REQUIRED_VERIFIED) and Leg 2j. **In this job `AILANG_BIN` is not set**, so Legs 1–2 run `releases/latest` ailang (ci.yml:69–76). The sketch must pass on upstream latest as well as on the pin. The controller should watch this job's result. |
| `go-verify` | `VERIFY_GO_LEGS=plain ./scripts/verify_go.sh` | `go build ./...` + `go test ./... -count=1`: `cmd/ailang-worldd` (O01/O12/quickstart), `host/verifygate` (pins; runs the real `verify_ail.sh` on copied sketches), `host/broker` census, `host/store` context roots |
| `go-verify` | `semantic_share.sh --check && semantic_share.sh` (ci.yml:404) | the new source + binding rows |
| `go-verify` | `go test ./host/lawratchet/` (ci.yml:408) | unchanged scope; runs anyway |
| `go-race-verify` | `VERIFY_GO_LEGS=race verify_go.sh` | `-race` over all of the above (260–480 s for `cmd/ailang-worldd` on CI) |
| `go-real-binary` | `go test -p 1 ./host/broker ./host/daemon ./host/projection ./cmd/ailang-worldd ./host/pins -v` + an assert list of named PASSes | includes `cmd/ailang-worldd`. The new tests are not in its assert list, and S1 does not add them (no workflow edit). |

No `.github/workflows` change: no census forces one.

## Run contract and fences

**Executor (lane-agnostic).**
- Resolved at run time; today `claude:claude-sonnet-5-5` via the claude CLI.
- One run per checkpoint, each at most 30 minutes.
- **No git writes.** After each checkpoint it copies every file it created or modified, cumulatively, to
  `.snap/<checkpoint>/<repo path>`. The controller builds one commit per checkpoint.
- The trial at `$S/trial-tree` is a reference implementation. The executor may read it, but it must re-observe
  every gate and mutant itself.
- Load the AILANG reference before touching `.ail` (`$PIN prompt`). `$PIN` = `$HOME/.pinned-ailang/v1.0.0-rc.5/ailang`;
  the CLAUDE.md v0.64.1 line is stale (B16).

**Every Go command runs with:**

```sh
export PATH=/opt/homebrew/bin:$PATH PIN=$HOME/.pinned-ailang/v1.0.0-rc.5/ailang
export AILANG_BIN=$PIN WORLD_PKG_AILANG_BIN=$PIN WORLD_TOOL_AILANG_BIN=$PIN
export AILANG_STATE_DIR=$(mktemp -d) AILANG_CACHE_DIR=$(mktemp -d); unset GOFLAGS
onboarding_gate() {
  result="$(go test -count=1 -json -run "^$1$" "$2")" || { printf '%s\n' "$result" >&2; return 1; }
  printf '%s\n' "$result" | jq -se --arg name "$1" 'any(.[]; .Action == "pass" and .Test == $name)'
}
```

**Common executor fence (every checkpoint).**
- `gofmt -l` on the touched `.go` files must print nothing.
- `go vet ./cmd/ailang-worldd ./host/verifygate` and the same under `GOOS=linux`.
- `go test -count=1 -run '^$' ./cmd/ailang-worldd ./host/verifygate ./host/broker ./host/store` is the
  test-compile fence. **`go build ./...` is not one.**
- Then the checkpoint's named gates (above).
- An unchanged named test that reports `[no tests to run]` counts as a failure (a typo'd `-run`), so count
  `--- PASS` lines.

**Controller.**
- Remove `.snap/` before any whole-package leg. Census tests walk untracked copies.
- Run `$S/outside-s1.sh <tree> <legs…>` (below). The whole `cmd/ailang-worldd` leg is bounded at 1500 s
  (907–912 s measured, iteration 507, × 1.6). `host/verifygate` is bounded at 760 s.
- Record `uptime` with every timing.
- Known unrelated flakes and base reds, recorded by exact name and never fixed here:
  - `cmd/ailang-worldd` `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` and
    `TestOperatorFilesReconcile/publish_mint_drift`
  - `host/verifygate` `TestMissionConfigDefaultFlowIntegration` (row 289)
  - `host/broker`: the sandbox-start flake (row 297) and `TestExecProtectedCheckTimeout/reserve-after-before`
  - `host/daemon` `TestCommitInvocationReceiptIdentity` and `TestDaemonBindsExecLongAndShutsItDown`
  - `cmd/world-publish` `TestAppsVerbSlowConfirmation`
- S1 touches no daemon or publish code, so `host/daemon` and `cmd/world-publish` whole legs are optional. The
  `go-verify` CI job covers them.

**Runner** `$S/outside-s1.sh`:
- sha256 `9be318efb94b424db148e25acb0dfd29bfdd12b2284f1427aa623745a1d9e4f4`.
- bash 3.2, `set -u`, no `rg`. `BASE_SHA=87f507f5…` is on its own line. It refuses an empty tree or empty leg list.
- Each leg gets isolated `AILANG_STATE_DIR`/`AILANG_CACHE_DIR`, runs under `bounded.py`, and writes
  `<leg>.rc`/`<leg>.log` under `$S/outside/<timestamp>-<pid>/`. It prints `LEG <name> rc=<n> pass=<n> for <sha>`.
- Legs:
  - named: `named-s1a`, `named-s1b`, `named-s1c`, `named-s1d`, `profileinit` (each named test must PASS)
  - whole packages: `cmdworldd`, `verifygate`, `boundary`, `lawratchet`
  - single tests: `broker-guard`, `context-roots`
  - scripts: `verify_ail`, `semantic-share`
  - static: `fmt`, `vet`, `vet-linux`, `compile`, `no-exec-site`

**Commit fence per checkpoint (controller).**
- Run the checkpoint's controller legs.
- Record the actual incremental and cumulative numstat.
- A checkpoint over 250 changed lines, or a cumulative total over 1,000 (E6), stops the sprint for a re-split.

## Base measurements (planner, at `87f507f5`, `uptime` load 2–7)

| Id | Command | Observed |
|---|---|---|
| B1 | `git rev-parse HEAD` | `87f507f59a58da7ee4e835359c458fc801d068ec` |
| B2 | `grep -rn 'runProfilePreview\|"preview"' cmd/ailang-worldd/ \| wc -l`; control `grep -rln runProfileInit cmd/ailang-worldd/ \| wc -l` | `0`; control `2` |
| B3 | `ls design_docs/sketches/*.ail \| wc -l`; `ls design_docs/sketches/onboarding.ail` | `17`; "No such file" |
| B4 | `sed -n '/^LEG1_MODULES=(/,/^)/p' scripts/verify_ail.sh \| grep -c design_docs/sketches/`; same with `\.ail` | `17`; `43` |
| B5 | `grep -c '^# ── Leg 2[a-z] ' scripts/verify_ail.sh`; `grep -n '^# ── Leg 2i'` | `8`; `787:# ── Leg 2i — the messages authority sketch's named inline tests` |
| B6 | `grep -n 'files != 45\|ailFiles != 43\|across 43 module\|got != 43' host/verifygate/module_manifest_gate_test.go` | `96: if files != 45 \|\| ailFiles != 43 {`; `221: const pristineMarker = "✓ 16/16 required world/ identities verified across 43 module(s)"`; `231: if files != 45 {`; `335: … got != 43 {` |
| B7 | `git log --oneline 90c7b40a..HEAD -- cmd/ailang-worldd/profile_init.go \| wc -l`; control the same for `scripts/verify_ail.sh` | `0`; control `17` |
| B8 | python over `design_docs/semantic-laws.json` | bindings 27, sources 21, unbound 0, go_only 0, `cmd/` globs in ratchet scope `[]` |
| B9 | `grep -n 'func enumerateSubprocessSites' -A6 host/broker/registry_publish_test.go` | `:1095 for _, top := range []string{"host", "cmd"} {` (the census scans `cmd/`) |
| B10 | `grep -rl 'exec\.Command' --include='*.go' cmd \| grep -v _test \| wc -l`; control the same over `host` | `0`; control `16` |
| B11 | `go test -count=1 -v -run '^TestProfileInit' ./cmd/ailang-worldd` | rc 0; 10 top-level `^--- PASS`, 18 `--- PASS` total, 0 SKIP, 0 FAIL (`$S/base-profileinit.log`) |
| B12 | `go test -count=1 -v -run '^TestProfilePreview' ./cmd/ailang-worldd` | `[no tests to run]`. The new names do not exist at base, so there is no baseline for them. |
| B13 | `go test -count=1 -v -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker` | rc 0, 41 `--- PASS` (`$S/base-broker-guard.log`) |
| B14 | `verify_ail.sh` on a `git archive` base tree, pin + isolated state | rc 0, ~47 s: "✓ verify gate PASSED: 16 required identities verified, 42 named tests pass, 1195 se-tools named tests pass"; 43 `ai-check` lines (`$S/base-verify_ail.log`) |
| B15 | the same on the trial tree | rc 0, ~47 s: "swept .ail module set equals the LEG1_MODULES allowlist (44 modules)"; "Leg 2j … ✓ all 25 onboarding sketch named tests pass"; same final line; 44 `ai-check` lines (`$S/trial-verify_ail.log`) |
| B16 | `grep -n '"gate-primary"' pins/ailang-releases.json` | `:35 {"role": "gate-primary", "since": "2026-12-07", …}` on release v1.0.0-rc.5. CLAUDE.md's v0.64.1 sentence is stale (judge NB3, iteration 521; not S1's job). |
| B17 | CLI census grep (subagent, quoted in the census section) | `help_test.go` `everyVerb` has no `profile`; `lookup.go:39`/`:102`. No census forces an edit for `profile preview`. |
| B18 | `jq` | `/usr/bin/jq` (`onboarding_gate` runs) |
| B19 | `semantic_share.sh --check && semantic_share.sh` on the trial git tree | rc 0 |
| B20 | `go vet` + `GOOS=linux go vet ./cmd/ailang-worldd` + `gofmt -l` on the trial | clean |
| B21 | trial named gate (`-run '^(TestProfilePreview\|TestProfilePreviewLaws\|TestProfilePreviewQuickstartLineRunsVerbatim\|TestProfileInit.*)$'`) | rc 0, 57 `--- PASS`, 0 FAIL, 36 `TestProfilePreview/` sub-rows, "25 sketch rows replayed" |
| B22 | `host/verifygate` whole package on the trial git tree | see **Trial verifygate** below |

### Scratch AILANG evidence (pinned binary `AILANG v1.0.0-rc.5`, commit `109f119`, built 2026-12-07)

Run from the trial's `design_docs/`, with state and cache isolated under `$S`:
- `check sketches/onboarding.ail`: "✓ No errors found!"
- `verify`: "✓ VERIFIED previewSizeOk", "✓ VERIFIED goPreviewRefusal", "2 exported functions: 2 verified" (Z3 4.16.0)
- `test --format json`: `passed_tests 27, failed_tests 0, total_tests 27`. These are 25 named tests
  (`previewSizeOk_test_1..5`, `goPreviewRefusal_test_1..20`) plus 2 contract properties.
- `ai-check -timeout 5s`: `check.passed true`, `verify.errors 0`, `counterexample 0`, both functions `verified`.
- Registry: `pkg search` for "go toolchain", "exec profile", "refusal" and "gomod" → "No packages found". The
  control "core" lists `world/core@0.1.4`. Decision: depend on nothing.
- Kernel `world/` lines: 0.

## Premises found false (planner)

1. **Directive premise:** "`$S` holds `bounded.py`". It did not. `ls -la $S` showed only the directories I had just
   created. The planner copied `~/.ailang/state/world-iter519/run-scratch/bounded.py` (sha256 `63656c4d…4d70`) into `$S`.
2. **Design §6 S1 "Target 350–500 changed lines":** measured 813 for a witness-complete trial, and 865 once split
   into green checkpoints.
3. **Design §4 / gate table:** the O12 "replace a meaningful proof predicate with true" mutant is **not** killed by
   `ailang verify` (`ensures { true }` verifies). It needs the ensures-names probe in `TestProfilePreviewLaws`,
   which this plan adds.
4. **Design §7 S1 file table:** it omits `design_docs/semantic-laws.json`, which `semantic_share.sh --check`
   requires for any tracked sketch (a sources row; a binding for a mirrored source). It also omits
   `cmd/ailang-worldd/profile_init_test.go` (+1/−1, the M38 witness). Both are added here (S1a, S1b).
5. **Design §5 "a fake tool invocation counter stays at zero":** true for preview. The counter's positive control
   is init's run, which **must** read 1, so the instrument cannot be dead.

## S2 outline (sibling proof and queue; sized here, planned separately)

- **Scope** (design §6 S2):
  - Credentials migration at the next free version: 14 at `fb4d1fde`. S2 must re-measure
    `credentialsSchemaVersion`, at 13 per design V25, on its own base.
  - The `world/onboarding-action/v1` strict canonical envelope with two kinds, the
    `world-onboarding-action/v1` proof message and its own judge, the confirmation CAS with a passkey counter
    advance, the claim and the cap of 16 shared with V4.
  - Guarded `POST /surface/onboarding-actions` plus card/status GETs, disabled in production until S3/S5.
  - `onboardingActionRefusal` and `onboardingTransitionAllowed` in `onboarding.ail`, with a SQL/CAS drift test
    (`TestOnboardingDerivationLaws`, `host/store`).
  - O02 (`host/daemon`), O03 (`host/approval`), O04 (`host/store`), O12.
- **Honest size.** V4's operator-action sprint is the analogue: envelope + proof + store + routes. Witness rows
  dominate: O03 alone lists about 20 named mutants, and O02 about 15 header/decoder arms. Estimate **2,000–2,600**
  changed lines, which is 8–11 checkpoints of 250. The design already plans a cut after codec+proof if S2 exceeds
  one V4 sprint budget; this plan expects that cut (S2a codec+proof, S2b store+claim, S2c routes).
- **What S1 leaves S2.** Nothing S2 depends on. S2 is independent of S1's code: S1 ships no store, route or proof.
  S2 appends its laws to the `onboarding.ail` module S1 creates, so the verifygate module pins do not move again.
  It extends Leg 2j's `rows` and the `REQUIRED_VERIFIED` set, and adds laws to the existing binding row or a
  second binding row in `host/store`. S3 (not S2) reuses `previewGoProposal(c, repo, project, pinnedGo)` with
  runner facts.

## Trial verifygate

The run was `go test -count=1 -v ./host/verifygate` on the trial git tree (full S1 committed over `git archive
87f507f5`), with the pin env and isolated state. It took **271.5 s** (rc 0). Load averages were 8.80 at the start
and 11.72 at the end, which is within the measured 300–470 s range.
- 169 `--- PASS`, 0 FAIL, 1 SKIP (`TestKernelRefusesExecOfWriterOpenFile`, a pre-existing skip).
- All five `TestModuleManifest*` tests pass with the moved pins (46/44, 44 modules).
- The row-289 flake `TestMissionConfigDefaultFlowIntegration` passed on this run.
- Log: `$S/trial-verifygate.log`.

The controller still runs the `verifygate` leg on the real S1a and S1d commits.

## Controller amendments (iteration 522, after judge round 1)

The judge, Agent `sonnet` in its own slot at `0c946951`, scored **PASS 80** (fidelity 18, premises 14, mutation 14,
sizing 12, census/CI 12, contract/runner 10) with **0 blocking** findings. It re-measured 12 premises (all MATCH),
confirmed the trial (57 PASS / 0 FAIL on the named family, `verify_ail.sh` rc 0), and ran 7 named mutants plus 19 of
its own (12 X-series, 5 sketch S-series, and 2 equivalents). The survivors below bind the executor. **Where an
amendment and the plan text above disagree, the amendment wins.** The controller reproduced X1 and X3 first-party on a
scratch copy of the trial tree (`~/.ailang/state/world-iter522/ctl-scratch/`): control 57 PASS / 0 FAIL; X1 (delete
`|| info.Mode().Perm()&0o111 == 0`) 57 PASS / 0 FAIL; X3 (`profile_preview.go:227` `>` → `>=`) 57 PASS / 0 FAIL. Both
survive, and the file was restored byte-identical (`cmp`).

- **E1 (S1d, toolchain witnesses).** Add two rows, both `toolchain-unpinned`: **"go is not executable"** (`bin/go`
  regular, mode 0644), killing X1 (drop the `Perm()&0o111 == 0` clause); and **"`--go-mod-cache` is a regular file"**,
  killing X2 (relax `!info.IsDir()` so a regular file passes). Reword **M26** to mutate the `IsDir` clause alone. The
  existing "no module cache" row stays.
- **E2 (S1d, precedence beyond P1–P4).** Add **P5**: no `go.mod` + `uv.lock` → `marker-missing`; and **P6**: oversize
  `go.mod` + `uv.lock` → `marker-oversize`. Together they kill X12 (the other-marker loop moved before the `go.mod`
  read). Name X12 as P5's mutant, with P5 and P6 as its killers.
- **E3 (S1d, exact-cap boundaries in Go).** Add a marker row with a `go.mod` of exactly `previewReadCap` (65,536) bytes,
  which is NOT refused as `marker-oversize` (it may refuse later at a non-cap stage; assert the class is not
  `marker-oversize`), and one of 65,537 bytes, refused `marker-oversize`. Add an output row with `previewReadCap` set
  (restored by `t.Cleanup`) to exactly the success document's length, which succeeds, and to length − 1, which refuses
  `unrepresentable`. These kill X3 and X4 (`>` → `>=` at the marker read and at the output cap).
- **E4 (S1c/S1d, small survivors).** Add rows that kill each of these: X5, `profile preview --help` exits 0 with the
  synopsis on stdout (S1c); X16, `profileHelp` contains the preview synopsis line (S1c; extend the help assertion, do
  not edit `TestProfileInitHelp`'s existing checks); X6, a `VERSION` first line with a trailing CR/space still matches
  (S1d); and X7, a `go.mod` `go` line EQUAL to the pinned version is accepted (S1d).
- **E5 (S1b size).** The per-file allocation for S1b sums to **246** (56 + 125 + 62 + 3), not 232. S1b runs within 4
  lines of its 250 cap. If it measures over, the over-cap rule applies: stop, report the numstat, and the controller
  moves the parser-refusal row to S1d. Never trim a row.
- **E6 (sprint cap).** E1–E4 add an estimated 40–55 lines: about 8 in S1c and 32–47 in S1d. The running estimate
  becomes ≈ 237 + 246 + 229 + ≈220 = **≈932**, so the sprint cap moves **950 → 1,000**. That is a 68-line margin for
  estimate error. The per-checkpoint cap stays 250.
- **E7 (M15 wording).** Removing `io.LimitReader` ALONE is an equivalent mutant, because the following
  `len(data) > previewReadCap` guard still refuses. M15 is "remove both the reader limit and the length guard". The
  executor must not report the reader-only form as a survivor.
- **E8 (CI `ailang-verify` runs the newest `ailang`, not the pin).** S1a's fast gate also runs `ailang check` and
  `ailang verify` on `design_docs/sketches/onboarding.ail` with the `ailang` on `PATH`, and records that binary's
  `--version`. The judge observed `v1.0.0-116-g830bd20897` → check clean, verify 2/2. A disagreement with the pin is
  a FINDING to report, never something to work around.
- **E9 (O12 claim scope).** The contract-text check proves every fact is NAMED in the `ensures`. It does not prove the
  contract is complete: dropping the `result != 9 || (…)` conjunct (the judge's S1) survives both the Go test and
  `ailang verify`. That is accepted. In the plan and the final report, quote O12's "replace a proof predicate with
  true" as killed for the **whole-predicate** replacement (M32/M32c) only, never for a weakened conjunct.
- **E10 (runner).** The named-test bound (600 s), `verify_ail` (1,200 s against ≈47 s measured) and `compile`
  (1,200 s) are generous ceilings, not derived bounds. They are kept because a ceiling only bounds the wait and a
  generous one cannot produce a false red. The executor does not cite them as measurements.

### Round-2 judge and amendment refinements (iteration 522)

A fresh Agent `sonnet` judge in slot `judge-2` at `32d2ce69` scored the amendments **PASS 90** with **0 blocking**
findings. It applied the trial plus a scratch `TestAmendRows` (7 subtests) holding the E1–E3 rows. Control: 65 PASS /
0 FAIL. Each of X1, X2, X3 and X4 gave 63 PASS / 2 FAIL, and X12 gave 62 PASS / 3 FAIL. In every case the only FAILs
were the E-row that claims the mutant. The controller read the judge's six logs under
`~/.ailang/state/world-iter522/judge2-scratch/` and its counts match. Its non-blocking findings refine E2, E3, E5 and
E6:

- **E3a (success path).** A `go.mod` of exactly 65,536 bytes is **accepted** on the trial (exit 0). With
  `previewReadCap` set to `len(out)`, preview succeeds; with `len(out) − 1`, it refuses `unrepresentable`. These
  success rows assert exit 0 in their own loop, never in the refusal-table loop (which asserts exit 2). E3's "assert the
  class is not `marker-oversize`" is therefore satisfied by asserting success.
- **E2a/E3a (size recipe).** Build each exact-length `go.mod` as the base fixture text padded with newlines,
  `base + strings.Repeat("\n", N-len(base))`. The existing "over the cap (65 573 bytes)" row stays as it is.
- **E1a (X2 form).** X2 is a *relaxation* of the `IsDir` clause, e.g. `!info.IsDir()` → `info == nil`. Dropping the
  clause outright does not compile ("declared and not used: info") and is not a survivor.
- **E5a (S1b size, corrected).** The plan's 232 is deliberate: 246 minus the 14-line output cap moved to S1d. E5's
  "246, not 232" reads as an arithmetic error and is not one. S1b is 232 with the move and 246 without it. E6's ≈932
  uses 246, which is conservative.
- **E6a (cap sites).** Every "950" above (plan decisions, allocation, run contract) and the JSON `over_cap_rule` now
  read 1,000.
- **E8a (scope).** E8 is a verification step only, with no product code. The design's S1 row has no CI-ailang check; E8
  adds one observation because CI's `ailang-verify` job does not pin `AILANG_BIN`.

### S1a execution findings and amendment E11 (iteration 523)

S1a landed as one commit (236 own changed lines of a 250 cap). The judge, `pi:openrouter/minimax/minimax-m3` in its own slot,
scored it **PASS 92** with 0 blocking findings and ran 15 mutants (the plan's seven plus eight of its own). Two plan claims
were wrong, and the executor and the judge each measured them independently:

- **M32c gives no parse error on rc.5.** `--` comment lines are legal, so `ailang check` passes. The mutant is still killed,
  by `TestProfilePreviewLaws` and by `verify_ail.sh` Leg 1: `ailang verify` reports the literal-true `ensures` as
  `skipped`, and `REQUIRED_VERIFIED` requires `verified`. M32b dies the same two ways.
- **M31 (un-export) has exactly one killer, `TestProfilePreviewLaws`.** `ailang verify` still reports the un-exported law as
  verified, so `REQUIRED_VERIFIED` is satisfied.

The judge also found two survivors outside E9's accepted conjunct case (MY-5):

- **MY-3: a changed `previewClass` string survives S1a.** The laws test checks how many classes there are, not their
  spelling. The controller reproduced this on a scratch copy: control rc 0, mutant `"toolchain-unpinned"` →
  `"toolchain-pinned"` rc 0, and the file was restored (`cmp`).
- **MY-7: dropping the onboarding `REQUIRED_VERIFIED` entry survives.** `verify_ail.sh:480` reads
  `REQUIRED_VERIFIED.get(mod, set())`, so a missing entry means no requirement. This holds for every sketch, so it is a
  property of the gate that predates this sprint, not an S1 defect. It is queued as a hygiene row and is not S1's job.

- **E11 (S1c/S1d, class-string witnesses).** The refusal tables assert the stderr prefix
  `ailang-worldd profile preview: refused (<class>: `, so a mutated class string reddens its rows. The S1c and S1d
  executors must each observe, and report, one class-string mutant per class their rows cover, killed by those rows. By the
  end of S1d every one of the nine refusal classes must have a killing row; name any class without one. No change to S1a.

### S1b execution findings and amendment E12 (iteration 524)

S1b landed as one commit (215 own changed lines of a 250 cap; sprint running total 451 of 1,000). The executor was
`claude:claude-sonnet-5-5`. The judge, Agent `opus` in its own slot, scored it **PASS 93** with 0 blocking findings
over 41 instruments (control 20 PASS / 0 FAIL). All seven plan mutants (M17, M19, M34–M38) died with the executor's
counts, M01 died on the counter, and the null mutant survived as intended. Base and head `profile init` binaries gave
identical bytes, stdout and exit codes on five fixtures, apart from the parse-failure stderr wording (taken from the
trial, disclosed).

Findings:

- **Init's parse-failure wording changed** from `the proposal does not pass the profile parser, so nothing was written: <err>`
  to `the proposal does not pass the profile parser: <err>, so nothing was written`. No test or doc pins either form
  (D6/J20 survives), and no test reaches that branch with a parser-refused proposal.
- **Equivalent in S1b:** the preview note's source string (D1/J21), because `previewGoProposal` discards notes;
  `refuse` clearing `outBytes`, or `newPreviewCheck` starting with `parses` false (J13, J15), because S1b's one refusal
  path already clears `parses`.
- **M37** is killed by init's non-zero exit in the unclean-go-env block, not by the block's final byte compare. It is
  still killed.
- **The executor's report placed `TestProfilePreviewQuickstartLineRunsVerbatim` in S1d.** The plan puts it in S1c, and
  the plan is right.
- **J07–J09 (pre-existing):** changing `GOPROXY` or dropping `GOFLAGS` / `GOTELEMETRY` in `goResolved` survives
  the init family at head and at base (controller reproduced `GOPROXY` → `direct` at both: 20/0 at head, 19/0 at
  base). This predates S1 → queue row 305, not S1's job.

Two survivors bind S1c. The controller reproduced each on a scratch copy of `3f2d1ca1` (control 20 PASS / 0 FAIL; each
mutant 20 / 0; restores proved with `cmp`):

- **J26: `previewGoProposal` ignoring its `project` argument survives.** Every success path uses `go-fixture`.
- **J16: `refuse` returning `previewUnrepresentable` instead of `goPreviewRefusal(c.f)` survives.** S1b has only one
  refusal path.

- **E12 (S1c).** **(a)** Add one success comparison under a second project name (for example `other-fixture`): the
  CLI's stdout for that project must equal real init's file for that project. This kills J26, and the S1c executor
  must observe that. **(b)** The S1c executor must observe and report J16 killed by S1c's argument rows (E11's
  class-string assertions do it). **(c)** S1c extends `TestProfilePreview` without rewriting S1b's assertion lines. New
  variable names are allowed (S1b's `out` is a `[]byte`), and so is a doc-comment update once the command exists.
  E12(a) adds roughly 8 lines to S1c (≈229 → ≈237). The running estimate is then ≈ 237 + 215 + 237 + 220 = **≈909**,
  under the 1,000 cap.

### S1c re-split: amendment E13 (iteration 525)

The first S1c executor run (`claude:claude-sonnet-5-5`) implemented the whole S1c scope and stopped, as the over-cap rule requires, at **266** own changed lines against the 250 cap: `profile_init.go` +9/−1, `profile_preview.go` +68/−5, `profile_preview_test.go` +169/−2, `docs/QUICKSTART.md` +12/−0 (the controller re-measured the numstat). The plan estimated about 237 lines (229 plus E12's 8). It also found that the help paragraph and QUICKSTART block it had taken from the trial say preview "reads `go.mod` and `GOROOT/VERSION` under a 64 KiB cap". Those reads arrive in S1d, so the sentence would be false in S1c's commit. The controller checked the diff and confirmed it.

- **E13 (re-split).** **(a)** S1c keeps the following: CLI dispatch and help, `runProfilePreview`, the argument checks, `inventory`/`runPreviewCLI`, the CLI success path, E12(a)'s second-project row, E4's X5/X16 assertions, and the 14 argument rows plus P1. **(b)** The QUICKSTART block and `TestProfilePreviewQuickstartLineRunsVerbatim` (about 52 lines) move to a new final checkpoint, **S1e**, which runs after S1d. That way the quickstart's description of what preview reads is true when it lands. S1e also takes S1d's "+6 refusal-class sentence" for QUICKSTART. The first run's block and test are kept verbatim in `~/.ailang/state/world-iter525/exec-scratch/deferred-S1e/`. **(c)** S1c's help paragraph states only what S1c's code does. S1d adds the read, cap and marker sentences together with the checks they describe (about +3 lines in S1d). **(d)** Until S1e lands, M01 and M18 are killed by `TestProfilePreview` alone. The quickstart test becomes their second killer in S1e. **(e)** The new running estimate: 236 (S1a) + 215 (S1b) + about 214 (S1c; measured 210 after the re-split) + about 223 (S1d) + about 58 (S1e) ≈ **946**, which is under the 1,000 sprint cap. Every checkpoint stays capped at 250.

### S1c execution findings and amendment E14 (iteration 525)

S1c landed as one commit (210 own changed lines of a 250 cap; sprint running total 661 of 1,000), produced by the second executor run after E13. The judge, `pi:openrouter/minimax/minimax-m3` in its own slot, scored it **PASS 86** with 0 blocking findings over 48 mutants (control 35 PASS / 0 FAIL). Every plan mutant was killed: M01–M12, M18, J26 (E12a), J16 (E12b), X5, X16 (E4), and E11's `missing-argument`/`invalid-argument` spellings. The null mutant M28 survived as intended. Six refusal classes have no S1c row yet (`toolchain-unpinned`, `toolchain-changed` and the four `marker-*` classes). S1d's rows must cover them (E11).

The executor and the judge both found three survivors from walking the diff. The controller reproduced D3 and D7 on a scratch copy of `6ea598b1` (control 35/0; each mutant 35/0; restores proved with `cmp`):

- **D3: dropping the `os.Lstat` error check survives.** No row has a nonexistent `--repo`. The committed code refuses one cleanly (controller, built binary: `refused (invalid-argument: --repo /nonexistent/x is not a directory …)`, exit 1), but under the mutant it would dereference a nil `FileInfo`.
- **D7: the usage line `<init|preview|list|activate>` is asserted nowhere.**
- **D10: removing `fs.SetOutput(io.Discard)` survives.** The flag package would then write to the process's real stderr, which `run`'s writers do not capture. This cannot be observed through the CLI's own writers, so it is accepted.

The judge's further "survivors" from deleting assertions in the test (the row loop's inventory, counter or class-prefix checks, and the CLI counter) pass by construction, because deleting an assertion cannot redden correct code. They are not witness gaps. The real point behind them holds: in S1c every refusal happens before any read, so the counter and inventory checks have no production mutant that only they kill. They start doing work in S1d. The help paragraph's prose is not asserted (accepted, documentation).

- **E14 (S1d).** **(a)** Add an argument row **"nonexistent --repo"** (an absolute path that does not exist → `invalid-argument`). It must kill D3. **(b)** Assert that `profileHelp` contains `profile <init|preview|list|activate>`. This must kill D7. Extend the help assertion in the preview test; do not edit `TestProfileInitHelp`. Together they add about 3 lines to S1d (≈223 → ≈226). The running estimate becomes 236 + 215 + 210 + ≈226 + ≈58 ≈ **945**.

### S1d execution findings and amendment E15 (iteration 526)

S1d landed as one commit (221 own changed lines of a 250 cap; sprint running total 882 of 1,000). The executor was `claude:claude-sonnet-5-5`. The judge, Agent `opus` in its own slot at `b1a89130`, scored it **PASS 88** with 0 blocking findings (control 66 PASS / 0 FAIL). Every plan and amendment mutant behaved as planned: M13–M17, M20–M27, M28b, X1–X4, X6, X7, X12, D3 (E14a) and D7 (E14b) were killed, and M28 and the reader-only M15 survived as intended (E7). All nine refusal classes now have a killing row (E11). Corrections to the plan text, measured by both roles:

- **The over-cap `go.mod` row is 65,572 bytes**, not 65,573 (a 36-byte base plus 65,536).
- **M17 and the `unrepresentable` class string are killed first by S1b's direct-call assertion**, which fails before the table runs. With that assertion disabled, the table rows "go-root the parser refuses", "output over the cap" and "output cap is inclusive" still kill them.
- **Dropping `O_NONBLOCK` is killed only by a hang** on the FIFO row, which costs the whole `go test` timeout when it fires.
- **D3's nil dereference aborts the test binary** (34 PASS / 2 FAIL); it is not recovered as a failed row. It is still killed.

The judge and the executor found non-equivalent survivors. The controller reproduced the two product-visible ones on a binary built from `b1a89130`, with a fake GOROOT at `go1.26.6` (control rc 0; the negative control `go 1.27` refuses `toolchain-changed`):

- **A `go` or `toolchain` line with a trailing comment is accepted.** `go 1.27 // newer` → rc 0, bytes printed. The `len(f) == 2` filter skips the line. Go itself would switch toolchains there, so init's bytes would differ. This is a false acceptance.
- **A malformed version on a `go` line is accepted.** `go banana` → rc 0. Go would refuse that `go.mod`.
- **Unwitnessed but correct today:** `uv.lock` plus a newer `go` line refuses `marker-unsupported` (the judge's J24b: moving only the `go`-line check ahead of the marker loop survives); an invalid argument plus an unpinned toolchain (J4: moving the repo-directory check after the toolchain checks survives); a `VERSION` that is a link, FIFO or oversize file (J1: reading `VERSION` with `os.ReadFile` survives).
- **The help paragraph overstates two things.** "a repo whose root holds only go.mod" — only the four named markers are refused. "without following links" — only the last path component is checked, so a symlinked `--go-root` is followed.

Accepted, not bound (each refuses in the safe direction or is cosmetic): an OLDER `toolchain` line is refused although `GOTOOLCHAIN=auto` would run the pin (plan decision 3's premise is too broad there); a symlinked `--go-mod-cache` is refused while a symlinked `--go-root` is followed; refusal messages nest a second class name (`toolchain-unpinned: GOROOT VERSION: marker-linked: …`); a permission-denied `go.mod` is classed `marker-linked`; the remaining judge survivors J3, J10, J11 and J12 (prefix VERSION compare, owner-bit-only executable check, `version.Compare` on the toolchain line, scanning only the first lines of `go.mod`) have no row. These go to the queue as one hygiene row, not to S1e.

- **E15 (S1e).** In addition to E13(b):
  **(a)** Parse `go` and `toolchain` lines with any trailing `//` comment removed, so `go 1.27 // newer` refuses `toolchain-changed`; add that row. It must kill the `len(f) == 2` survivor.
  **(b)** A `go` or `toolchain` line whose version is not valid (`go/version.IsValid` on `"go"+f[1]`, or on the toolchain name) refuses `toolchain-changed`; add a `go banana` row.
  **(c)** Make the help paragraph true: say the root must hold `go.mod` and none of `pyproject.toml`, `uv.lock`, `package.json` or `ailang.toml`, and that the last path component of `go.mod` and `GOROOT/VERSION` is not followed. Keep it within 5 lines. Do not edit `TestProfileInitHelp`.
  **(d)** Add three witness rows: `uv.lock` plus a newer `go` line → `marker-unsupported` (kills J24b); a relative `--repo` plus a missing `bin/gofmt` → `invalid-argument` (kills J4); a `VERSION` that is a symlink → `toolchain-unpinned` (kills J1).
  **(e)** Drop the `(<nil>)` from the oversize message when the read did not fail.
  E15 adds about 20 lines to S1e (≈58 → ≈78). The running estimate becomes 236 + 215 + 210 + 221 + ≈78 ≈ **960**, under the 1,000 cap. If S1e measures over 250 or the sprint over 1,000, the over-cap rule applies.

### S1e execution findings and amendment E16 (iteration 527)

The controller issued **E16** in the S1e executor directive, before the run:

- **E16(a) corrects E15(d)'s J4 row.** E15(d) said "a relative `--repo` plus a missing `bin/gofmt`". That cannot kill J4 (moving the `os.Lstat(repo)` directory check after the module-cache check), because a relative path is refused by the earlier clean-absolute loop, which J4 does not move. The row uses an absolute, clean `--repo` that is a regular file instead. The judge confirmed this on a built binary: under J4 the relative form prints the same refusal as the unmutated code.
- **E16(b) applies E15(c) to the QUICKSTART block too.** The deferred block said "a repo whose root holds only `go.mod`" and "follows no link", which is the same overstatement E15(c) removes from the help.

S1e landed as one commit, `36cedb0e`: 114 own changed lines (S1e cap 118 = 1,000 − 882), so the sprint total is **996 of 1,000** and **S1 is complete**. The executor was `claude:claude-sonnet-5-5`. The judge was Agent `opus` in its own slot, and it scored **PASS 91** with 0 blocking findings (control 73 PASS / 0 FAIL). Every directive mutant behaved as planned: S1, S2, J24b, J4, J1, Q1, Q2 and E15e were each killed by their own row; M01 and M18 are now killed by both `TestProfilePreview` and the verbatim test (E13(d)); S2t (dropping `IsValid` on the `toolchain` line) is equivalent, because `--go-version` is already validated, so an invalid name always differs from it. The judge ran QUICKSTART's line against a real Go repo with pins taken from `go env` in that repo's root, and the bytes were `cmp`-identical to `profile init --out`.

Non-blocking findings. The controller reproduced the first on a built binary (the negative control `toolchain go1.27.0` refuses). All of them go to hygiene row 307, not to S1, which has 4 lines left:

- **N1:** a three-field `toolchain` line (`go 1.26` plus `toolchain go1.27.0 extra`) is accepted, rc 0, while init fails there. The `len(f) != 2` skip is the cause (the judge's H2 survives).
- **H1:** no row has a comment with no space after `//`. The shipped code refuses `go 1.27 //newer`, so this is only a missing witness.
- **N3:** QUICKSTART's class list and the help prose are not asserted.
- **N4:** QUICKSTART does not say to take the pins in the repo's root. Pins taken elsewhere can name a different Go, and then the bytes differ from init's.
- **N5:** E15(b)'s premise is only partly true. Init succeeds on `go banana` because `go env` still works, so preview over-refuses there (the safe direction).
- **N6:** the help's last clause does not mention the marker refusals.
