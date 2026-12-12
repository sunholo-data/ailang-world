# Row 269 — UI Profile & Preset Onboarding

- **Status** **SUPERSEDED** (iteration 521) by the split under [D-WORLD-141](../world-mission.md) = C. Was r1 (iteration 478), re-quorum BLOCKED 3 of 3 on §2.4 alone (§10).
  §2.1–§2.3 and §2.5 moved to [`w-ui-profile-propose-and-presets.md`](w-ui-profile-propose-and-presets.md) (row 269 Phase 2a).
  §2.4 activation moves to a separate future design (row 269 Phase 2b): measure live load (A) first, restart (B) only if A fails. The rest of this doc is history.
- **Provenance** Filed attended 2026-11-25. Measurement base `90c7b40a` (W01).
- **Dependency** [Row 243 V4](w-world-address-bar-verbs-v4.md) §2–§3 and §5.1–§5.2.

**Phase 1 — landed.** PRs #664 and #665 delivered `/surface/profiles.json`,
`/surface/presets.json`, the Repos page, and the `profile list` / `preset list` Read verbs (W01–W02).

## 0. Phase 2 scope

On the installed World service, an operator uses Repos to generate, review and save a new exec
profile proposal, activate it, and create a launch preset. The browser then opens the existing V4
episode start review with that preset. Each of the three configuration actions has its own passkey
confirmation. Starting the episode requires a fourth, under V4. The attended service and key
setup happens once, before this walkthrough. Profile and preset replacement and deletion stay in
the attended terminal lane. Profile activation may briefly interrupt the surface.

## 1. Measurements and premises

| ID | Measured at base | Consequence |
|---|---|---|
| P1 | The daemon loads profile files during startup. The episode CLI refuses a missing or changed digest and directs the operator to restart `serve` (`episode.go:538–545`, W03). | Activation writes a file and starts a new serving generation. |
| P2 | Loader/prober calls and the reload scan are in W03–W04. A one-shot daemon retry can promote a timed-out profile from its **boot snapshot**. It passes in-memory profiles to the prober and has no path to load newly placed files (W05). | Preserve that retry and treat a pending retry as provisional. |
| P3 | `profile init` writes `<project>.proposed.json`; startup skips it. `profile activate` parses the proposal (which computes the digest), checks the project and renames the file. The CLI has no independently supplied expected digest in that path (W03, W06, W07). | Reuse construction and parsing, with a separate signed byte fence and create-only install. |
| P4 | The terminal detector can run `go env` and `uv python find` in the input repo (W06). | The browser preview uses static reads and operator-pinned toolchain facts. |
| P5 | `preset init` constructs grants from inputs, performs Git/profile checks and creates the file with `O_CREATE\|O_EXCL`, mode 0600 (W08). | Reuse the schema and grant construction with frozen bytes and atomic create-only publication. |
| P6 | V4 `OperatorAction`, `OperatorArgv` and the queue's SQL restrict the envelope to `start` / `finish` and use an episode key. V4 has separate confirmation and runner proof APIs (W09–W10). | Give onboarding its own typed target, envelope and proof, on the same V4 runner. |
| P7 | The typed service controller's `Kickstart` uses `launchctl kickstart -k`. Existing service checks use in-flight/recent activity, and the CLI has no public `service restart` subcommand (W11). | Call the internal controller through a private, signed, fenced operation. Recent activity alone cannot prove quiescence. |
| P8 | Health projects loaded digests and exclusions. Workspace exec selection rejects an excluded or digest-mismatched binding. Startup's implicit sole-profile fallback depends on the number of loaded profiles and exclusions (W05, W07, W12). | Use health to observe the new generation, exercise both old and new bindings, and disclose any fallback change. |
| P9 | V4's start catalogue and launch runner explicitly narrow the agent to Codex at this base (W13). | First prove the browser walkthrough with Codex. The original headless `agy` exit needs the typed V4 extension in S6. |

## 2. Mechanism

### 2.1 Paths and toolchain facts

- The opt-in runner's attended install/replace flow writes `<runner-state-dir>/onboarding.json`
  (0600 under an operator-owned 0700 directory). It contains a version, named canonical allowed
  checkout roots with filesystem identities, a toolchain catalogue, and the canonical profile
  and preset directory identities from installed service configuration. Missing/empty/invalid
  configuration disables onboarding. The browser has no endpoint to edit it. Pin its raw
  digest and the installed service identity in every action. The profiles and presets directories
  must already exist, be operator-owned, lie outside checkout roots, state-backed worktrees
  and other agent-writable locations, and have trusted parent components.
- Only absolute paths on the rig. The root spelling is resolved and recorded at attended install.
  Reject NUL, empty path, relative input, `.` and `..` components and non-canonical separators.
  Compare root components exactly, then walk below the pinned root FD with no-follow opens.
  Require the stored case spelling at each step from directory entries, even on a case-insensitive
  volume. A sibling with the same prefix, case alias, symlink (even pointing inward), non-directory
  checkout or linked worktree is refused. Re-open by the same procedure after approval. Compare
  root and repo device/inode and the effective relative profile root before every new effect.
- Markers are bounded reads of regular, non-symlink files opened beneath the checkout FD. In S2
  start with root `go.mod` and the fixed Go command shapes. Use absolute, operator-approved toolchain
  directories and binaries with checked identities/digests, approved read roots, and fixed cache,
  argv, env, PATH and probe shapes. Browser input supplies no binary, shell text, flags, cache
  seed, environment or output directory. A missing marker, unsupported toolchain or file above
  the read cap refuses the draft. The preview runs no child and never evaluates repo config.
  S7 adds static Python, Node and AILANG detection under the same limits.

### 2.2 V4 confirmation and runner claim

Use a **sibling** `OnboardingAction` with confirmation kind `onboarding-action` and closed
action kinds `profile-propose`, `profile-activate`, and `preset-create`. V4 §3 specifies
episode-scoped actions, canonical episode argv and episode exclusion (P6). A configuration
target has neither episode authority nor an episode lock key. A sibling preserves the V4 byte
contract and lets start/finish proof types reject onboarding assertions. Use the same companion
LaunchAgent, runner ownership/heartbeat, credentials DB, key enrollment, V4 HTTP guards and card
ceremony. Add a versioned sibling table for drafts, actions and effect receipts in a credentials
migration. No second runner or browser-to-runner listener.

- Repos exposes three typed forms. GET and address-bar classification stay read-only. Add
  guarded V4-style POSTs for draft and confirmation and GETs by opaque action ID for card/status
  under `/surface/operator/onboarding/`. Repos is the entry point; no new bar grammar or CLI
  passthrough. Strict JSON with the V4 size/duplicate-key/type guards and per-kind closed inputs.
  The runner resolves bounded draft work from the private queue and returns a frozen review.
  Drafts consume the shared V4 pending budget (16); same operation id plus same input links to
  the original, same id plus changed input conflicts. At most one active action per target,
  keyed by store, destination-directory identity and filename. Inert drafts expire ten minutes
  after insertion regardless of runner progress. Browser polling and reload are reads.
- Canonical schema `world/onboarding-action/v1`. Encode compact JSON in declared field order,
  no trailing LF or HTML substitutions. The common fields, in order, are schema, id (random
  `oa-` + 32 lowercase hex), kind, V4 served store identity, installed service identity
  (fixed launchd domain/label, record/plist/build hashes, configured loopback address), policy SHA,
  checkout path and device/inode chain, destination dir path and device/inode, target basename,
  artifact SHA-256, kind-specific intent and exact rendered review text. Digests are lowercase
  hexadecimal SHA-256, tagged `sha256:`. Kind-specific fields are fixed typed records in the
  order in §2.3–§2.5. The reviewed artifact is stored separately as immutable bytes, capped at
  64 KiB, and rendered verbatim as escaped text including final LF. Sign its raw hash and the
  review plus change summary in the envelope, with a 128 KiB canonical envelope cap; reject an
  oversized review. Neither the submitted path string alone nor a reserialized document is proof.
- Use SHA-256 of those canonical bytes in
  `ASCII("world-onboarding-action/v1") || NUL || digest[32] || challenge[32] || expiryBE[8]`.
  Expiry is whole Unix seconds, strictly after now and at most 600 s from issuance. The WebAuthn
  challenge is unpadded base64url of SHA-256 of this message. Use enrolled WebAuthn with UV,
  exact RP/origin, revocation and monotonic nonzero counter checks. This schema admits passkeys
  only. Daemon CASes request to confirmed with passkey usage in one transaction. Replays return
  the existing status without advancing the counter or creating a second claim. The runner
  derives the message again, rejudges the durable assertion against the current key, and verifies
  claim owner/generation, status, expiry, all byte hashes and frozen host facts before each new
  effect. A row flag or an unsigned local invocation conveys no authority.
- Before a key, only capped inert queue/review records, ordinary reads and audit metadata may
  change. Neither the daemon nor runner creates profile/preset files, staging files, output
  directories, or restart reservations before confirmation. Draft rows carry no proof and are
  ignored by config loaders and effect dispatch. A `profile-propose` receipt becomes usable by
  activation only after its distinct verified claim and publication. The serving daemon continues
  to write approval metadata only for onboarding. It does not write either configuration directory.

| Durable state | Allowed next step |
|---|---|
| Draft / requested | Runner freezes the review once. Daemon accepts proof on the requested revision or records expiry. |
| Confirmed / claimed | Live runner acquires by CAS and revalidates proof before reserving. Attended V4 cancellation can win before reservation. |
| Running | Owner reserves, dispatches and records observed effects individually. Effect identities include action, kind, target and bytes. |
| Succeeded / failed / expired / cancelled | Retain status and operation tombstone. Proven pre-effect refusal is terminal for that action. |
| Uncertain | Retain effect reservation and prevent redispatch. Observation may prove the delivered outcome. Attended reconciliation handles unresolved effects. |

### 2.3 Profile proposal

1. The operator enters checkout path and project. The runner applies §2.1 and the existing
   project grammar, generates and parses the candidate in memory, and checks that proposal and
   active targets are absent. Review shows exact JSON, raw SHA, canonical checkout, target,
   and each command/probe/read root it grants. The variant binds project, effective relative
   root and selected toolchain identities, in that order. The target is `<project>.proposed.json`.
2. After confirmation and fresh proof/identity/hash checks, reserve the exact write and publish the
   frozen bytes in the pre-existing directory. All three kinds use the same install primitive:
   stage a 0600 regular file under a private FD, fsync, publish atomically without replacing
   (same-directory no-replace link/install), fsync the directory, then discard the private stage.
   Use bounded, file-descriptor-relative operations. Staging names cannot match a loader's file
   grammar. At publication, any occupied target (file, link, directory or case alias) is a conflict.
3. Record path, inode and SHA in the receipt. Recovery proves the installed inode matches the
   action's recorded staging inode and exact bytes before recording success. Matching contents
   alone are insufficient. Unproven publication is uncertain. On loss before reserve there is
   no file effect; on loss after reserve, recover evidence without blindly publishing again.
   Refresh shows the same proposal. The new proposal is inert for execution.

### 2.4 Profile activation — option (b), restart the installed serving job

- Activation starts from a successful proposal receipt in this store. Freeze and display the
  **same** bytes from the receipt, the expected source FD identity and absent active destination,
  and a summary explicitly authorizing one restart of the installed serving job. Variant fields,
  in order, are project, effective relative root, proposal action ID, proposal device/inode,
  source basename and restart target generation (current service/boot identity). Show that every
  configured profile is probed again, the Repos page may reconnect, and legacy episodes relying on
  implicit sole-profile selection may need an explicit project binding after onboarding (P8).
  Refuse a pre-existing, flagged or otherwise configured project identity and a service whose
  profile directory, sandbox configuration or boot identity cannot be attested.
- After the second passkey, the runner takes the shared service lifecycle exclusion used by
  attended service changes, records a store-scoped maintenance fence, and rechecks authority and
  bytes. This is new host wiring. Serialize changing/replacing that fence with launch/mint/finish
  admission. Cover browser and terminal entry points. New episode/exec work takes shared admission
  before effects, serving requests hold it for request lifetime, and the long-exec manager and
  supervision paths hold it through child exit/reap (including probe retries and asynchronous
  long runs). The fence bars new shared admission and waits at most 5 s for exclusive evidence.
  Recheck the credentials DB for unexpired nonrevoked episode sessions and reconcile supervised
  live/uncertain episodes/processes under the fence. Unknown process or session state counts as
  busy. Busy or unknown means no active-file write and no restart. Preserve the proposal, clear a
  proven untouched fence, and ask the operator to wait or finish the episode before a new review.
- With exclusive evidence, re-open the proposal safely, compare raw digest and source identity,
  revalidate the parsed project/toolchain and publish **the signed bytes** to `<project>.json`
  using §2.3. Keep the approved proposal and mark it activated in the UI when the active digest
  matches. A race with another create gives a conflict. Attended CLI profile and preset writes
  into the managed directories must take the same target lock. After the write's durable receipt,
  check freshness, proof, service and old boot identity, and installed bytes again, then reserve
  **one** controller call.
  Invoke the typed `Kickstart` on the approved installed serving label. The runner stays up.
  No binary/plist replacement and no arbitrary launchctl arguments. An old generation serves
  status/health while fenced, with episode and action admissions returning a maintenance refusal.
- The fence persists across either process dying. A new serving instance may run its normal startup
  probes while fenced. Read fresh health directly from the configured loopback address, without
  redirects. Match its new boot nonce, build, store and configuration, and verify that the
  receiving socket belongs to the launchd job's PID and process birth identity before and after
  readback. Unverifiable socket ownership is an unknown outcome. Old-generation health
  cannot clear the fence. Once the new generation is proven (including a generation with an
  exclusion), clear the fence by reservation CAS and resume normal operations. Ordinary health/
  status reads work during the fence; connections drop at restart and the card polls with bounded
  backoff using its original action ID. The credentials store, session records and worktrees
  persist. Successful activation displaces no live episode, revokes no session, and replays no
  interrupted request. Expired/revoked sessions stay so. Unrelated sessions and grants follow the
  new daemon's normal profile checks. Never remap an existing digest-bound session to a new digest.
- The daemon loads files in its existing order and alone decides admission based on all required
  probe arms. Success needs the exact project, source path and raw digest in new-generation health.
  For an exception reported by the daemon, show **installed, excluded** with escaped reason and
  affected file. Add a read-only per-generation observation of the raw SHA from the loader's
  original read, including parsed failures and pending/finished retry verdicts. If the file
  could not be read, show **daemon excluded this path, digest unverified** and its reason.
  For startup timeout with a scheduled retry, show **daemon still probing** until that one retry
  resolves. Observe for up to 240 s per attempt, covering
  the existing retry budget (W05). If health is unavailable, the generation/digest differs or
  the restart result is unknown, show **installed, outcome unknown** or **installed, digest
  changed** as appropriate. An observed new generation with a failed probe of another profile
  shows that exclusion as a separate warning on the same card.
- After file install, expired/revoked proof prevents a new restart dispatch. After restart reserve,
  reconcile through health and supervisor evidence even if approval expired; never send a second
  kickstart. Keep the file and durable outcomes. If the surviving daemon cannot be proven safe,
  retain the fence with a specific attended service recovery instruction. An attended operation
  under the same lifecycle lock may inspect the receipts, validate/repair configuration and
  restart or release a proven abandoned fence. A later normal restart or boot-snapshot retry may
  disagree with recorded history; current daemon health and admission always decide. The card
  labels its historical outcome with boot identity/time and separately shows current eligibility.

**Rejected option (a).** The retry callback handles a captured startup batch (P2). Turning it into
a reload path would require an authenticated receiver, fresh file admission and arbitration with
startup, retries, tool-state registration and active runs. Option (b) concentrates that authority
in normal startup and accepts an explicit, quiescent service outage. No reload signal is added.

### 2.5 Preset creation and start

- Review inputs are name, approved main checkout, local base branch, configured remote name
  (default `origin`), agent (`codex`, `agy`, `claude`), mode (`headless`, `interactive`),
  optional model from the runner's installed catalogue, `se-tools` opt-in, and optional active
  profile. S5 exposes the Codex headless start path; other saved agent/mode combinations display
  their V4 availability and cannot select a fallback launcher. Require `se-tools` with a profile.
  Derive the existing fixed grant template, scope, budgets, daemon, TTL and deadline (P5).
  Show every grant and the optional exec profile SHA. No arbitrary checks, grant JSON, credentials,
  repo-relative scripts or overrides. Require a profile made for this exact canonical checkout by
  §2.4, with a currently loaded matching digest and no exclusion. A blank profile may use the
  read-only or se-tools template without workspace exec.
- Reuse launch-preset decoding and pure validation. Before review, use bounded descriptor-relative reads of main
  checkout Git metadata to validate base ref, resolved commit, remote name and URL (no helper,
  hooks, includes, Git configuration execution or network). S5 supports ordinary main checkout
  metadata including packed refs; refuse linked/gitfile worktrees, external config/includes,
  symlinked metadata, malformed or missing refs/remotes, and unsupported layouts. Refuse remote
  helpers and URL rewrites. Allow explicit HTTPS and SSH URLs and compare the selected literal
  with normal launch resolution before start. The runner repeats these reads, the preset validator
  and live profile check before publish. Pin the checkout
  identity, preset name, base, base OID, remote name, remote URL SHA, agent, model, mode,
  se-tools, profile project, raw profile SHA and observed boot nonce, in that order. If any inputs
  drift, obtain a fresh review. The byte artifact is the existing preset schema's deterministic
  JSON, including final LF, parsed before review and rehashed before publication.
- After its own passkey and checked claim, install exactly those 0600 bytes at `<name>.json`
  via §2.3. Refuse invalid/reserved names, existing targets and missing/stale profile health.
  Observe the exact file receipt and catalogue availability before offering `Start episode`.
  V4 separately resolves and pins the preset, task, profile, grant vector and base for launch.
  A stale/excluded profile between preset creation and start must refuse exec eligibility;
  successful preset creation is never a standing authorization to launch or mint.

## 3. Threats and law placement

| Threat | Control | Tests in §4 |
|---|---|---|
| Another page or local process submits requests | V4 Host/Origin/fetch/media guards and caps. Local software can forge headers; proof and runner-side recheck protect the effect. Runner state, owner UID, installed binary and key enrollment remain trusted as in V4. | O02–O05 |
| Replay or confused deputy across kinds, files, service or store | Distinct prefix/challenge and proof types, raw digest, destination and operation binding, expiry, single-use CAS, effect receipts. | O03–O05, O08 |
| Path traversal, symlink steering, destination race or file swap | Pinned root FD, no-follow traversal, actual spelling/identity, component comparison, immutable staged bytes, atomic no-replace publication. | O01, O06–O08 |
| Hostile repo markers, tooling, commands or review content | Static detection with bounded reads, checked toolchain facts, fixed templates, escaped rendering. Repo code can run later inside granted broker confinement only. Exact JSON signs the policy and template, while Git commits for future execution are separately pinned by start. | O01, O02, O11, O13 |
| Runner accepts bytes that the daemon excludes or restart disagrees | Runner status is delivery evidence. Daemon probe and digest checks authorize workspace exec, including after a later restart. | O09–O11 |
| Restart races another job or kills a live child | Store-scoped fence covers admission, activity and process lifetime. Unproven quiescence and foreign owner refuse. Crash reconciliation is observational. | O05, O08–O10 |

Put `goPreviewRefusal`, `onboardingActionRefusal`, `onboardingPathRefusal`,
`onboardingTransitionAllowed`, `onboardingInstallRefusal`, `onboardingRestartRefusal`,
`onboardingBootOutcome` and `onboardingPresetRefusal` in
`design_docs/sketches/onboarding.ail` as pure functions over decoded facts. Use `requires` for
well-formed decoded facts and `ensures` for each success implication and stable refusal precedence
(shape, proof, policy/identity, conflict, then outcome). Model every meaningful refusal as a case
within the contract's input domain. Prove the named contracts with pinned Z3 and use named inline
tests for canonical review text if the verifier cannot encode rendering. Parse actual sketch rows for the mirrors
using the `TestOperatorDerivationLaws` pattern (W14). Exhaustively compare allowed transitions
with SQL constraints and CAS sites. S6's agent eligibility changes the existing
`startReviewFound` law and its drift rows. Require a named pass for each obligation and test.
Missing proof/test output or positive controls fail their gates.

The Go host owns parsing/byte codecs and crypto, HTTP and WebAuthn transport, SQLite CAS, secure
FD operations, process supervision, service identity, and daemon probe observation. Those effects
depend on OS and credential authority and cannot be delegated to a registry package. The sketch
specifies the host boundary; no kernel addition or grant widening is needed. New domain policies
beyond this host admission belong in versioned packages, consistent with DESIGN §1 and §14.

## 4. Acceptance gates and mutation plan

All named tests in this section are deliverables. Tests use isolated temp directories and stores,
an injected clock, a virtual enrolled UV passkey, and a typed fake service supervisor. Restart
tests run the real profile-loading/admission path with a fake probe client and a fresh daemon
instance; health is read from that instance. At least one probe fixture excludes the new profile
while loading another. The browser fixture runs the real Repos scripts at phone width, uses
the real HTTP routes, and uses a confined fake agent. Assert effect counts and file contents
through the public entry points. Run each mutant independently against a green positive control.

| Row and named test | Baseline assertion | Mutations that must turn it red |
|---|---|---|
| O01 `TestProfilePreview` | `profile preview` emits one parseable document, exactly the matching terminal Go builder bytes, including LF. Across success and refusal, profile/preset dirs, repo and tool fixtures have unchanged inventories. A fake tool invocation counter remains zero. Refuse missing/invalid arguments, unpinned or changed toolchain, missing/oversize/nonregular or linked marker, and an unrepresentable result. | Move the writer or detector subprocess onto preview path; accept each missing/invalid input independently; follow the marker link; remove the read/output cap or parse guard; trim LF; switch detected command shape. |
| O02 `TestOnboardingRequest` | Valid draft writes one inert row; normal Repos and Read verbs still work. GET, wrong method, bad Host/Origin/site/media/size and strict JSON failure leave no row. Refuse wrong kind, option, type, unknown/duplicate key, suffix JSON, NUL, invalid UTF-8 and HTTP dispatch of terminal lifecycle entry. Oversize file and outcome caps refuse. Render path, bytes and reason as escaped text. | Admit each invalid header/method/decoder case separately; route GET to insert; allow arbitrary command/options; remove each cap; set innerHTML from the review or reason. |
| O03 `TestOnboardingProof` | Three valid UV proofs bind their own exact intent. Missing, forged, revoked, cross-schema, expired or changed inputs refuse before any effect. Counter replay fails; a duplicate confirmation returns the existing result. | Bypass each UV/RP/origin/enrollment/revocation/counter/expiry check independently; change strict expiry equality; accept SSH or a V4 mint/start/finish proof; omit each signed field independently (including file SHA/LF, service restart summary and target, challenge, kind, id, store, policy and expiry); skip worker rejudgement. |
| O04 `TestOnboardingClaim` | Paused, stale, absent, skewed or incompatible runner refuses; target contention/cap and changed bytes on repeated id conflict. Double taps and lost POST/confirm replies yield one claim, one effect and one passkey usage. Cancel or expiry before claim prevents an effect. | Relax each readiness check, queue cap, cancellation/expiry CAS or target index; bypass per-op digest check; repeat claim or counter on reconnect; split proof and counter transaction. |
| O05 `TestOnboardingRecovery` | Fault injection across claim, reserve, install, dispatch and receipt boundaries. An unowned, expired or uncertain reservation cannot dispatch; exact installed inode/bytes can reconcile and a verified delivered effect is recorded once. A crash or uncertain reply after restart reservation issues zero additional kickstarts. | Remove current-owner CAS, reserve-after-effect, retry on timeout, adopt hash without inode provenance, infer failure from missing receipt, or permit dispatch after expiry, revocation or service-identity change. |
| O06 `TestOnboardingPaths` | Configured path resolves under roots; reject absent/invalid/unsafe config, prefix sibling, dirty/relative path, case alias, external or internal link, linked checkout, unsafe dest or changed root/repo/destination inode. Canonical display matches the FD walk. | Accept an empty allowlist, allow browser edit, use string-prefix containment, clean away a prohibited component, case-fold spelling, follow each source/dest/marker link, ignore changed inode or writable parent, or skip linked-worktree refusal. |
| O07 `TestOnboardingProposal` | Before confirmation, no output file exists. Valid proof installs exactly the reviewed LF-terminated bytes, mode 0600. A mismatched artifact, changed marker choice, wrong project, existing proposal or active name (including symlink or case alias), stage/publish/sync failure cannot be reported as a successful write. | Move each filesystem mutation before proof; re-render from repo after review; skip byte/project/toolchain checks, active/proposed existence guard, atomic no-replace, fsync or mode; treat an I/O failure as success. |
| O08 `TestOnboardingRestartFence` | Service/target exclusion and durable fence deny racing admissions. Refuse live/uncertain process, unexpired credential, active short request, long run or old-generation retry, busy lifecycle lock, unprovable service or drain timeout. Busy cases install nothing and call no restart. Retry after a safe drain requires fresh review. Exercise old/new request admission during service and runner crashes. | Release each lifetime early; skip each activity source or paired lock; race new mint/admission before fence; permit overlapping attended same-target publish; use recent health alone; permit an unknown/old process or clear the fence without its CAS. |
| O09 `TestOnboardingActivation` | Fresh proposal receipt + second proof creates one exact active file and one restart for the installed serving label. The old daemon does not observe new bytes; startup orders the existing files and new file through one daemon-owned prober. Current matching boot/digest admits workspace exec and an unrelated explicit old binding still works. | Accept raw terminal proposal, wrong source/project/inode/SHA, existing or flagged target, write by daemon, invoke before active-file receipt, bypass boot/service/owner validation, alter target label or substitute a runner probe. |
| O10 `TestOnboardingBootOutcomes` | Old, unavailable, foreign or mismatched generation never reports loaded. Observe installed/excluded, timeout-pending then retry verdict, digest changed and uncertain outcomes. Later restart can exclude the earlier success; old bound sessions do not switch digest, and the card reports loss of the legacy implicit-sole selection when applicable. | Trust runner/disk alone; omit generation/file/digest/exclusion checks; treat pending as loaded or permanent failure; clear unknown fence early; retain stale loaded status after later exclusion; rebind an old session or silently hide fallback change. |
| O11 `TestOnboardingPreset` | Valid template round-trips and file matches review exactly after its own passkey. Refuse bad name/agent/model/mode/grants, symlinked/linked checkout or unsafe Git layout, bad/missing/moved base or remote, wrong repo/profile, stale or excluded probe, existing name, and newly unsupported V4 launch. Preset without profile has no Workspace.Exec. | Remove each guard individually (including remote URL SHA and profile boot match), grant Workspace.Exec without profile, insert an extra grant, allow arbitrary overrides, overwrite a file, run a child during draft, or equate save with launch permission. |
| O12 `TestOnboardingDerivationLaws` and `TestProfilePreviewLaws` | Drift driver reads named rows from the actual sketch, runs implementation mirrors and exercises each planned refusal. Required identities fail if missing. | Delete each required law/check/test identity, change a refusal or transition only in Go/SQL, or replace a meaningful proof predicate with true. |
| O13 `TestOnboardingReposWalkthroughInChrome` and `TestOnboardingAgyWalkthroughInChrome` | Each executes steps 1–8 below, using Codex and agy respectively. Observe three exact-file confirmations and the separate start proof, then one confined start and a real fixture `workspace-exec` result. Page source and browser events provide no terminal command path in the happy case. | Auto-confirm on page load, skip any card, start on preset publish, fail to reconnect, launch through the other agent/fallback, or suppress the broker result assertion. |
| O14 `TestOnboardingStaticDetectors` | Go, Python, Node and AILANG static fixtures each produce the intended parsed command set and bounded read roots, with zero tool invocations. Mixed markers follow one reviewed root. | Execute from a marker/manifest, interpolate a repo-supplied command, follow a marker or toolchain link, mix roots, accept missing pinned facts, or truncate one command family. |

**Browser walkthrough** (O13 runs the same sequence in a real browser against fixtures):

1. Open Repos on the configured service; choose **New exec profile**.
2. Enter the fixture's allowlisted checkout path and unused project name; request a draft.
3. Compare the rendered JSON and SHA to the fixture; approve **Save proposal** with the passkey.
   Verify the proposed row appears and workspace exec still refuses the new project.
4. Choose **Activate** on that row; inspect the same bytes and restart target; approve with the passkey.
5. Refresh or reconnect to that card. Observe one new serving boot and a loaded badge for the exact
   digest. On the success arm, a second reload leaves the restart count at one.
6. Choose **New preset**; enter the fixture's main checkout, base, remote, agent and headless mode,
   select its active profile and se-tools; compare exact JSON and approve with the passkey.
7. From the saved preset, choose **Start episode**; enter the fixture episode ID and inline task;
   confirm the V4 start card with the passkey. Assert one session, one worktree and one launch.
8. Read the resulting report/fixture broker receipt on the surface. Assert the bound project and
   digest, selected agent family and the successful workspace-exec result. Check the browser trace
   shows exactly these four confirmed gestures with no terminal, pane or shell handoff.

**Exact gate commands.** Run each explicitly named Go test through the following (documented
shell function, no new script needed). The package/result assertion prevents a skipped or absent
test from passing. Set the normal temp state/cache isolation before whole-repo runs per CLAUDE.md
and the mission charter. The table gives staged selectors; run their touched test families as well.

```sh
onboarding_gate() {
  test_name="$1"
  test_pkg="$2"
  result="$(go test -count=1 -json -run "^${test_name}$" "$test_pkg")" || {
    printf '%s\n' "$result" >&2
    return 1
  }
  printf '%s\n' "$result" | jq -se --arg name "$test_name" \
    'any(.[]; .Action == "pass" and .Test == $name)'
}
```

| Row | Command(s) |
|---|---|
| O01, O12 in S1 | `onboarding_gate TestProfilePreview ./cmd/ailang-worldd` and `onboarding_gate TestProfilePreviewLaws ./cmd/ailang-worldd` |
| O02–O04, O12 in S2 and onward | `onboarding_gate TestOnboardingRequest ./host/daemon`, `onboarding_gate TestOnboardingProof ./host/approval`, `onboarding_gate TestOnboardingClaim ./host/store`, `onboarding_gate TestOnboardingDerivationLaws ./host/store` |
| O05–O11 | `onboarding_gate TestOnboardingRecovery ./cmd/ailang-worldd`, `onboarding_gate TestOnboardingPaths ./cmd/ailang-worldd`, `onboarding_gate TestOnboardingProposal ./cmd/ailang-worldd`, `onboarding_gate TestOnboardingRestartFence ./cmd/ailang-worldd`, `onboarding_gate TestOnboardingActivation ./cmd/ailang-worldd`, `onboarding_gate TestOnboardingBootOutcomes ./cmd/ailang-worldd`, `onboarding_gate TestOnboardingPreset ./cmd/ailang-worldd` |
| O13–O14 | `onboarding_gate TestOnboardingReposWalkthroughInChrome ./cmd/ailang-worldd`, `onboarding_gate TestOnboardingAgyWalkthroughInChrome ./cmd/ailang-worldd`, `onboarding_gate TestOnboardingStaticDetectors ./cmd/ailang-worldd` |
| All sprints | `AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" ./scripts/verify_ail.sh`, `go build ./...`, `go test ./...`, `go test -count=1 ./host/verifygate`, `go test -count=1 -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker`. |

For O12, the named AILANG identities are the functions in §3 as each lands. Require the exact
named inline-test identities as well. A sentinel mutation removes a required proof or named test
from the actual sweep input and must fail its manifest assertion. S4 repeats the concurrency
rows with `go test -race -count=10 -run '^TestOnboarding(RestartFence|Activation|BootOutcomes)$' ./cmd/ailang-worldd`
in addition to the nonempty PASS checks. All sprints shipping a user entry point also execute
their new quickstart commands verbatim against disposable fixtures.

## 5. Sprint split

| Sprint | Independently landable milestone(s) and scope | Gate |
|---|---|---|
| S1 — exact-byte Go preview | **M1** Add `profile preview --repo <abs> --project <name> --go-root <abs> --go-mod-cache <abs> --go-version <literal>` for a terminal operator. Use fixed, already installed Go toolchain facts; share the Go command shape and parse/serialize path with init. Output JSON only on stdout, diagnostics on stderr. No child execution and no profile directory argument or file output. **M2** Contract, drift test and runnable quickstart using fixture inputs. Target 350–500 changed lines, production plus tests and docs. Gives operators a safe inspect/diff workflow now and gives S3 the same generator. | O01, O12 (S1), full `go test -count=1 -run '^TestProfileInit' ./cmd/ailang-worldd` family and common gates. Temp repo, fake executable files and synthetic facts. No attended run, real passkey, daemon or service needed. |
| S2 — V4 sibling proof and queue | Migration/rollback compatibility, strict signed sibling envelope, passkey proof/claim/cap, inert fixtures over guarded routes. Keep new kinds disabled in production until their handlers are wired. If the migration and guarded fixtures exceed one V4 sprint budget, cut after codec/proof as a landable fixture milestone. | O02–O04, O12; upgraded V4 start/finish proof, replay and schema parity. |
| S3 — browser profile proposals | Attended runner configuration with fixture installer, safe draft and exclusive proposal publisher. Wire Repos to the signed propose card and saved proposal receipt. | O02–O07, O12; Repos proposal happy path and refused browser proof. |
| S4a — lifecycle fence | Implement maintenance fence and boot identity. Exercise admission/drain against daemon, runner and terminal shims without enabling activation. | O05, O08, O12; race checks and restart test harness with fake supervisor. |
| S4b — activation and outcome | Signed activation, atomic publish, one typed service restart, daemon probe observation and Repos reconnect. | O05, O07–O10, O12; repeat startup/retry/exclusion/digest fixture, boot identity and uncertain recovery. |
| S5 — preset and Codex start | Static main checkout validator, exact-byte preset writer, Repos workflow, Codex headless walkthrough and runbook. | O02–O06, O10–O13 (Codex). |
| S6 — agy exit | Extend V4 catalogue, signed launch input and confined launcher for the allowed headless agy preset, with an agy-specific executable/config/receipt and no fallback. Port the derived agent law and replay fixtures. | O12–O13 (agy); verify exactly one confined agy launch, fixed argv/environment and daemon-bound profile in the receipt. |
| S7 — other detectors | Add static Python, Node and AILANG detection from approved toolchain catalogue and a bounded root/one-child scan. Unsupported layouts surface an explicit refusal. | O01, O02, O06, O07, O12, O14. |

S2–S7 size estimates belong in the sprint plans. Use V4 §8's changed-line accounting and cut
between independently useful milestones. Keep recognition and credential guards with the first
release of each new effect. S6 extends the typed V4 launch lane, with the same per-start approval.
Interactive launch availability continues to follow V4 enrollment and confined handoff policy.

## 6. Files and collision surface

S1 touches the following complete set.

| File | Change |
|---|---|
| `cmd/ailang-worldd/profile_init.go` | Profile dispatch/help and shared Go shape/build/serialize seam. Keep terminal init behavior exercised by its existing tests. |
| `cmd/ailang-worldd/profile_preview.go` (new) | Read-only terminal adapter for explicit installed toolchain facts, bounded root marker and raw output. S3 reuses its generator with facts from the runner. |
| `cmd/ailang-worldd/profile_preview_test.go` (new) | Focused CLI, non-mutation, fixture quickstart and sketch-parsing drift tests. |
| `design_docs/sketches/onboarding.ail` (new) | S1 `goPreviewRefusal` and named cases. |
| `scripts/verify_ail.sh` | Add sketch module/proof and exact inline-test identities, outside the Tier-1 kernel floor. |
| `host/verifygate/module_manifest_gate_test.go` | Extend the manifest instrument for missing onboarding proof/test arms. |
| `docs/QUICKSTART.md` | Runnable terminal preview example with fake installed toolchain facts; future sprints add guarded browser and recovery instructions. |

Later collision points are the V4 action proof/store/migration, runner dispatch/config/service
helpers under `cmd/ailang-worldd`, handler registration and workspace activity under
`host/daemon`, startup and long-exec under `host/broker`, and the Repos/card assets under
`host/surfacepage`. Prefer standalone Repos and onboarding card assets over rewriting the shared
app shell. Nearby worktrees include iter477 row287 real-binary CI, V4 S9d/S10e and
`world/mobile-finish-card` (W15). The local comparison found no listed S1-file deltas in the
row287 and V4 S10e branch tips relative to their merge bases with HEAD (W16). Shared verifier,
quickstart, service and surface files remain collision candidates for current work. The
controller must check open PRs and active worktree **diffs** against the table before routing S1,
and repeat the check on the later file surfaces before each sprint. Local worktree names are not
evidence of current PR state.

## 7. Quorum r0 objections → r1 answers

The pick-time quorum on 2026-12-03 blocked r0 with three reviewer rejections and a controller rejection.

| Reviewer | r0 blocker | r1 answer and measurable pin |
|---|---|---|
| oc-glm-5-3 | No signal transport/failure semantics; split authority; daemon read-only conflict; startup/in-flight/restart conflicts. | §2.4 uses the typed serving-job lifecycle and a durable quiescence fence. The daemon owns probing and outcome. O08–O10 cover startup order, busy children, disconnect, excluded profile and changed future verdict. |
| oc-kimi-k3 | Unverified live registration, unspecified loader, signaller, bytes, re-probe and in-flight swap. | P1–P2 cite loader and bounded startup retry; §2.2/§2.4 bind raw bytes and one signed runner restart. There is no mid-run profile swap. O03, O08–O10 check exact binding and busy refusals. |
| codex:gpt-6.2-astra | Pre-key `profile init` writes `.proposed.json`. | §2.3 computes exact bytes in memory, then creates the proposal after its own key ceremony and recheck. O01, O03 and O07 assert the filesystem boundary and kill write-before-proof. |
| Controller | No action/confirmation kinds, root allowlist, acceptance, threats or mutations. | §2.1–§2.2 name all kinds and the attended root policy. §3–§5 give threat controls, named gates/mutants and the enumerated browser trace. |

## 8. Planner notes

- The controller should reconcile the charter queue's older live-probe wording (W01) with option
  (b) when this design is picked. The revised design chooses managed restart; the ledger still needs
  the attended scope/provenance record for enabling that path.
- Before routing S4, inventory every affected admission and process lifetime with the actual runner
  build. Measure fake-child quiescence, boot identity and time budget under macOS launchd before
  using any real installed job. Verify the paired service/runner credentials upgrade path.
- Pin S2–S7 dependency bases, current open-PR collisions, exact manifest identities/counts and the
  initial attended site-specific root/toolchain catalogue values. Supply temporary fixtures for all
  unattended tests. These are implementation inputs, not choices between designs.

## 9. Verification Log

Commands ran from the assigned worktree. Outputs are excerpts of observed results. Sprint gates
in §4 are future tests, separate from these source measurements.

### W01 — base and Phase 1 provenance

**Commands.** `git rev-parse --short HEAD`; `awk '/^269\./{print substr($0,1,index($0,"] w-ui")+1)}' design_docs/world-mission.md`; `git log --oneline -1 --grep='#664'`; `git log --oneline -1 --grep='#665'`

**Observed.** `90c7b40a`. Ledger line begins `269. **[PHASE 1 LANDED attended 2026-11-25` and names both PRs and Phase 2 dependency. `d6bc362f feat(surface): row 269 Phase 1 read-only /surface/profiles.json and /surface/presets.json (#664)`; `68c36735 feat(surface): row 269 Phase 1 /surface/repos UI page and profile/preset list read verbs (#665)`. Full ledger row read via `rg -n '^269\.' design_docs/world-mission.md`, line 6431 ends with "with live single-profile probe, no full daemon restart".

### W02 — landed routes and verbs

**Commands.** `rg -n 'profile.*list|preset.*list|"preset", "profile"' host/verbs/lookup.go`; `rg -n 'GET /surface/(profiles\.json|presets\.json|repos)' host/daemon/daemon.go`

**Observed.** `lookup.go:39` lists both root words under Other. Lines 102–106 return `Class: Read` for exactly the two list forms. `daemon.go:1192–1193,1195–1196` register the profile/preset GETs and Repos page/script.

### W03 — startup-only file loading and episode errors

**Commands.** `nl -ba cmd/ailang-worldd/episode.go | sed -n '516,557p'`; `rg -n 'func StartExec|loadExecProfilesDir|ProbeExecProfilesEach\(|ExecProposedSuffix' host/broker/exec_startup.go`; `rg -n 'func ProbeExecProfiles|MaxOutstanding/2|arm7-toolchain' host/broker/exec_probe.go`

**Observed.** Lines 538–540 check `p.Digest != r.prof.Digest` with "restart serve so it loads the bytes you are about to confirm"; 544–545 say "serve loads its --exec-profiles-dir at startup" and "put %s there and restart serve once". `exec_startup.go:131` is `StartExec`, 222 calls the directory loader, 263 probes the ordered slice, 334 defines the loader and 355 skips `ExecProposedSuffix`. `exec_probe.go:278,291` define `ProbeExecProfiles` and `ProbeExecProfilesEach`, 319 sets `max(1, procbound.MaxOutstanding/2)`, and 59 names `arm7-toolchain`.

### W04 — reload scan with positive control

**Command.** `grep -rn 'SIGHUP\|fsnotify\|Reload' --include='*.go' host/broker host/daemon cmd/ailang-worldd | grep -v _test; grep -c loadExecProfilesDir host/broker/exec_startup.go`

**Observed.** Reload search printed nothing, then the positive control printed `3`. This search checks named reload hooks. W03 and W05 inspected the loader and the separately named daemon retry.

### W05 — daemon retry uses boot snapshot

**Commands.** `nl -ba host/daemon/workspace.go | sed -n '180,385p'`; `rg -n 'startOutOfTimeReprobe\(|outOfTimeReprobeDelay|pending := append|3\*time.Minute|ProbeExecProfilesEach\(ctx, cfg, pending\)|RegisterProfile\(p\)|healthProfiles' host/daemon/{daemon,workspace}.go`

**Observed.** `workspace.go:265` calls `broker.StartExec`. Lines 269–272 copy its profiles and `st.OutOfTimeProfiles` into the workspace. `daemon.go:970` calls `startOutOfTimeReprobe`; `workspace.go:284–302` schedules a one-shot 3 s delay. Line 308 copies the in-memory timeout list, 322–323 cap budget at 3 min, 334 probes `pending`, 347 registers a passing profile and 357–360 publish it to the project map. `daemon.go:1236` attaches `healthProfiles()` to health output.

### W06 — terminal profile creation, detection and activation

**Commands.** `rg -n 'func runProfileInit|proposed\.json|func marshalProposal|os.OpenFile\(path|func runProfileActivate|ParseExecProfile\(raw\)|os.Rename\(proposed|toolprobe.Output\(' cmd/ailang-worldd/profile_init.go | head -23`; `sed -n '903,929p' cmd/ailang-worldd/profile_init.go`

**Observed.** 55–56 describe writing `<profiles-dir>/<project>.proposed.json`; 82 and 244 define `--out`; 345 is `marshalProposal`, 363 uses `O_WRONLY|O_CREATE|O_EXCL`. Lines 587 and 621 call `toolprobe.Output` in `rootAbs` for Go and uv respectively. From `runProfileActivate` at 848, 905 reads the proposal, 909 parses, 913 checks `parsed.Project != project`, and 926 calls `os.Rename(proposed, active)`. The displayed dry-run/rename path computes and displays `parsed.Digest` without comparing a separately supplied expected hash.

### W07 — raw digest and fallback

**Commands.** `rg -n 'p.Digest != b.Digest|excludedWhy\[project\]|HealthExecProfile\{Project' host/daemon/workspace.go`; `rg -n 'len\(st.Profiles\) == 1|range cfg.ProfileFiles|for _, e := range ents' host/broker/exec_startup.go`; `rg -n 'sha256.Sum256\(data\)|Digest.*exact bytes' host/broker/exec_profile.go`; `nl -ba host/broker/exec_startup.go | sed -n '204,314p;334,399p'`

**Observed.** Workspace lines 201, 208 and 225 refuse exclusion/digest mismatch and expose project, digest and source. Startup lines 206 and 353 loop explicit flags then directory entries; 306 sets `Only` when `len(st.Profiles) == 1 && len(st.Excluded) == 0`. The loader appends left-out directory entries at 363–373, appends loaded candidates at 374–377 and uses per-profile failure at 286–305. `exec_profile.go:84,196` document and compute SHA-256 from the exact read `data`.

### W08 — preset creation

**Commands.** `sed -n '525,615p' cmd/ailang-worldd/preset.go`; `nl -ba cmd/ailang-worldd/preset.go | sed -n '838,935p;616,652p'`

**Observed.** `preset init` parses repo, base, remote (default origin), agent, model, profile, se-tools and launch mode, derives fixed grants (Workspace.Exec only inside se-tools with a profile), then runs Git metadata checks and `loadMintProfile`. Lines 631–643 marshal indented JSON, open with `os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600` at 639, and append LF at 643.

### W09 — V4 action kind, bytes and confirmation

**Commands.** `nl -ba host/approval/operator_action.go | sed -n '1,205p'`; `rg -n 'func (ConfirmOperatorAction|CheckOperatorAction)|OperatorActionNamespace' host/approval/operator_signed.go`; `rg -n 'func .*handleOperator(Confirm|Request)|func .*readOperatorPOST' host/daemon/surface_operator{,_confirm}.go`

**Observed.** `OperatorActionSchema` at 28 is `world/operator-action/v1`. Lines 69–79 give canonical action fields, 72 restricts kind, 94–110 derive episode argv for start/finish, 136–140 validate kind and episode. `operator_signed.go:62,83` expose separate confirm and check; 115 verifies `OperatorActionNamespace`. Daemon `surface_operator.go:187,220` supply the POST guard/request handler and `surface_operator_confirm.go:50` handles confirmation.

### W10 — V4 store, grammar and runner locations

**Commands.** `rg -n '^func |case ' host/verbs/operator.go`; `rg --files host/store host/daemon design_docs/sketches | rg 'operator_(runner|launch|finish|action)|surface_operator|operatoraction'`; `rg -n 'Here|kind.*CHECK|episode_id|CREATE TABLE operator_' host/store/operator_schema.sql | head -12`; `rg -n 'func .*Worker|func .*Reconcile|func .*Runner|operatorSchemaVersion' host/store/operator_runner.go | head -8`

**Observed.** `host/verbs/operator.go:130,138,140` show `AdmitOperator` and the two episode cases. Files include `host/store/operator_runner.go`, `operator_launch.go`, `operator_finish.go` and its siblings, plus `host/daemon/surface_operator*.go`. SQL lines 4–5 require `episode_id` and kind `IN ('start', 'finish')`; 30 keys the active index by episode, 34/48 define runner state/action steps. `operator_runner.go:12` names schema version 10.

### W11 — existing typed service lifecycle

**Commands.** `rg -n 'usage: ailang-worldd service|"start"|"stop"|"upgrade"|live.health.Active.InFlight|func serviceLockFree' cmd/ailang-worldd/service.go | head -15`; `rg -n 'controller.Kickstart|Active.InFlight' cmd/ailang-worldd/service_upgrade.go`; `rg -n 'command\("kickstart"' cmd/ailang-worldd/service_launchctl.go`; `rg -n 'last >= now-300|InFlight: a.inFlight' host/daemon/activity.go`; `rg -n 'func .*ActiveCount' host/broker/exec_long.go`

**Observed.** Positive public-verb control `service.go:383` enumerates six verbs (start/stop present, restart absent); help agrees at 40. 500 checks active health and 763 is `serviceLockFree`. `service_upgrade.go:176` checks active health and 278/338 invoke typed `Kickstart`. `service_launchctl.go:68` calls `c.command("kickstart", "-k", domain+"/"+label)`. Activity snapshot counts in-flight at 142 and uses a 300 s recency cut at 145. `exec_long.go:258` supplies `ActiveCount`.

### W12 — admission and probe details

**Commands.** `nl -ba host/daemon/workspace.go | sed -n '180,385p'`; `sed -n '249,260p' cmd/ailang-worldd/main.go`; `rg -n 'func .*StartExec|profileProbe|Probe.*(seven|7)|MaxOutstanding' host/broker/exec_{startup,probe}.go | head -20`

**Observed.** `profileFor` at 184–211 selects bound, mapped or sole profile, refuses a left-out project, and refuses a mismatched pinned digest. `healthProfiles` at 217–230 publishes loaded project/file/digest and exclusion reason with `OutOfTime`. Help says "seven arms" from arm1 to arm7, files read at startup and left out on failed directory load/probe. Broker line 319 caps concurrency at half the process bound and line 999 notes the legacy seven arms without protection.

### W13 — V4 launch family and existing browser fixture

**Commands.** `rg -n 'p.Preset.Agent != "codex"|start.Agent != "codex"|filepath.Base\(in.binary\) != "codex"' cmd/ailang-worldd/operator_{catalogue,launch}.go`; `rg -n 'func TestOperatorStartWalkthroughInChrome|virtualPasskey\(t' cmd/ailang-worldd/operator_browser_chrome_test.go`

**Observed.** `operator_catalogue.go:64` tests `p.Preset.Agent != "codex"`; `operator_launch.go:57,88` pin Codex executable and agent. Chrome test at 143 creates a virtual passkey at 167.

### W14 — existing law and drift precedent

**Commands.** `sed -n '1,55p' host/store/operatorderive_drift_test.go`; `rg -n 'export func (runnerAvailable|startReviewFound|allowed)' design_docs/sketches/operatoraction.ail`; `sed -n '153,195p;362,389p;604,642p' scripts/verify_ail.sh`

**Observed.** `TestOperatorDerivationLaws:43–44` uses `sketchtest.Load` on `operatoraction.ail`, picks named laws and replays the sketch rows against Go at 45–55. Sketch exports include `allowed` at 157, `runnerAvailable` at 267 and `startReviewFound` at 315. Verifier lists the sketch in the Leg 1 manifest, lists contracts by function name and derives exact named-test identities in Leg 2f.

### W15 — nearby worktree tips

**Command.** `git worktree list | rg 'plan-1|exec-1|mobile-finish-card|row243-v4s10e |row243-v4s9d '`

**Observed.** `plan-1` `90c7b40a`; `exec-1` `f885e56e [sprint/world-iter477-row287-real-binary-ci]`; mobile-finish-card `41331b4d`; V4 S9d `688c11e5`; V4 S10e `91cae9fa`.

### W16 — local S1 overlap scan with positive controls

**Command.** `git diff --name-only 90c7b40a...f885e56e -- cmd/ailang-worldd/profile_init.go cmd/ailang-worldd/profile_preview.go cmd/ailang-worldd/profile_preview_test.go design_docs/sketches/onboarding.ail scripts/verify_ail.sh host/verifygate/module_manifest_gate_test.go docs/QUICKSTART.md; git log -1 --oneline f885e56e; git diff --name-only 90c7b40a...91cae9fa -- cmd/ailang-worldd/profile_init.go cmd/ailang-worldd/profile_preview.go cmd/ailang-worldd/profile_preview_test.go design_docs/sketches/onboarding.ail scripts/verify_ail.sh host/verifygate/module_manifest_gate_test.go docs/QUICKSTART.md; git log -1 --oneline 91cae9fa`

**Observed.** Both diff queries were empty. Each corresponding positive control returned a commit: `f885e56e test(broker): M3b — the V58 hyphen-path arm expects the binary's temp-path rule on Linux`; `91cae9fa test(operator): row 243 V4 S10e M2 — judge-447 C-01 finish-panel form killed in Chrome` (subject excerpt). This is a local committed-branch comparison only.

### W17 — design and verification standards

**Commands.** `cat CLAUDE.md design_docs/coding-standards.md`; `sed -n '27,48p;610,641p' design_docs/DESIGN.md`; `sed -n '1,118p;165,222p;325,399p;607,646p' design_docs/planned/w-world-address-bar-verbs-v4.md`

**Observed.** CLAUDE pins v0.64.1 and calls for `verify_ail.sh` plus Go build/test. Standards §§S1–S3 require contracts, host effects, package-first and parsed law drift; S6 requires a killed mutant; S7 requires runnable usage. DESIGN §1 describes the immutable graph and effects boundary, §14 the package lane and attended live binary replacement. V4 §2 uses a separate user LaunchAgent, §3 uses signed scoped actions and durable CAS/reconciliation, §§5.1–5.2 identify refusal branches, §6 records threats, §8 splits at landable boundaries and §12 records commands with observed excerpts. The charter's sweep instructions were read via `cat design_docs/world-mission.md` (output excerpt includes the whole `host/verifygate` and subprocess sentinel requirements and isolated state/cache).

## 10. Quorum log

| Round | Doc | Author passed | Seats | Verdicts | Where the objections landed |
|---|---|---|---|---|---|
| r0 pick-time (2026-12-03T09:10:35Z) | r0, 50 lines | `claude:claude-opus-5-5` | oc-glm-5-3, oc-kimi-k3, codex:gpt-6.2-astra | reject ×3, controller reject; $0.059; absent none | Phase 2 everywhere: no live-registration transport, `profile init` writes before the passkey, no action kinds, allowlist, tests or threats |
| r1 re-quorum (2026-12-03T09:28:09Z) | r1, 515 lines (designer `codex:gpt-6.2-sol`) | `codex:gpt-6.2-sol` | claude-fable-5-2@claude-p, gemini-4-carbon, oc-glm-5-3 (astra benched as the author's vendor) | reject ×3, controller pass; $0.146; absent none | **§2.4 activation only**: option (b) contradicts the row's attended "no full daemon restart"; option (a) rejected without measurement although the daemon already promotes profiles live after boot; the maintenance fence rests on an un-inventoried set of admission and process-lifetime sites |

No reviewer objected to §2.1–§2.3 (paths, the signed sibling action, the proposal) or §2.5 (presets).
The protocol allows one revision and one re-quorum, so the doc parks. Controller measurement of the
round-2 claim (rule 3f): `host/daemon/workspace.go:286-365` (`startOutOfTimeReprobe` →
`reprobeOutOfTimeProfiles`) re-probes boot-snapshot profiles 3 s after startup and, under `e.mu.Lock`,
calls `e.toolState.RegisterProfile(p)` and publishes the profile to `byProject`/`sources`; its doc
comment says "Profiles that pass all probe arms are promoted live without a restart". So a live
promotion path exists for profiles the daemon read at boot. It has no entry for a file placed later.

**Next step (D-WORLD-141).** A: activation by live single-profile load in the daemon, extending that
path. B: r1's restart under a fence. C: split the doc: §2.1–§2.3 and §2.5 (S1–S3, S5 without
activation) re-quorum alone; activation gets its own design that measures A before B.

