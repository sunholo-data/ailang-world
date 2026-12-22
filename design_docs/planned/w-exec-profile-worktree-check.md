# w-exec-profile-worktree-check: say which profile commands cannot work in a fresh worktree

- **Status**: Planned (designed iteration 597, **r3**). r1 was BLOCKED 3 of 3. r2 was BLOCKED by three of three present reviewers. r3 applies the round-2 reviewers' own fixes (§9). No code written.
- **Item**: Charter row 308(c), issue #906. Clause 5 (MET; operator UX). No new effect, grant, capability, policy key or daemon authority.
- **Estimated**: one sprint, five milestones, about 1,010 changed lines (about 480 production, 530 tests, fixtures and docs). Each milestone is at most 250.
- **Measurement base**: `b318af87` (origin/dev, 2026-12-22). AILANG v1.0.0 pinned. macOS arm64.

## 1. Problem, as measured

An exec profile can pass its startup probe and still hold commands that fail in every fresh worktree. World reports this nowhere. Two causes are live today.

1. **The preset lacks the long-run grant.** 31 presets name 14 profiles. Five presets (`world`, `worldd`, `world-agy`, `world-agy-interactive`, `world-ui-polish-codex`) hold `Workspace.Exec` but not `Workspace.ExecLong`, while their profile gives `go-test` and `go-vet` a `long_timeout_ms` (V1). Their agents cannot start a long run. In the live store, calls that ended at the 9 s limit are the largest failure class (C2).
2. **The toolchain is not in the worktree.** A git worktree holds only tracked files. `.venv` and `node_modules` are ignored, so `exec .venv/bin/python …` finds nothing. Recorded: platform-source failed 4 of 4 calls, cphu-aipla-app failed 8 (C3).

cphu-aipla-app and twilightgame have since been edited by hand (V2). No recorded call has run under the current bytes of either profile, so those edits are not proven (V27). `profile init` still proposes the shapes that failed (V3).

**A relative path is not always wrong.** Project `ple` runs `.venv/bin/python` and had 19,056 successful calls, because its harness creates `.venv` in each worktree first (C4). QUICKSTART §10 tells the operator to run `uv sync` or `npm ci` in the worktree (V4). So the check warns. It never fails a profile.

## 2. What of #906 has already landed

| Issue asks for | At HEAD |
|---|---|
| Toolchain detection in onboarding | Partly. `profile init` detects go, python, node and ailang (V3). Its python and node shapes are fragile, and it never sets `long_timeout_ms` (V3). |
| Profile health on `/surface/repos` | Partly. Rows show loaded, excluded and the exclude reason (V6). Nothing about worktrees or grants. |
| `doctor` names a broken profile | Partly. It reports profiles left out at startup and missing argv[0] tools (V7). `argv[0]` is `sh` for the failing commands, so it says ✓. |
| "Fix with World Assistant" | Exists for refused repos only (V8). |
| Worktree check, grant check, friction banner | Missing (V8, V9). |

## 3. Design

### 3.1 One check, package `host/execcheck`

`Check(profile, presets, facts) []Finding` is pure. `Finding` is `{code, project, commands, presets, path, detail, fix}`. `Scan(ctx, profiles, Inputs) Report` takes parsed profiles, reads the presets directory, gathers the facts and calls `Check`. `Inputs` carries the presets directory, HOME, the state dir and the workspace root. Both surfaces call `Scan`. Neither holds any rule of its own.

| Code | Fires when |
|---|---|
| `long-grant-missing` | The preset holds `Workspace.Exec`, does not hold `Workspace.ExecLong`, and its profile has at least one command with `long_timeout_ms` > 0. Exact, no heuristic. |
| `toolchain-not-in-worktree` | A command names a relative path that is absent from the base commit's tree, present in the preset's repo checkout, and not linked by the command itself. |
| `toolchain-outside-read-roots` | A command names an absolute path under the operator's HOME, and that path or a hop of its symlink chain is under no `read_roots` entry (literal or realpath). |

**What the sandbox can read.** It denies HOME, the state dir and the workspace root. It re-opens the episode's own worktree, the episode's own cache and the profile's read roots, plus a helper directory on Linux (V11). So:

- **An absolute path (or a hop) under the workspace root or the state dir is not judged.** The report says so. Only the running episode's worktree and cache are open there, and a profile cannot know those two paths in advance.
- **`deny_read` does not change either path rule.** Its patterns are rendered only below the episode's worktree (V11). They cannot close an absolute path outside it, and they do not put a missing file into it. A tracked file that `deny_read` hides is a false negative. No live profile sets `deny_read` (V11).

**Which profile bytes are judged: the files on disk.** An edited profile loads only at a restart, so disk and serve can differ (V6). A profile that does not parse, or that serve left out, already has its own line. It is not scanned. The Surface compares the judged digest with the digest serve loaded. If they differ, or nothing is loaded, the row says that the file on disk was checked and is not the loaded profile. `doctor` says "files on disk" in its line.

**How a preset is read.** `execcheck.ParsePreset` is a small lenient decoder for name, repo, base, profile and the grants' `effect` and `set`. The strict loader stays in `cmd`, because it also validates the daemon, checks and git. `{"set":"se-tools"}` is expanded from one list: it moves to `host/broker` as `SEToolsGrants()`, and `cmd` keeps `var sePresetGrants = broker.SEToolsGrants()`, so its users do not change (V10). Like `hasGrant`, the reader looks at the effect only. A grant in neither closed form makes the preset "not judged". A `cmd` test feeds the same bytes to both readers and fails if they disagree (AC14).

### 3.2 Which words of a command are paths

The scanner is a small quote-aware splitter, not a shell. It never runs anything.

- Every argv form: keep `argv[0]` as the profile wrote it, before resolution. When it holds a `/`, it is judged by the path rules, with its symlink chain. Bare names stay with `doctorExecTools`. In practice only an absolute `argv[0]` gets here. The loader refuses a relative one that holds a `/`, so that profile already has its own error line, no finding, and never `ok` (V28).
- Other argv forms also emit every later item that holds a `/`, except shell invocations with bundled `-c` or options preceding `-c`, which retain only argv[0] and are marked not judged.
- `sh -c SCRIPT`: split on whitespace and on `; & | ( )` and newline, honouring quotes. Later argv items are only `$0` and arguments.
- `cd WORD` moves the current directory for what follows, and `( … )` restores it. If WORD holds `$`, the directory becomes unknown and later relative words are not judged.
- Skipped words: options (`-x`), words holding `$ * ? ~ = :` or a backtick, words whose clean form leaves the repo, redirects with their targets, and the operands of commands whose paths need not exist: `[`, `test`, `echo`, `printf`, `trap`, `find`, `mkdir`, `touch`, `rm`.
- `ln -s TARGET NAME` marks NAME, and everything below it, as linked by the command. TARGET is itself judged as an absolute path. This is the hand-edited live shape.
- Not judged, and the report says so: a script with an unclosed quote, a comment, a here-document, a process substitution or compound syntax (`if`, `{`, `[[`, `env`, an assignment, `pushd`), and an `ln -s` with several targets, `-t`, or a name built from a variable.

Facts for a relative word come from git and the disk, not from a list of directory names. The first is `git --no-lazy-fetch -C <repo> ls-tree -t -z --name-only refs/heads/<base> -- <paths>` through `worktree.Output`, one call for each (repo, base). An absent path prints nothing with exit 0. A missing base exits 128 and makes the facts unknown, so there is no finding (V12). The second is `os.Lstat` in the preset's checkout.

**What a repo's own git config could run.** Measured with a hostile config: fsmonitor, hooks, an alias named `ls-tree`, pager, external diff, textconv, filter and credential helper. `ls-tree` ran none of them. `git status` ran the fsmonitor program in the same repo (V12). There is one exception: in a partial clone with a missing tree, plain `ls-tree` starts the configured remote helper to fetch it. `--no-lazy-fetch` stops that. Git then exits 1 and the facts are unknown. A git too old for the flag also gives unknown facts.

**False positives.** A setup that creates the path in each worktree itself while the main checkout also has it. An argument that is an output path left over in the checkout. Both are why the mark is a warning.

Two more from the plan judge: a path that passes through a tracked symlinked directory, and a path whose letter case differs from the tracked name on macOS.

**False negatives, all deliberate.** (0) A script with a comment or a here-document is not judged at all. (1) A path absent from the tree and from the checkout. This keeps `ple` silent, but it also misses `.venv-adk212` and `.venv-adk1391` in platform-source. That profile is still flagged for `.venv` (V13). (2) A path built from a variable, or used inside a script the command runs. (3) A profile that no preset names: there is no repo to compare with. The report lists it as "not checked". Today those are `sunholo-cli` and `ailang-compiler` (V13). (4) The local base branch can lag the remote. An episode may start from the fetched remote base (V14). (5) An absolute path that exists nowhere but is covered by `read_roots`. This has happened: cphu-aipla-app's `ruff-file` ended in exit 126 five times, because `backend/.venv/bin/ruff` is absent from the main checkout (V27). This sprint does not judge it.

Prototype over the 14 live profiles: 46 path words, 4 command findings in 3 profiles, 0 false positives on hand review, 0.5 s in total (V13).

### 3.3 Surfaces: two

**`doctor`, full pass only.** One line for each finding, named `exec check`, class `exec`. Every code has the mark `!`. It skips the profiles that `/v1/health` lists as left out. `toolchain-not-in-worktree` must be `!`, because of `ple` and QUICKSTART §10. `long-grant-missing` is `!`, because short-only can be the operator's choice. `toolchain-outside-read-roots` is `!`, because one broken command does not make World unhealthy, and a ✗ changes `doctor`'s exit code (V7). The check never runs a profile command and never edits a profile or preset. With no finding `doctor` prints one `✓` line with the number of profiles checked and the names not checked. `--quick` does not run it.

**`/surface/repos`.** The handler adds `check` (`ok`, `review`, `not-checked`), `check_loaded` (true only when the judged digest is the loaded one) and `findings` to each active row, under a 3 s budget from the request context. On timeout the rows are served with `not-checked`. `readSurfaceProfiles` becomes a wrapper over a helper that also returns the parsed profiles. Its other callers do not change (V6), and no file is parsed twice. Parsing all 14 takes about 0.6 s today (V13). The page adds one pill and one line per finding to the existing card. No new card, page or button.

**`profile activate` does not print it.** Activation has no repo argument, and the issue is only visible against a preset, which is usually written after activation. Its checks and output stay as they are.

### 3.4 `profile init` proposes worktree-safe commands

It stays a proposal. serve, activation and the parser do not change.

- **Go.** `go-test` gets `long_timeout_ms` 1,200,000 and `go-vet` 600,000, as in the live profile (V2). The values live in `initShapes`, which `profile preview` also uses through `assembleProposal`, so the bytes stay equal by construction (V15).
- **Python, when `<root>/.venv/bin/python` exists and no editable install is found.** The commands use the absolute path. `ruff-file` is skipped with a reason when `.venv/bin/ruff` is absent. Two live venvs have no ruff, so today's proposal for them holds a dead command (V13).
- **Python, the interpreter's symlink chain.** Init resolves the chain of `<root>/.venv/bin/python` and covers every hop in `read_roots`, not only `<root>/.venv`. `interpreterRoots` already does most of this: it adds the install directory of each hop outside the repo, and the realpath's (V27). New are `<root>/.venv` itself and a guard. If a hop is still under no root, for example one elsewhere inside the repo, init keeps today's relative shape and prints why. So `toolchain-outside-read-roots` can never flag init's own proposal. The premise is common: 29 of the 31 venvs found on this machine resolve under HOME (V27).
- **Python, editable installs.** An editable `.pth` entry puts a source tree on the import path. Whenever an absolute `.pth` entry exists, including one that names the profile's root, or an editable finder (`__editable__*.py`) exists, init keeps the relative shape. It prints an explicit note: run the install in each worktree before the episode. There is no exception for the profile's root. The worktree wins for a package it holds, but a package that exists only in a readable main checkout is imported from there, so a test can pass on code the agent's branch does not have (V17).
- **What that leaves.** Of the four venvs at live profile roots that a preset names, three keep the relative shape and one (ailang-parse) gets the absolute one (V16). The hand-edited cphu-aipla-app profile uses the absolute shape with an editable venv. Init would not propose it.
- **Node, when `<root>/node_modules` exists.** The command becomes `sh -c '[ -e node_modules ] || ln -s <abs>/node_modules node_modules; exec node node_modules/vitest/vitest.mjs run "$@"'`, and `<abs>/node_modules` is a read root. This is the live shape (V2). **What checks `node` here:** `argv0InToolchain` reads `argv[0]` from the `initShapes` entry, not from the proposal, and skips `sh` (V27). So the map entry must stay `node …`, and the `sh` wrapper is built after that check. Then a missing `node` is still refused. The profile parser checks only `sh` for this command. If the map entry itself became `sh`, only the lookup in `resolveInitNode` would remain.
- **The link can enter a commit.** An ignore pattern `node_modules/` does not match a symlink, so git lists the link as untracked (V18). When `git -c core.fsmonitor=false check-ignore -v`, through `worktree.Output`, answers with a pattern ending in `/`, init prints a note to add `node_modules` without the slash. It edits nothing.
- **Neither exists.** Today's relative shapes, with a note to install in each worktree.
- No new full-suite command for Python or Node in this sprint (§7). Absolute paths are quoted with the existing `shellQuote`. The dependencies are the main checkout's. A branch that changes its lock file needs its own install, and init prints that.

### 3.5 Friction banner and Assistant action: defer

What is visible today when a call times out: the agent gets `timed_out: true` and the duration. `episode-status` counts timeouts. The repos page and the workbench script have no text for it (V19). When the tool is missing, the agent gets exit 126 or 127 with the shell's message in `stderr`. Sections 3.3 and 3.4 remove the two measured causes, so the banner and the action wait (§7).

One existing text could cheaply name the long lane. Agents are told to call `workspace-exec` with no command, and that refusal lists bare names (V20). It could print `go-test (long: workspace-exec-start)`. r1 planned to build this. r2 deferred it, to keep each milestone within 250 lines.

### 3.6 Why is this not a package?

The check reads operator files, git and the disk, and its callers are the CLI and the daemon. A package transition cannot read those by design. Only the decision is pure, and that has an `.ail` law. Nothing is added to `world/`.

### 3.7 Where is its `.ail` law?

Two laws are appended to `design_docs/sketches/onboarding.ail`: `longGrantMissing(holdsExec, holdsLong, longCommands)` and `toolPathFinding(known, absolute, underHome, covered, inBaseTree, inCheckout, linked)`, which returns 0, 1 (not in worktree) or 2 (outside read roots). `known` is false for a git error, a dynamic directory, and a path under the state dir or workspace root; then the result is 0. The two laws have `ensures` and 13 named rows. A scratch draft verifies 2 of 2 on v1.0.0. Dropping `linked`, or judging an unknown absolute path, each gives a counterexample and 2 failing rows (V21). `TestExecCheckLaws` replays the parsed rows through the Go mirrors with `host/sketchtest`. Splitting words and reading facts are decoding and I/O, so they stay in Go.

## 4. Milestones and files

| M | Files | Prod | Tests, docs |
|---|---|---|---|
| **M1** `profile init` | `cmd/ailang-worldd/profile_init.go` 66; `profile_init_test.go` 120; `testdata/profile-init/*.json` 15; `docs/QUICKSTART.md`, `docs/USE_WORLD_ON_YOUR_REPO.md`, `docs/presets.md` 25 | 66 | 160 |
| **M2** law and scanner | `design_docs/sketches/onboarding.ail` +34; `scripts/verify_ail.sh` +2/−2; `design_docs/semantic-laws.json` +1; `host/execcheck/law.go` (new) 25; `host/execcheck/words.go` (new) 82; `host/execcheck/{law,words}_test.go` (new) 98 | 146 | 98 |
| **M3** one grant list, preset reader | `host/broker/se_tools_grants.go` (new) 20; `cmd/ailang-worldd/session_new.go` +1/−13; `host/execcheck/preset.go` (new) 25; `cmd/ailang-worldd/execcheck_agreement_test.go` (new) 35 | 59 | 35 |
| **M4** check and facts | `host/execcheck/check.go` (new) 62; `facts.go` (new) 45; `{check,facts}_test.go` (new) 100 | 107 | 100 |
| **M5** scan, surfaces, acceptance | `host/execcheck/scan.go` (new) 30; `cmd/ailang-worldd/doctor.go` 34, `doctor_hosts.go` 1; `host/daemon/surface_onboarding.go` 25; `host/surfacepage/repos/repos.js` 14; `scan_test.go`, `testdata/live-shapes.json` (new) 60; surface and doctor tests 70; `docs/QUICKSTART.md` 10 | 104 | 140 |

Totals: 226, 244, 94, 207, 244. Order: M1 to M5. If a milestone measures over 250, the planner adds a milestone. It does not trim tests. **Goldens, censuses and pins that move:**

| Pin | Change and how to derive it |
|---|---|
| `verify_ail.sh` `REQUIRED_VERIFIED` for `onboarding.ail` | Add the two names. |
| `verify_ail.sh` Leg 2j `rows` | Add `"longGrantMissing": 4, "toolPathFinding": 9`, counted from the sketch's rows. |
| `LEG1_MODULES` and its copy in `module_manifest_gate_test.go` | No change, because the laws go into an existing module. |
| `semantic-laws.json` | One new `bindings` row. `host/lawratchet` scope is unchanged. |
| `testdata/profile-init/ailang-world.commands.json` | Add the two `long_timeout_ms` values, copied from the live profile, and update its `source` text. |
| `testdata/profile-init/` | New `twilightgame.commands.json`: the live `test-file` argv, with the home path replaced by `/abs`. The shape test applies the same replacement to what init wrote. `platform-source.commands.json` stays: the absolute Python shape must equal it once the `/abs/` prefix is removed. cphu-aipla-app's commands start with `cd backend`, which init does not write, so they are only a scan fixture. |
| `TestProfileInitPythonUvRepo` | `read_roots` gain the fixture's `.venv` beside the two interpreter directories it already expects. The fixture gains a `ruff` file, and a second case lacks one. Command name lists do not change. |
| `profileHelp`, `doctorHelp` | New text. The tests match substrings, not the whole help. |
| `doctor.go` header | "READ-ONLY BY CONSTRUCTION" stays true. Add: the full pass also runs `git --no-lazy-fetch ls-tree` through the scrubbed, time-limited `host/worktree` site (V26). It reads objects only and starts no program from the repo's config (V12). "The only exec in --quick" stays true. |
| `contextRootPins` | No change. `doctor` uses `budgetContext` and the daemon uses the request context (V22). |

**Conflict Surface, open work.** #1150 changes `host/surfacepage/app/app.js` and one test. #1027 and #1028 change mission docs and the website. None of these files is touched here (V23). The main checkout's uncommitted edits to `app.go`, `daemon.go` and `surfacepage/app.go` are avoided too.

**Conflict Surface, existing code that overlaps** (V25). New here: the scanner, the facts, the preset reader and the findings.

| Existing | Relation |
|---|---|
| `broker.ParseExecProfile` | Reused as is. The only profile parser. |
| `renderExecSettings` | Not called: it needs one episode's paths. §3.1 restates its read rule, and its own golden test pins that rule (AC15). |
| `doctorExecProfiles`, `doctorExecTools` | Kept. The first owns "left out at startup", and those profiles are skipped here. The second owns a bare `argv[0]`. The path rules judge one that holds a `/`. |
| `readSurfaceProfiles` | Becomes a wrapper over the helper that also returns the parsed profiles. |
| `readSurfacePresets` | Kept. It serves display fields and only counts grants. |
| `loadLaunchPreset` | Kept, strict, in `cmd`. AC14 binds the lenient reader to it. |
| `sePresetGrants` | The list moves to `host/broker`; the name stays in `cmd`. |
| `worktree.Output` | Reused. No new subprocess site. |

## 5. Acceptance criteria

| AC | Criterion | Mutant | Killed by |
|---|---|---|---|
| 1 | Go mirrors agree with every parsed `.ail` row | Go drops `!linked` | `TestExecCheckLaws` |
| 2 | The scanner honours `cd`, subshells, quotes and `ln -s` | `)` does not restore the directory | `TestWords/subshell` |
| 3 | A dynamic `cd` stops judgement of later relative words | Treat the unknown directory as the root | `TestWords/dynamic-cd` |
| 4 | Two presets, one with and one without the long grant: only the second is named | Ignore `Workspace.ExecLong` | `TestScanLiveShapes/long-grant` |
| 5 | A tracked script gives no finding, an ignored venv does | Skip the `ls-tree` fact | `TestScanLiveShapes/tracked-script` |
| 6 | An unknown base gives no finding and is reported as not checked | Read a git error as "not in the tree" | `TestScanUnknownBase` |
| 7 | A symlink hop outside `read_roots` is found | Judge only the literal path | `TestScanReadRoots/alias-hop` |
| 8 | `doctor` prints `!`, exits 0, creates no file, and `--quick` is silent | Use `markFail` | `TestDoctorExecCheck` |
| 9 | `/surface/profiles.json` carries the findings and the page shows them; a spent budget still serves the rows | Drop `findings` from the row; return an error on timeout | `TestSurfaceProfilesFindings`, `TestReposPageProfileFindings` |
| 10 | A proposal from a repo with `.venv` and `node_modules` uses the absolute path and the link, and (from M5) `Scan` finds nothing in it. The fixture's `bin/python` links into a fake HOME directory outside `<root>/.venv`. A hop that no root covers gives the relative shape and a reason | Write the relative path; add only the literal venv dir to `read_roots`; drop the guard | `TestProfileInitWorktreeSafe`, `/interpreter-hop`, `/uncovered-hop` |
| 11 | Init declines the absolute interpreter when an editable `.pth` names the main checkout, including its root, or an editable finder exists. It prints the per-worktree install note. The fixture holds a package only in the readable main checkout | Accept a target equal to the profile's root; skip the finder | `TestProfileInitEditableVenv/root-target`, `/finder` |
| 12 | Preview bytes equal init bytes, with the long limits present | Set the limit in `runProfileInit` only | `TestProfilePreview` |
| 13 | A path under the workspace root or state dir is "not judged", and a `deny_read` pattern changes no finding | Leave the two roots out of `known`; apply `deny_read` to absolute paths | `TestCheckAbsolute/world-dirs`, `TestCheckAbsolute/deny-read` |
| 14 | Both preset readers agree on the exec and long grants, for the effect form and the set form | Ignore `set` in the lenient reader | `TestExecCheckReadsGrantsLikeTheLoader` |
| 15 | The rendered read rule is still the one §3.1 states | Add the workspace root to `allowRead` | `TestRenderExecSettingsGolden` (exists) |
| 16 | A profile edited on disk but not reloaded shows `check_loaded: false`, and the page says it is not the loaded one | Compare the disk digest with itself | `TestSurfaceProfilesFindings/edited-on-disk` |
| 17 | Unparsed and left-out profiles get no finding and keep their own line | Scan left-out profiles | `TestDoctorExecCheck/left-out` |
| 18 | A partial clone's remote helper never runs | Drop `--no-lazy-fetch` | `TestFactsNoLazyFetch` |
| 19 | An absolute `argv[0]` under HOME and outside `read_roots` is found, also when only a hop is outside | Start the scanner after `argv[0]` | `TestCheckArgv0/absolute` |
| 20 | `ParseExecProfile` refuses `argv: [".venv/bin/python"]`, and the surfaces show its error with no finding and no `ok` | Report `ok` for a profile that did not parse | `TestCheckArgv0/relative-refused` |

**Acceptance run.** `TestScanLiveShapes` reads `testdata/live-shapes.json` and builds temporary git repos from it. Names are kept only where this repo already publishes them. Home paths become `/abs`. Expected:

| Fixture | Expected |
|---|---|
| M1: the five World presets, plus a sixth with the long grant | One `long-grant-missing` finding that names exactly five presets, `go-test` and `go-vet` |
| M3: platform-source, `.venv` in the checkout | `toolchain-not-in-worktree` for `.venv/bin/python` and `.venv/bin/ruff` |
| M3: cphu-aipla-app and twilightgame, before the hand edit (rebuilt from the recorded errors, not copied) | A finding for each |
| M3: the same two, with their current live commands | No finding. This shows only that the check is silent, not that the commands work (V27) |
| M4: ple, no `.venv` in the checkout | No finding |
| A profile edited on disk after serve loaded it (Surface test) | Findings for the disk file, `check_loaded: false` |

After the merge the operator runs `doctor` from the new build. The expected live result is V1's five presets in one line, and three profiles for V13's paths.

## 6. Rollout

1. The new `doctor` and `profile init` work as soon as the CLI is built. The repos page needs the attended service upgrade.
2. For the five presets, the operator adds `{"effect": "Workspace.ExecLong", "scope": "worktree", "budget": 50}` to `grants`, then runs `ailang-worldd preset check <name>`. World does not do this: it is a grant. The live presets that already have it use 50 or 100 (V1).
3. **Editing a preset makes its standing allowance stale**, because the allowance binds the preset's hash (V24). The operator re-grants it with a passkey on `/surface/repos`. Running episodes keep the grants they were minted with.
4. For the flagged profiles, the operator either keeps the per-worktree install and accepts the `!`, or re-runs `profile init --out <new file>` and compares. A changed profile loads at the next restart of serve, and it makes allowances bound to its old digest stale too (V24).

## 7. Deferred, with the reopening condition

| Part | Reopens when |
|---|---|
| Mid-episode banner and "Fix profile for next run" | Within 30 days after the upgrade and the preset fix, 10 or more recorded calls outside `ple` end at the short limit on a long-capable command, or exit 126 or 127 for a missing tool |
| Full-suite Python and Node commands with a long limit from `profile init` | An operator adds one by hand to a new proposal, as the live cphu-aipla-app profile has (V2) |
| Marking long commands in the command list (§3.5) | After the preset fix, an agent that holds `Workspace.ExecLong` times out on a long-capable command through `workspace-exec` |
| `preset init` adding `Workspace.ExecLong` itself. Today it adds only `Workspace.Exec` (V10) | The operator asks for it. It widens a default grant, so it is a human decision |
| A finding for a path missing from both the tree and the checkout | A recorded failure in a profile that the check calls `ok` |
| Several roots in one profile (`backend` and `frontend`) | A second monorepo needs hand edits after `profile init`. A profile has one root today |

## 8. Alternatives considered

- **Run each command in an empty directory**, as the issue proposes. Rejected: it runs repo code, needs the sandbox, takes minutes, and would fail `ple`.
- **A list of names** (`.venv`, `node_modules`). Rejected: it misses `.venv-adk212`-like names and flags tracked files. Git knows the answer.
- **Print it in `preset check` too.** Rejected for now: a third surface, and `doctor` covers every preset at once.
- **Link `.venv` like `node_modules`.** Rejected: the absolute path puts no file in the worktree that could be committed.

## 9. Quorum log

Round 1, on r1: BLOCKED 3 of 3. None disputed the direction.
- **gpt-6.3-astra**: "only the read roots" contradicted V11. Fixed in §3.1: worktree and cache are named, paths under the state dir and workspace root are not judged, `deny_read` is ruled on. AC13, AC15.
- **gemini-4-neon**: overlaps with existing code were missing, and `execcheck` cannot import `cmd`. Fixed: one grant list in `host/broker`, an agreement test, disk bytes with a loaded flag, an overlap table. AC14, AC16, AC17.
- **glm-5.4**: names without evidence rows. Fixed in V25 and V26. Checking git's behaviour found the lazy-fetch exception. AC18.
- **Cost**: the additions did not fit four milestones of 250, so full-suite commands and the command-list text moved to §7.

Round 2, on r2: astra, glm-5.4 and kimi-k3.1 BLOCKED. gemini was unreachable. None disputed the direction. Each gave a fix, and r3 applies it.
- **gpt-6.3-astra**: the profile-root exception for editable installs is unsafe. Fix: exception removed, install note printed, AC11 fixture. Reading: with the root in a `.pth`, a package only in main was imported from main (V17).
- **glm-5.4**: init could propose a venv whose interpreter hops its own rule flags. Fix: every hop covered, or the relative shape with a reason. AC10. Reading: `interpreterRoots` already covers hops outside the repo, but gives no root for a hop inside it (V27). It also asked what checks `node` behind `sh`. §3.4 now answers from the code.
- **kimi-k3.1**: `argv[0]` was never judged as a path. Fix: first scanner bullet replaced, AC19 and AC20. Reading: the loader accepts an absolute one and refuses a relative one (V28).

Plan judge round 1 (sonnet, FAIL 68): the batched `ls-tree` without `-t` drops a tracked directory when a path below it is in the same call, which is a false finding. Measured again by the controller on git 2.54.0; `-t` fixes it. The other rulings are CA1 to CA9 in the sprint plan. The page also shows the path of a finding, with HOME as `~`.

## 10. Verification Log

C rows are the controller's measurements of 2026-12-22. V rows were run for this design at `b318af87`. `P` is `~/.ailang-world-exec/profiles`, `S` is `~/.ailang-world/presets`.

| # | Command or place | Observed |
|---|---|---|
| C2, C3 | controller: recorded `workspace-exec` results, live store, outside `ple`. C3: controller: same store | Ended at 9 s: ailang-docs docusaurus-build 69 and docs-sync 60, ailang-world go-test about 54, ailang-symbiosis go-test 8. Those profiles gained `long_timeout_ms` on 2026-12-16. Not re-run. C3: platform-source 4 of 4 (exit 126 or 127), cphu-aipla-app 8 (exit 126), `MODULE_NOT_FOUND` once each for twilightgame typecheck, cphu vitest, cphu vitest-file. Not re-run |
| C4 | controller: same store | `ple`: 19,056 successful calls with a relative `.venv`. Not re-run |
| V1 | Python over `P/*.json` and `S/*.json`: grants against `long_timeout_ms`; `ls S/*.json \| wc -l`; `ls P/*.json \| wc -l` | Exactly the five presets named in §1. Control: 7 other presets hold both grants, with a long budget of 50 or 100. 31 presets (the controller's brief said 32), 14 profiles |
| V2 | Python print of `P` commands | cphu: absolute `backend/.venv/bin/python` and `[ -e node_modules ] \|\| ln -s …`, both under `read_roots`, `pytest` and `vitest` 900000. twilightgame: the same link shape. ailang-world: go-test 1200000, go-vet 600000, no value on gofmt-l |
| V3, V4 | `cmd/ailang-worldd/profile_init.go:152,157`; `detectInitIn`. V4: `docs/QUICKSTART.md:1461` and the line above it, under `### 10.` | `exec .venv/bin/python -m pytest …`; `node node_modules/vitest/vitest.mjs run`; kinds go, python, node, ailang. `grep -c long_timeout_ms` on the file is 0; control: `host/broker/exec_profile.go` has it. V4: `… && uv sync --frozen`; `… && npm ci …` in the new worktree |
| V6 | `host/daemon/surface_onboarding.go:64`; `grep -n readSurfaceP host/daemon/*.go`; `host/daemon/workspace.go:237` | Row fields are state, probe_status, exclude_reason, root, commands, digest, error; the digest is the disk file's. Also called in `surface_allowances.go:225,408`, `surface_app_assistant.go:283` and the `profile list` verb. `healthProfiles` returns each loaded profile's digest and the left-out ones |
| V7, V9 | `doctor.go` `add`, `doctorExecProfiles`; `doctor_hosts.go:20-33,200-268`. V9: `grep -ci preset` over `doctor.go`, `doctor_hosts.go`, `doctor_service.go`; `git grep -l execcheck -- host cmd` | Only `markFail` raises the exit code. `exec tools` checks `Argv[0]` only. Class `exec` is 13. V9: 0 in each (control: `ExecProfile` counts 4 in `doctor.go`), so `doctor` reads no preset. No `execcheck` anywhere |
| V8, V19 | `git grep -n "Fix with\|Profile gap" -- host/surfacepage`. V19: `grep -n timed_out` over `app.js` and `repos.js`; `handlers_exec.go:254,452`; `episode_context.go:498-530` | Two lines, both "Fix with World Assistant": `app/app.js:3200` (`refusedReposHTML`) and its test. No "Profile gap". V19: 0 matches in the two scripts (control: `refused` matches in `app.js`). The result sets `timed_out`. `episode-status` counts it |
| V10 | `preset.go:588`; `session_new.go:159-170,713`; `grep -rn sePresetGrants cmd host` | `preset init --se-tools --profile` adds `EffectWorkspaceExec` only. The se-tools set has ten entries, with `EffectWorkspaceExec` and no long one. `hasGrant` compares the effect only. All users are in `cmd`: `episode.go`, `session_new.go` and two test files |
| V11 | `host/broker/exec_settings.go:118-130`; `exec_protected.go:322`; Python over `P` for `deny_read` | `allowRead` is worktree, cache, read roots, and on linux the seccomp dir. `denyRead` is HOME, state dir, workspace root, then `deny_read` joined below the worktree. 0 of 14 profiles set `deny_read` |
| V12 | Scratch repo, git 2.54.0: `ls-tree` on a tracked and an absent path, then a missing ref; the hostile config of §3.2 with a program that logs each run; a partial clone with one tree object deleted | Prints only the tracked path, rc 0. Missing ref: rc 128. Hostile config: nothing ran; control `git status` logged the fsmonitor run. Missing tree: plain `ls-tree` ran the remote helper; with `--no-lazy-fetch` it did not, rc 1. `/usr/bin/git` 2.50.1 accepts the flag |
| V13 | Scratch Python prototype of §3.2 over `P` and `S` | 46 words. Findings: platform-source `.venv/bin/python` and `.venv/bin/ruff`, ailang-parse `.venv/bin/python`, and one private profile's `.venv/bin/python`. No finding for ple (7 presets, absent from the checkout), cphu, twilightgame or ailang-docs. `.venv-adk212` and `.venv-adk1391` absent from the checkout. `.venv/bin/ruff` absent in ailang-parse and the private profile. No preset for ailang-compiler and sunholo-cli. 0.5 s. Separately, `profile list` built from HEAD: 0.6 s warm, 2.5 s first run |
| V14, V20 | `episode_preset.go:221`. V20: `handlers_exec.go:310,316`; `exec_long.go:292,306`; `hosts_awareness.go` `worldUsageTips` | Uses `worktree.ResolveFreshBase` when it answers from the remote. V20: All four texts join bare `sortedKeys` names. The tip says "call workspace-exec with no command to list commands" |
| V15 | `profile_preview.go:202,207`; `go test ./cmd/ailang-worldd -run '^(TestProfileInitShapesMatchTheMeasuredProfiles\|TestProfilePreview\|TestDoctorHelpAndAPIKeyGuard)$'` | Preview calls `assembleProposal` and `proposalBytes`. Tests ok |
| V16 | Absolute lines in `site-packages/*.pth` of the four venvs at live profile roots that a preset names | Three have an editable entry: two name their own profile root, one names a different checkout. ailang-parse's venv has none |
| V17 | Scratch venv, run from a worktree copy. (a) `.pth` names `main/src`. (b) `.pth` names the main checkout's root; package `both` is in main and worktree, `onlymain` only in main; main is readable | (a) `src/` layout imports `main`; with `main` unreadable, `ModuleNotFoundError`. (b) `both` comes from the worktree, `onlymain` comes from **main**. Control without the `.pth`: `onlymain` gives `ModuleNotFoundError`. That init declines this case is AC11's test. It is not built yet |
| V18 | Scratch repo with a `node_modules` symlink, `git status --short` | Pattern `node_modules/`: `?? node_modules`. Pattern `node_modules`: not listed |
| V21 | Pinned v1.0.0 `ai-check`, `verify` and `test --format json` on a scratch draft | 2 verified, 0 errors, 13 tests, 0 failed. Mutant without `linked`, and mutant that judges an unknown absolute path: each 1 verified, 1 counterexample, 2 failed |
| V22, V23 | `host/store/context_roots_test.go:17-`; `doctor.go:303,533`. V23: `gh pr diff <n> --name-only` for 1150, 1027, 1028; `gh pr list --state open` | `cli.go\|budgetContext\|Background: 1` is the pinned root. `doctor` already calls it. V23: Only those three are open. No path in §4 appears |
| V24 | `host/daemon/surface_allowances.go:126,429` | `checkSurfaceAllowanceStale` answers "preset changed" when the file's hash differs from the stored one, and "exec profile changed" when the digest does |
| V25 | `git grep -n` for each name | `ParseExecProfile` `exec_profile.go:147`; `renderExecSettings` `exec_settings.go:106`; `TestRenderExecSettingsGolden` `exec_settings_test.go:170`; `doctorExecProfiles` `doctor.go:353`; `doctorExecTools` `doctor_hosts.go:200`; `readSurfacePresets` `surface_onboarding.go:143`; `handleSurfaceProfiles` `:208`; `loadLaunchPreset` `preset.go:336`; `presetGrant.UnmarshalJSON` `:95`; `preset check` `:674`; `initShapes` `profile_init.go:144`; `argv0InToolchain` `:583`; `shellQuote` `episode.go:754`; `sketchtest.Load`, `Pick`, `Replay` `sketchtest.go:39,89,107` |
| V26 | `host/worktree/worktree.go:38-68,93,169-190`, read | `Output(ctx, git, args)` goes through the one `runGit`. The child environment drops the registry variables, every `GIT_*` and `WORLD_SESSION`. HOME stays, so the operator's own git config still applies. The limit is 30 s, or less through `WithCommandTimeout`; then git is killed. Output over 8 MiB is an error. `GIT_*` is dropped, so the no-lazy-fetch switch must be the flag, not the variable |
| V27 | `profile_init.go:583-588,676-721` read; `profile init` built from HEAD on two scratch repos; `os.path.realpath` of every `.venv/bin/python` link under `~/dev` (depth 6); cphu-aipla-app's chain against its `read_roots`; `ls` of its ruff. Controller: recorded calls in the live store by profile digest, not re-run | Link through an alias directory: `read_roots` held the alias and the real install directory. Hop elsewhere inside the repo: no `read_roots`. 29 venvs resolve under HOME, all to uv's cpython-3.12.13; 2 resolve outside HOME. All three cphu hops are covered. Its `backend/.venv/bin/ruff` is absent. `argv0InToolchain` reads `initShapes[name].cmd.Argv[0]` and skips `sh`. Controller: cphu pytest-file 2 ok, vitest-file 16 ok, ruff-file 5 with exit 126. Every recorded cphu and twilightgame call has a digest that is not the current file's, so there are zero recorded calls under the current bytes |
| V28 | `profile list --profiles-dir <scratch>`, built from HEAD, on three profiles that differ only in `argv[0]`; `exec_profile.go:572-608` | `.venv/bin/python`: `argv[0] ".venv/bin/python" is neither a bare name nor an absolute path`. `/bin/ls` and `ls`: both load |
