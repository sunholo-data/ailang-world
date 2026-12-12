# Row 269 Phase 2a — UI Profile Proposal & Presets

- **Status** r2 (iteration 521). r1 answered the r0 pick-time block (§2.2 precedent analysis, credentials
  schema version). The r1 re-quorum blocked on the Repos→V4 start handoff and the proposal-row data
  source; r2 applies that reviewer's `proposed_fix` verbatim under the narrow-refinement carve-out (§10).
  Split from the parent under D-WORLD-141 = C; it carries only the sections no reviewer objected to.
  Activation is out of scope (§3).
- **Provenance** Charter row 269, filed attended 2026-11-25. Parent:
  [`w-ui-profile-preset-onboarding.md`](w-ui-profile-preset-onboarding.md) r1. Measured at `fb4d1fde` (V01).
- **Dependency** [Row 243 V4](w-world-address-bar-verbs-v4.md) §2–§3 and §5.1–§5.2 (operator
  runner, signed actions, start card). Phase 1 (PRs #664, #665) is landed (V01–V02).

## 0. Scope

An operator on the installed World service uses the Repos page to do three things. First, generate,
review and save an exec **profile proposal** for an allowlisted checkout. Second, create a launch
**preset** that may name a profile the daemon has already loaded. Third, open the existing V4
episode start review for that preset. The two configuration actions each need their own passkey
confirmation. Starting the episode needs a third passkey confirmation, under V4. The attended
service and key setup happens once, before any of this.

Not in this doc: making a proposal active, any daemon restart or reload, replacing or deleting
profiles and presets (these stay attended terminal work), and standing allowances (#854, unchanged).

## 1. Measurements and premises (re-measured at `fb4d1fde`)

| ID | Measured now | Consequence |
|---|---|---|
| P1 | `profile init` writes `<project>.proposed.json` with `O_EXCL`, mode 0644. Serve's directory loader skips `*.proposed.json` (V03, V04). | A proposal is inert for execution by construction. This doc writes only that name. |
| P2 | The detector runs `go env` and `uv python find` in the input repo (V03). | The browser preview uses static reads and operator-pinned toolchain facts. It runs no child process. |
| P3 | `profile activate` reads the proposal, parses it, checks the project, then renames it. It compares no separately supplied digest. Its success line gives no restart instruction (V05). | The terminal path still works, so it is how a browser proposal becomes active until Phase 2b (§3.2). |
| P4 | Serve loads the profiles directory only at startup. Episode start/mint refuses an unloaded or changed profile and says to restart serve (V06, V07). The daemon re-probes only boot-snapshot out-of-time profiles (V08). | A preset may name a profile only when health reports that profile loaded (§2.4). |
| P5 | `preset init` derives fixed grants. It runs Git child processes and `loadMintProfile`, then writes indented JSON plus LF with `O_EXCL`, mode 0600. The schema gained an optional `launch.protocol` (#951), but init has no flag for it (V09, V10). | Reuse the schema and grant derivation. Replace the Git children with static reads. Leave `protocol` absent. |
| P6 | V4 SQL restricts `operator_actions.kind` to `start`/`finish`, keyed by episode. Version 10 is when the operator tables arrived; the credentials store is now at **13** (11 allowances, 12 package reservations, 13 narrow_children), upgraded by an ordered `if version < N` chain, and a binary refuses a newer `user_version` (V11, V25). | Onboarding gets its own sibling table, envelope and proof on the same runner, in a **new** credentials migration (§2.2.2). |
| P7 | The V4 catalogue and launcher accept Codex only (V12). | The walkthrough uses Codex. agy stays deferred (§6). |
| P8 | #877 added `POST /surface/episode-launch`, which the #862 composer's Launch button calls. It is gated by a **standing allowance** bound to the preset's SHA-256, and it spawns `ailang-worldd run <preset> --headless` (V13, V14). | This is a second start path. Preset creation never creates an allowance, and "Start episode" uses V4 (§2.5). |
| P9 | #868 added a System & Storage section to Repos. #854 added allowance grant/revoke, and #870 made Repos fetches `credentials: 'omit'`. Repos still shows a copyable terminal `episode start` command for each preset (V15). | New Repos sections follow the `omit` convention and leave the allowance and storage sections alone. S5 adds the V4 "Start episode" entry next to the copy box. |
| P10 | #897 added an optional `deny_read` field to the exec profile schema. `profile init` does not emit it (V16). | The proposal generator's output is unchanged. Review rendering shows `deny_read`/`protected` if a later generator emits them. |
| P12 | #854 already ships a passkey-confirmed, non-episode configuration write on Repos: `POST /surface/allowances` (`prepare`/`grant`/`revoke`). Its pending challenge lives in an in-memory map. `grant` judges the assertion with the **mint** judge under a synthetic `MintRequestRow`, so the browser signs the 90-byte `world-approval/v1` mint message. It advances no passkey counter, and the daemon itself inserts the row. It writes no files (V26–V31). | This is the nearest precedent. §2.2.1 explains why onboarding does not reuse or extend it. |
| P11 | `/surface/profiles.json` labels an active file `loaded` when health has the same **project**. It does not compare the on-disk digest with the loaded digest (V17). | A preset's profile check compares the health digest with the raw file SHA. The badge alone is not enough. |

## 2. Mechanism

### 2.1 Paths and toolchain facts

- The opt-in runner's attended install/replace flow writes `<runner-state-dir>/onboarding.json`
  (0600, in an operator-owned 0700 directory). It holds a version, named canonical allowed checkout
  roots with filesystem identities, a toolchain catalogue, and the canonical identities of the
  profile and preset directories, taken from installed service configuration. A missing, empty or
  invalid file disables onboarding. The browser has no endpoint that edits it. Every action pins its
  raw digest and the installed service identity. Both directories must already exist, be
  operator-owned, and lie outside checkout roots, state-backed worktrees and every other
  agent-writable location. Each parent path component must be trusted.
- Paths are absolute rig paths only. The root spelling is resolved and recorded at the attended
  install. Reject NUL, the empty path, relative input, `.` and `..` components, and non-canonical
  separators. Compare root components exactly, then walk below the pinned root FD with no-follow
  opens. Require the stored case spelling at every step, read from directory entries, even on a
  case-insensitive volume. Refuse a sibling that shares a prefix, a case alias, any symlink (even one
  pointing inward), a non-directory checkout and a linked worktree. Re-open by the same procedure
  after approval. Before every new effect, compare the root and repo device/inode and the effective
  relative profile root.
- Markers are bounded reads of regular, non-symlink files opened beneath the checkout FD. S1–S3
  support only the root `go.mod` and the fixed Go command shapes. Toolchain directories and binaries
  are absolute and operator-approved, with checked identities and digests. Read roots are approved,
  and the cache, argv, env, PATH and probe shapes are fixed. Browser input supplies no binary, shell
  text, flags, cache seed, environment or output directory. A missing marker, an unsupported toolchain
  or a file above the read cap refuses the draft. The preview runs no child process and never
  evaluates repo configuration.

### 2.2 V4 sibling confirmation and runner claim

Use a **sibling** `OnboardingAction` with confirmation kind `onboarding-action` and a closed set of
action kinds: `profile-propose` and `preset-create`. The parent's `profile-activate` kind is
removed. A future kind belongs to the Phase 2b design, which must ship it as a versioned schema
extension. V4 actions are episode-scoped, use canonical episode argv and take an episode lock (P6).
A configuration target has neither episode authority nor an episode lock key. A sibling therefore
keeps the V4 byte contract unchanged and lets the start/finish proof types reject onboarding
assertions. It shares V4's companion LaunchAgent, runner ownership and heartbeat, credentials DB,
key enrollment, HTTP guards and card ceremony. A new credentials migration (§2.2.2) adds a versioned
sibling table for drafts, actions and effect receipts. There is no second runner and no
browser-to-runner listener.

- Repos exposes two typed forms. GET requests and address-bar classification stay read-only. Add
  guarded V4-style POSTs for draft and confirmation, and GETs by opaque action ID for card and status,
  under a new route family `/surface/onboarding-actions`. It is not nested under V4's
  `/surface/operator-actions/`: that family matches every sub-path and parses the first segment as
  an action ID (V18). There is no new bar grammar and no CLI passthrough.
  Bodies are strict JSON with V4's size, duplicate-key and type guards and closed inputs per kind.
  The runner takes bounded draft work from the private queue and returns a frozen review. Drafts
  count against the shared V4 pending budget of 16 (V32). A repeated operation id with the same input links
  to the original action. A repeated id with changed input is a conflict. A target, keyed by store,
  destination-directory identity and filename, has at most one active action. Inert drafts expire
  ten minutes after insertion whatever the runner has done. Browser polling and reloads are reads.
- The canonical schema is `world/onboarding-action/v1`: compact JSON in declared field order, with
  no trailing LF and no HTML substitutions. The common fields, in order, are: schema; id (random
  `oa-` + 32 lowercase hex); kind; V4 served store identity; installed service identity (fixed
  launchd domain/label, record/plist/build hashes, configured loopback address); policy SHA; checkout
  path and device/inode chain; destination directory path and device/inode; target basename;
  artifact SHA-256; kind-specific intent; and the exact rendered review text. Digests are lowercase
  hex SHA-256 tagged `sha256:`. The reviewed artifact is stored separately as immutable bytes, capped
  at 64 KiB, and rendered verbatim as escaped text including the final LF. The envelope signs its raw
  hash plus the review and change summary, with a 128 KiB cap on the canonical envelope. A submitted
  path string or a reserialized document is never proof.
- The proof message is the raw byte string
  `ASCII("world-onboarding-action/v1") || NUL || digest[32] || challenge[32] || expiryBE[8]`, where
  `digest` is the SHA-256 of the canonical envelope bytes. Expiry is whole Unix seconds, strictly after
  now and at most 600 s after issuance. The WebAuthn challenge is `base64url(SHA-256(message))`,
  unpadded, matching §2.2.1. Use an enrolled passkey with UV, exact RP and
  origin, revocation checks and a monotonic nonzero counter. This schema accepts passkeys only. In one
  transaction, the daemon CASes the action from requested to confirmed and advances the passkey
  counter, as V4's confirmation CAS already does (V31).
  A replay returns the existing status without advancing the counter or creating a second claim.
  Before each new effect, the runner derives the message again and rejudges the stored assertion
  against the current key. It also checks claim owner and generation, status, expiry, every byte
  hash and the frozen host facts. Neither a row flag nor an unsigned local invocation carries
  authority.
- Before a key, only capped inert queue and review records, ordinary reads and audit metadata may
  change. Neither the daemon nor the runner creates profile or preset files, staging files or output
  directories before confirmation. Draft rows carry no proof. Config loaders and effect dispatch
  ignore them. The serving daemon writes only approval metadata for onboarding. It writes neither
  configuration directory.

| Durable state | Allowed next step |
|---|---|
| Draft / requested | The runner freezes the review once. The daemon accepts a proof on the requested revision or records expiry. |
| Confirmed / claimed | A live runner acquires the action by CAS and revalidates the proof before reserving. Attended V4 cancellation can win before reservation. |
| Running | The owner reserves, dispatches and records each observed effect separately. An effect identity covers action, kind, target and bytes. |
| Succeeded / failed / expired / cancelled | Keep the status and the operation tombstone. A proven refusal before any effect is terminal for that action. |
| Uncertain | Keep the effect reservation and block redispatch. Observation may prove the delivered outcome. Unresolved effects go to attended reconciliation. |

### 2.2.1 Nearest precedent: #854 standing allowances. Decision: stay a V4 sibling

#854 (commit `e85b6482`) is the only passkey-confirmed, non-episode configuration write that ships
today, and it lives on the same Repos page (P12). Onboarding does **not** reuse or extend it. It stays
a sibling of V4 operator actions. Each of the four differences below decides that alone:

| # | #854 today (measured) | Onboarding needs | Decision |
|---|---|---|---|
| a | The effect is one daemon-side `INSERT INTO standing_allowances` through `openAllowanceWriter`, in the request handler (V28, V29). | The effect is a **file** write into the profiles/presets directories. The serving daemon must never perform it; the runner performs it after a durable claim (§2.2). | Reusing #854's handler would put the file effect in the daemon. Not acceptable. |
| b | The pending challenge is an in-memory map capped at 64. `take` deletes it and checks `PrepareExpiry`, so a pending grant does not survive a daemon restart. There is no claim, reservation, receipt or uncertain state (V27). | Durable draft → confirmed → claimed → running → receipt states, with crash recovery and an `uncertain` state that blocks redispatch (§2.2 table, O05). | An in-memory challenge cannot carry a file effect across a crash. Use V4's durable queue. |
| c | `grant` calls `authority.JudgeAssertion` on a synthetic `MintRequestRow{RequestID: "mr-0000000000000000", EpisodeID: <preset>}`. The browser hashes a `world-approval/v1` message, so an allowance assertion is a **mint-shaped** assertion. Only the digest content separates it from a real mint. The store never moves the passkey counter on grant (V28, V30, V31). | Its own prefix `world-onboarding-action/v1`, its own proof type, and a counter advance inside the confirmation CAS. | Extending #854 would put onboarding inside the mint message domain too. A sibling with its own prefix keeps the kinds apart by construction (below). |
| d | The Repos allowance section has its own status line ("Waiting for passkey to grant allowance for …"), its own `grantAllowanceWithPasskey`/`revokeAllowance` functions, and fetches `/surface/allowances` (V26). | Its own card and prompts. | Onboarding adds separate Repos sections and a separate card script. It does not call, wrap or edit the allowance functions, endpoints or status elements. |

**Cross-kind refusal.** Every WebAuthn assertion signs `SHA-256(message)` as its clientData challenge.
- An onboarding message starts with `world-onboarding-action/v1` NUL.
- Allowance-grant and mint messages start with `world-approval/v1` (V30).
- V4 messages start with `world-operator-action/v1` (V31).

The preimages differ in prefix, so an assertion made for one kind can satisfy another kind's expected
challenge only through a SHA-256 collision. Each judge also looks its expected challenge up in its own
place: onboarding by action ID in the sibling table, allowances by challenge in the in-memory map that
only `prepare` fills (V27). Onboarding confirmation therefore never calls `authority.JudgeAssertion` or
the allowance handler. The allowance and mint paths never read the sibling table. O03 kills each
crossing.

**Prompt distinction (d).** The onboarding card's heading and the status text before the passkey call
name the kind and target, for example "Save profile proposal `<project>` — passkey" or "Create preset
`<name>` — passkey". Each sits in the onboarding card, never in an allowance row. The allowance wording
("grant allowance", "standing allowance") never appears in onboarding text, and onboarding wording
never appears in allowance text. O13 checks both.

**Not changed here.** Two things about #854 are pre-existing behaviour, and this doc does not change
them: it reuses the mint message, and its grant does not advance the passkey counter. §8 routes them
to the controller as observations.

### 2.2.2 Credentials migration

At `fb4d1fde` the credentials store is at version 13 (V25), so the sibling table would be migration
**13 → 14**. The number is **assigned at S2 implementation time**, not now. Other rows also add
credentials migrations (versions 11–13 arrived from three different rows), so S2 re-measures
`credentialsSchemaVersion` on its base. It then takes the next free number and adds one
`if version < onboardingVersion` step plus the fresh-store concatenation (V25). If a parallel
migration lands first, S2 rebases and renumbers before merging. Its migration test upgrades from the
then-current version and from a fresh store, and asserts the existing tables are unchanged. A binary
older than the migration refuses the upgraded store (V25), so rollback means restoring the
pre-upgrade backup. S2 documents that in the quickstart.

### 2.3 Profile proposal

1. The operator enters a checkout path and a project. The runner applies §2.1 and the existing project
   grammar. It generates and parses the candidate in memory, then checks that both
   `<project>.proposed.json` and `<project>.json` are absent and that health reports no loaded or
   excluded profile for that project. The review shows the exact JSON, raw SHA, canonical checkout,
   target, and every command, probe and read root the profile grants. The intent fields, in order,
   are project, effective relative root and selected toolchain identities. The target is
   `<project>.proposed.json`.
2. After confirmation and fresh proof, identity and hash checks, reserve the exact write. Then publish
   the frozen bytes into the existing directory. Both kinds use the same install primitive: stage a
   0600 regular file under a private FD, fsync it, publish atomically without replacing (same-directory
   no-replace link), fsync the directory, and discard the private stage. All operations are bounded
   and FD-relative. Staging names cannot match any loader's file grammar. Any object already at the
   target (file, link, directory or case alias) is a conflict. Mode 0600 differs from terminal
   init's 0644 (P1) on purpose. The daemon runs as the operator, so it can still read the file.
3. Record path, inode and SHA in the receipt. Recovery records success only after proving that the
   installed inode is the action's recorded staging inode and that the bytes match exactly. Matching
   contents alone are not enough. An unproven publication is uncertain. If the runner is lost before
   reservation, there was no file effect. If it is lost after reservation, recover evidence without
   blindly publishing again. A refresh shows the same proposal, which stays inert (P1).

### 2.4 Profile requirement for presets (no activation dependency)

A preset may name a profile only when **all** of these hold, read at draft time and again just
before publish:

- Health on the configured loopback address lists that exact project in `exec_profiles`, with a
  `digest` equal to the raw SHA-256 of `<project>.json` as re-read now through the §2.1 directory FD.
  The badge alone does not count (P11).
- No `exec_profiles_excluded` entry names the project (V07).
- The profile's root resolves to this preset's canonical checkout under §2.1.

The intent records that project, digest, and health's `started_at` and build identity. If any of
them changes before publish, the operator needs a fresh review. A preset without a profile uses the
read-only template, or the se-tools template without `Workspace.Exec`/`Workspace.ExecLong`, as
terminal init does (V09). A proposed-only, unloaded or excluded project is not offered in the
picker. A request naming one anyway is refused, and no file is written.

### 2.5 Preset creation and start

- The review inputs are: name; approved main checkout; local base branch; configured remote name
  (default `origin`); agent (`codex`, `agy`, `claude`); mode (`headless`, `interactive`); an optional
  model from the runner's installed catalogue; a `se-tools` opt-in; and an optional profile that
  satisfies §2.4. `se-tools` is required when a profile is named. Derive the existing fixed grant
  template, scope, budgets, daemon, TTL and deadline (P5), and leave `launch.protocol` absent. The
  review shows every grant and the profile SHA if there is one. It accepts no arbitrary checks, grant
  JSON, credentials, repo-relative scripts or overrides. S5 exposes only the Codex headless start. For
  any other saved agent/mode pair, Repos shows its V4 availability and never picks a fallback launcher.
- Reuse launch-preset decoding and pure validation. Before review, validate the base ref, resolved
  commit, remote name and URL with bounded FD-relative reads of the main checkout's Git metadata. Use
  no helper, hooks, includes, Git config execution or network. Terminal init runs Git children here
  (V10); the browser path runs none. Ordinary metadata is supported, including packed refs. Refuse
  linked/gitfile worktrees, external config or includes, symlinked metadata, malformed or missing
  refs or remotes, remote helpers, URL rewrites and unsupported layouts. Allow explicit HTTPS and SSH
  URLs. The intent fields, in order, are: checkout identity, preset name, base, base OID, remote name,
  remote URL SHA, agent, model, mode, se-tools, profile project, raw profile SHA, and health
  `started_at`/build. The artifact is the existing preset schema's deterministic JSON with final LF.
  It is parsed before review and hashed again before publish.
- After its own passkey and a checked claim, install exactly those 0600 bytes at `<name>.json` using
  §2.3. Refuse invalid or reserved names, existing targets, and a profile that fails §2.4 at publish
  time. Before offering **Start episode**, observe the exact file receipt and the preset's
  availability in the V4 catalogue.
- **Repos → V4 start handoff (exact).** Today the V4 start card is reached only from the `/surface`
  bar: a typed `episode start <ep> --preset <p> --launch [--headless]` line goes to
  `GET /surface/verb.json?q=…`, whose `review` outcome carries `argv`, `catalogueGeneration` and the
  review text; the operator then enters a task of 1–8192 UTF-8 bytes without NUL, and the page POSTs
  `{argv, operationId, catalogueGeneration, task}` to `/surface/operator-actions` (V33). `/surface`'s
  query grammar admits only no keys or exactly one `brane` and one `at`; anything else is refused, and
  Repos has no link into the bar today, only the terminal copy box (V33, V15). Of the reviewer's two
  options (navigate to `/surface` with a strict preset prefill parsed by `app.js`, or extract a shared
  start-card module), S5 takes the first, following the parent's preference for standalone Repos assets
  over rewriting the shared app shell. **Start episode** navigates to `/surface?start-preset=<name>`.
  S5 extends `parseAppQuery` with exactly this one alternative form: a single `start-preset` key whose
  value matches the existing `PRESET_ID` pattern and is not `se-tools`; any other combination stays
  refused. The page only prefills the bar with `episode start  --preset <name> --launch --headless`
  (episode ID left empty for the operator), never submits, and the line then goes through the
  unchanged `verb.json` classification, task entry (the V33 inline-task contract) and V4 passkey. The
  prefill carries no authority: a mismatched or unknown preset is refused by `verb.json` exactly as a
  typed line would be.
- **Start uses V4 only.** "Start episode" opens the existing V4 start card
  (`episode start <ep> --preset <name> --launch --headless`, V18). V4 needs its own passkey, refuses a
  catalogue entry without a profile digest or a non-Codex agent (V12), and the start runs the daemon
  profile check (V07). It never calls
  `POST /surface/episode-launch`. That route runs under a standing allowance, which is a reusable
  authority that preset creation must not mint (P8). After creation the new preset has no allowance,
  so the composer's Launch button refuses it with `AllowanceRequired` (V13). That stays true until the
  operator separately grants an allowance through the existing Repos ceremony. A stale or excluded
  profile between creation and start must refuse exec eligibility at start (V07). A created preset
  never authorizes a launch or a mint.

### 2.6 Repos display of a proposal that is not yet active

**Data source.** Today `readSurfaceProfiles` builds rows from the profiles directory alone and opens no
credentials store (V17, V34). S3 extends `host/daemon/surface_onboarding.go` to left-join succeeded
`profile-propose` receipts from `credentials.db` (read-only open, keyed by destination directory
identity and basename) onto the scanned `proposed` rows. A proposal created by terminal `profile init`
has no receipt row; it renders with an explicit **terminal proposal (no UI receipt)** marker instead of
empty receipt fields.

A `proposed` row shows the project, raw SHA, canonical checkout, and the receipt's action ID and
time (or the terminal marker). It has an **inert** badge and no Start, Preset or Activate control. Below the badge, the
attended activation instruction from §3.2 appears as escaped text in a non-interactive `<pre>`. It
is never a button, link, clipboard action or bar prefill. Once a file is active on disk, the row
reads "active, not loaded by this daemon" until health shows the project with the same digest
(§2.4). The existing `unloaded` state already reports this (V17).

## 3. Boundary with activation (Phase 2b)

### 3.1 What this doc delivers without activation

- A safe terminal preview (S1) and browser proposals (S3). Operators can inspect, diff and save
  exact profile bytes without a shell.
- Presets and V4 start for any profile the daemon already loads: profiles present at boot, plus
  boot-snapshot profiles the existing re-probe promotes (V08).
- A durable `profile-propose` receipt, which is the **only** input the activation design consumes.

### 3.2 How a proposal becomes active until Phase 2b lands

Activation stays on the existing attended terminal path. Repos prints these steps as text (§2.6):

1. `ailang-worldd profile activate <project> --dry-run`. Check that the printed `sha256:` digest
   equals the receipt SHA on the card. Dry-run prints `parsed.Digest`, the SHA-256 of the exact bytes
   read (V05, V19).
2. `ailang-worldd profile activate <project>`. This renames the proposal to `<project>.json`. Its
   success line has no restart hint (V05).
3. Restart serve: `ailang-worldd service stop` then `ailang-worldd service start`. The CLI has no
   `service restart` verb (V20). If you skip the restart, episode start refuses with "the daemon on …
   has not loaded exec profile … serve loads its --exec-profiles-dir at startup: put … there and
   restart serve once" (V06). If the daemon excluded the profile at boot, start says "left exec profile
   … out at startup: …; fix … and restart serve once" (V06).

Because rename keeps the inode, the active file's inode equals the receipt's installed inode while
nobody has rewritten it. This doc records that fact. It does not act on it.

### 3.3 Interface the activation design consumes

A `succeeded` `profile-propose` row in the sibling table of this store. The receipt fields are:
action ID; store identity; installed service identity; project; effective relative root; toolchain
identities; destination directory path and device/inode; basename `<project>.proposed.json`; installed
file inode; raw SHA-256; confirmation time. `uncertain`, `failed`, `expired` and `cancelled` receipts
are not consumable. This doc defines no activation kind, restart, maintenance fence or live reload.
It does not choose between Phase 2b's options.

## 4. Threats and law placement

| Threat | Control | Tests in §5 |
|---|---|---|
| Another page or local process submits requests | V4 Host/Origin/fetch/media guards and caps. Local software can forge headers, so the proof and the runner's recheck protect the effect. Runner state, owner UID, installed binary and key enrollment are trusted as in V4. | O02–O05 |
| Replay or confused deputy across kinds, files, service or store; a V4, mint or allowance-grant assertion reused for onboarding or the reverse | Distinct prefix (`world-onboarding-action/v1` vs `world-approval/v1` and `world-operator-action/v1`), challenge and proof types; per-kind challenge lookup; raw digest; destination and operation binding; expiry; single-use CAS with a counter advance; effect receipts (§2.2.1). | O03–O05 |
| An onboarding prompt is confused with an allowance prompt on the shared Repos page | Separate card, kind-named prompt text, no shared functions or endpoints (§2.2.1 d). | O13 |
| Path traversal, symlink steering, destination race or file swap | Pinned root FD, no-follow traversal, actual spelling and identity, component comparison, immutable staged bytes, atomic no-replace publication. | O01, O06, O07 |
| Hostile repo markers, tooling, commands or review content | Static detection with bounded reads, checked toolchain facts, fixed templates, escaped rendering. Repo code can run later only inside granted broker confinement. Start pins the Git commit separately. | O01, O02, O11, O13 |
| A preset names a profile the daemon has not loaded, or one whose bytes changed on disk | §2.4 health-digest equality with the raw file, re-checked before publish. Daemon start checks still decide exec eligibility. | O11 |
| Preset creation becomes standing launch authority | No allowance write. Start goes only through V4 per-start proof. Episode-launch refuses without an allowance. | O11, O13 |
| A proposal is mistaken for an active profile, or the UI hands off a runnable command | Inert row with escaped instruction text. Picker and request refuse unloaded projects. | O07, O13 |

S1–S5 place the following pure functions over decoded facts in `design_docs/sketches/onboarding.ail`:
`goPreviewRefusal`, `onboardingActionRefusal`, `onboardingPathRefusal`,
`onboardingTransitionAllowed`, `onboardingInstallRefusal` and `onboardingPresetRefusal`. The last
encodes §2.4 as `profileUsableForPreset(listed, digestEqual, excluded, rootMatches)`. The parent's
`onboardingRestartRefusal` and `onboardingBootOutcome` belong to Phase 2b and are dropped. `requires`
states well-formedness of the decoded facts. `ensures` states each success implication and the stable
refusal precedence: shape, then proof, then policy/identity, then conflict. Model every meaningful
refusal as a case inside the contract's input domain. Prove the named contracts with the pinned Z3.
If the verifier cannot encode the rendering, use named inline tests for the canonical review text.
Mirror tests parse the actual sketch rows on the `TestOperatorDerivationLaws` pattern (V21) and
compare allowed transitions exhaustively against the SQL constraints and CAS sites. Every obligation
and test needs a named pass. Missing proof or test output, or a missing positive control, fails the
gate.

The Go host owns parsing and byte codecs, crypto, HTTP and WebAuthn transport, SQLite CAS, secure FD
operations, service identity and health observation. These need OS and credential authority, so they
cannot move to a registry package. There is no kernel addition and no grant widening (DESIGN §1, §14).

## 5. Acceptance gates and mutation plan

Gate IDs are kept from the parent for traceability. O08–O10 were retired with activation. Tests use
isolated temp directories and stores, an injected clock, a virtual enrolled UV passkey, and a fake
daemon health source. The O11/O13 daemon is a real fixture daemon that boots with one fixture
profile. Assert effect counts and file contents through public entry points. Run each mutant
separately against a green positive control.

| Row and named test | Baseline assertion | Mutations that must turn it red |
|---|---|---|
| O01 `TestProfilePreview` | `profile preview` emits one parseable document whose bytes, including the LF, match the terminal Go builder exactly. On success and on refusal, the inventories of the profile/preset dirs, the repo and the tool fixtures do not change, and a fake tool invocation counter stays at zero. It refuses missing or invalid arguments, an unpinned or changed toolchain, a missing, oversize, non-regular or linked marker, and an unrepresentable result. | Put the writer or detector subprocess on the preview path; accept each missing/invalid input separately; follow the marker link; remove the read/output cap or the parse guard; trim the LF; switch the detected command shape. |
| O02 `TestOnboardingRequest` | A valid draft writes one inert row, and normal Repos and Read verbs still work. GET, wrong method, bad Host/Origin/site/media/size and strict-JSON failure leave no row. It refuses an unknown kind (including `profile-activate`), wrong option or type, unknown or duplicate key, suffix JSON, NUL and invalid UTF-8. Oversize caps refuse. Path, bytes and reason render as escaped text. | Admit each invalid header/method/decoder case separately; route a GET to insert; admit `profile-activate`; remove each cap; set innerHTML from the review or the reason. |
| O03 `TestOnboardingProof` | Two valid UV proofs each bind their own exact intent. Missing, forged, revoked, cross-schema, expired or changed inputs refuse before any effect. A counter replay fails, and a duplicate confirmation returns the existing result. | Bypass each UV/RP/origin/enrollment/revocation/counter/expiry check separately; change the strict expiry equality; accept SSH or a V4 mint/start/finish proof; accept an allowance-grant assertion or a mint assertion (`world-approval/v1`) as an onboarding confirmation; let an onboarding assertion pass `POST /surface/allowances` `grant` or the mint judge; route onboarding confirmation through `authority.JudgeAssertion`; skip the counter advance in the confirmation CAS; omit each signed field separately (file SHA and LF, challenge, kind, id, store, service, policy, expiry); skip the worker's rejudgement. |
| O04 `TestOnboardingClaim` | A paused, stale, absent, skewed or incompatible runner refuses. Target contention, the cap, and changed bytes on a repeated id conflict. Double taps and lost POST/confirm replies give one claim, one effect and one passkey use. Cancel or expiry before the claim prevents the effect. | Relax each readiness check, the queue cap, the cancellation/expiry CAS or the target index; bypass the per-op digest check; repeat the claim or counter on reconnect; split proof and counter into two transactions. |
| O05 `TestOnboardingRecovery` | Inject faults at the claim, reserve, install and receipt boundaries. An unowned, expired or uncertain reservation cannot dispatch. An exact installed inode with matching bytes can reconcile, and a verified delivered effect is recorded once. | Remove the current-owner CAS; reserve after the effect; retry on timeout; adopt a matching hash without inode provenance; infer failure from a missing receipt; dispatch after expiry, revocation or a service-identity change. |
| O06 `TestOnboardingPaths` | A configured path resolves under the roots. Refuse absent, invalid or unsafe config, a prefix sibling, a dirty or relative path, a case alias, an external or internal link, a linked checkout, an unsafe destination, and a changed root/repo/destination inode. The canonical display matches the FD walk. | Accept an empty allowlist; allow a browser edit; use string-prefix containment; clean away a prohibited component; case-fold the spelling; follow each source/destination/marker link; ignore a changed inode or a writable parent; skip the linked-worktree refusal. |
| O07 `TestOnboardingProposal` | Before confirmation no output file exists. A valid proof installs exactly the reviewed LF-terminated bytes at `<project>.proposed.json`, mode 0600, and the fixture daemon's loader still skips it. A mismatched artifact, a changed marker choice, a wrong project, an existing proposal or active name (including a symlink or case alias), a loaded/excluded project, or a stage/publish/sync failure is never reported as a successful write. The row renders inert with escaped instruction text and no control (§2.6). | Move each filesystem mutation before the proof; re-render from the repo after review; skip the byte/project/toolchain checks, the active/proposed/health existence guard, atomic no-replace, fsync or mode; write `<project>.json`; treat an I/O failure as success; render the instruction as a button, link or prefill. |
| O11 `TestOnboardingPreset` | A valid template round-trips, and after its own passkey the file matches the review exactly with `launch.protocol` absent. Refuse a bad name/agent/model/mode/grants, a symlinked or linked checkout or unsafe Git layout, a bad, missing or moved base or remote, a wrong repo, and a profile that is proposed-only, unloaded, excluded, or loaded with a digest different from the on-disk raw SHA. Refuse an existing name and a newly unsupported V4 launch. A preset without a profile has no `Workspace.Exec`/`ExecLong`. Creation writes no allowance row, and `POST /surface/episode-launch` for the new preset returns `AllowanceRequired`. | Remove each guard separately (including the remote URL SHA, the health-digest equality and the `started_at`/build pin); trust the `loaded` badge; grant Workspace.Exec without a profile; insert an extra grant; allow arbitrary overrides; overwrite a file; run a child process during the draft; write an allowance on create. |
| O12 `TestOnboardingDerivationLaws` and `TestProfilePreviewLaws` | The drift driver reads named rows from the actual sketch, runs the implementation mirrors and exercises each planned refusal. A missing required identity fails. | Delete each required law, check or test identity; change a refusal or transition only in Go or SQL; replace a meaningful proof predicate with true. |
| O13 `TestOnboardingReposWalkthroughInChrome` | Runs the steps below with Codex. Observes exactly **three** confirmed passkey gestures (proposal, preset, V4 start), one confined start, and a real fixture `workspace-exec` result. Page source and browser events show no terminal command path anywhere in the run. The proposal's activation text is a non-interactive escaped element. Each passkey prompt text names its onboarding kind and target and contains no allowance wording. The allowance section's DOM and requests are identical before and after. | Auto-confirm on page load; skip any card; start when the preset is published; start through `/surface/episode-launch` or a fallback agent; offer the unloaded project in the picker; make the activation text actionable; show an onboarding prompt in the allowance status line or call `grantAllowanceWithPasskey`/`/surface/allowances`; suppress the broker result assertion. |
| O14 `TestOnboardingStaticDetectors` (S7) | Go, Python, Node and AILANG static fixtures each produce the intended parsed command set and bounded read roots with zero tool invocations. Mixed markers follow one reviewed root. | Execute from a marker or manifest; interpolate a repo-supplied command; follow a marker or toolchain link; mix roots; accept missing pinned facts; truncate one command family. |

**Browser walkthrough: option (i).** The fixture daemon boots with fixture profile `fx-active`
already loaded. The walkthrough proves the proposal card separately on a second, unused project.

Why (i): with (ii), an attended terminal activation and serve restart would sit inside a Chrome
test. That would put activation's restart semantics, which this doc deliberately leaves out, into
this doc's gate. It would also weaken the one assertion that makes the walkthrough worth having.
Option (i) keeps "no terminal handoff" exact for everything this doc ships. Phase 2b extends the
walkthrough with its own activation step.

1. Open Repos on the fixture service and choose **New exec profile**. Enter the allowlisted checkout
   and the unused project `fx-new`, then request a draft.
2. Compare the rendered JSON and SHA with the fixture, then approve **Save proposal** with the
   passkey (gesture 1). Assert `fx-new.proposed.json` holds the exact bytes. Assert the row is inert
   and its activation text is escaped and non-interactive. Assert that a mint naming `fx-new` refuses
   with the "has not loaded" error.
3. Choose **New preset**. Assert `fx-new` is absent from the profile picker and that a crafted request
   naming it refuses with no file. Enter the main checkout, base, remote, Codex, headless mode,
   profile `fx-active` and se-tools. Compare the exact JSON and approve with the passkey (gesture 2).
4. On the saved preset, assert that the composer's Launch returns `AllowanceRequired`. Then choose
   **Start episode**, enter the fixture episode ID and an inline task, and confirm the V4 start card
   with the passkey (gesture 3). Assert one session, one worktree and one launch.
5. Read the report and the fixture broker receipt on the surface. Assert the bound project
   `fx-active` and its digest, the Codex agent family, and a successful workspace-exec result. The
   browser trace shows exactly these three confirmed gestures and no terminal, pane or shell handoff.

**Gate commands.** Run each named test through this shell function. The jq check stops a skipped or
absent test from passing. Set the normal temp state/cache isolation before whole-repo runs.

```sh
onboarding_gate() {
  result="$(go test -count=1 -json -run "^$1$" "$2")" || { printf '%s\n' "$result" >&2; return 1; }
  printf '%s\n' "$result" | jq -se --arg name "$1" 'any(.[]; .Action == "pass" and .Test == $name)'
}
```

| Rows | Command(s) |
|---|---|
| O01, O12 (S1) | `onboarding_gate TestProfilePreview ./cmd/ailang-worldd`; `onboarding_gate TestProfilePreviewLaws ./cmd/ailang-worldd` |
| O02–O04, O12 (S2+) | `onboarding_gate TestOnboardingRequest ./host/daemon`; `… TestOnboardingProof ./host/approval`; `… TestOnboardingClaim ./host/store`; `… TestOnboardingDerivationLaws ./host/store` |
| O05–O07, O11 | `onboarding_gate TestOnboarding{Recovery,Paths,Proposal,Preset} ./cmd/ailang-worldd`, one call per test |
| O13, O14 | `onboarding_gate TestOnboardingReposWalkthroughInChrome ./cmd/ailang-worldd`; `… TestOnboardingStaticDetectors ./cmd/ailang-worldd` |
| Every sprint | `AILANG_BIN=~/.pinned-ailang/v1.0.0-rc.5/ailang WORLD_PKG_AILANG_BIN=~/.pinned-ailang/v1.0.0-rc.5/ailang ./scripts/verify_ail.sh` (gate-primary pin, V22); `go build ./...`; `go test ./...`; `go test -count=1 ./host/verifygate`; `go test -count=1 -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker` |

For O12, the required AILANG identities are the §4 functions as each lands, plus their named
inline tests. A sentinel mutation removes a required proof or test from the sweep input and must fail
the manifest assertion. Every sprint that ships a user entry point also runs its new quickstart
commands verbatim against disposable fixtures.

## 6. Sprint split

| Sprint | Independently landable scope | Gate |
|---|---|---|
| S1 — exact-byte Go preview | **M1** Add `profile preview --repo <abs> --project <name> --go-root <abs> --go-mod-cache <abs> --go-version <literal>` for terminal operators. It uses fixed installed Go facts and shares the Go command shape and parse/serialize path with init. JSON goes to stdout, diagnostics to stderr. It runs no child process, takes no profile directory argument and writes no file. **M2** Add `goPreviewRefusal`, the drift test and a runnable quickstart. Target 350–500 changed lines. S1 needs no runner, passkey, daemon or service, and gives S3 its generator. | O01, O12 (S1); the `^TestProfileInit` family; common gates. Temp repo, fake executables, synthetic facts. |
| S2 — sibling proof and queue | Credentials migration at the next free version (14 at `fb4d1fde`, re-measured on S2's base; §2.2.2) and rollback compatibility, the strict signed sibling envelope with two kinds, passkey proof/claim/cap, and inert fixtures over guarded routes. Kinds stay disabled in production until S3/S5 wire their handlers. If this exceeds one V4 sprint budget, cut after codec+proof. | O02–O04, O12; V4 start/finish proof, replay and schema parity unchanged. |
| S3 — browser profile proposals | Attended runner configuration with the fixture installer, safe draft, exclusive proposal publisher, the Repos propose card, receipt, and inert row (§2.6). | O02–O07, O12. |
| S5 — preset and Codex start | Static Git validator, §2.4 health-digest check, exact-byte preset writer, the Repos preset form, the V4 "Start episode" entry, the walkthrough and the runbook. | O02–O06, O11–O13. |
| S6 — agy exit | **Deferred.** The V4 launcher still accepts Codex only (V12). Extending the typed launch lane is V4 work that this doc's gates do not need. | — |
| S7 — other detectors | **Kept, last.** Static Python, Node and AILANG detection from the approved catalogue, under the §2.1 limits. It is independent of activation and widens which repos can be onboarded. | O01, O02, O06, O07, O12, O14. |

S4a/S4b (fence, activation) moved to Phase 2b, and the sprint numbers keep the parent's gaps for
traceability. S2–S7 size estimates belong in the sprint plans, using V4 §8 changed-line accounting.

## 7. Files and collision surface

S1 touches exactly these files:

| File | Change |
|---|---|
| `cmd/ailang-worldd/profile_init.go` | Profile dispatch/help and a shared Go shape/build/serialize seam. Existing init tests keep passing. No commits since `90c7b40a` (V23). |
| `cmd/ailang-worldd/profile_preview.go` (new) | Read-only terminal adapter. S3 reuses its generator with facts from the runner. |
| `cmd/ailang-worldd/profile_preview_test.go` (new) | CLI, non-mutation, quickstart and sketch-drift tests. |
| `design_docs/sketches/onboarding.ail` (new) | `goPreviewRefusal` and its named cases. |
| `scripts/verify_ail.sh`, `host/verifygate/module_manifest_gate_test.go` | Add the sketch module/proof and exact inline-test identities, outside the Tier-1 kernel floor. Busy files: 17 commits since `90c7b40a` (V23). |
| `docs/QUICKSTART.md` | Runnable terminal preview example. |

Later collision points: V4 action proof/store/migration; runner dispatch and config under
`cmd/ailang-worldd`; handler registration under `host/daemon` (`daemon.go` route table, V13);
`host/surfacepage/repos/repos.js`, which #854, #868 and #870 all changed (V15); and the shared
`composer.js`, which S5 does not edit. #854's backend is listed below because it shares Repos, the
credentials store and the approval judge with these sprints:

| #854 file (V26–V29) | Shared with | Sprints |
|---|---|---|
| `host/daemon/surface_allowances.go`, `surface_allowances_test.go` | Repos POST guards; the `approvalRoute` family | S3, S5 (read-only reference; not edited) |
| `host/daemon/daemon.go:1313–1314` (allowance routes) | route table where `/surface/onboarding-actions` registers | S2, S3 |
| `host/store/allowances.go`, `allowance_schema.sql`, `host/store/credentials.go` | credentials migration chain and version | S2 |
| `host/authority/judge.go`, `host/approval/passkey_assert.go` | passkey judging that onboarding must **not** route through | S2 (O03 cross-kind arms) |
| `host/surfacepage/repos/repos.js` (`grantAllowanceWithPasskey`, `revokeAllowance`) | Repos page | S3, S5 (new sections only) |

Two more files carry this doc's own later changes:

| File | Change | Sprint |
|---|---|---|
| `host/daemon/surface_onboarding.go` | Left-join succeeded `profile-propose` receipts from `credentials.db` onto scanned `proposed` rows; terminal proposals get the "terminal proposal (no UI receipt)" marker (§2.6, V34). | S3 |
| `host/surfacepage/app/app.js` | `parseAppQuery` admits exactly one extra form, `?start-preset=<PRESET_ID>`, which prefills the bar and never submits (§2.5, V33). Shared app shell: one function plus the prefill call site. | S5 |

The local worktree scan found S1-file deltas only in stale
`docs/QUICKSTART.md` branches (V24). Before routing each sprint, the controller must check open PRs
and active worktree diffs against these tables.

## 8. Split provenance

- Parent: `design_docs/planned/w-ui-profile-preset-onboarding.md` r1 (535 lines, now marked superseded).
- Round 1, r0 pick-time quorum, 2026-12-03T09:10:35Z. Author `claude:claude-opus-5-5`; seats oc-glm-5-3,
  oc-kimi-k3 and codex:gpt-6.2-astra. Reject ×3 plus controller reject; $0.059. Objections landed across
  Phase 2: no live-registration transport, `profile init` writing before the passkey, and no action
  kinds, allowlist, tests or threats.
- Round 2, r1 re-quorum, 2026-12-03T09:28:09Z. Author `codex:gpt-6.2-sol`; seats claude-fable-5-2@claude-p,
  gemini-4-carbon and oc-glm-5-3. Reject ×3, controller pass; $0.146. Objections landed on **§2.4
  activation only**: the restart contradicted the row's attended "no full daemon restart", option (a)
  was rejected without measurement, and the fence rested on an uninventoried set of admission sites.
  No reviewer objected to §2.1–§2.3 or §2.5, which this doc carries.
- D-WORLD-141 = C (Mark, attended 2026-12-08): "re-quorum §2.1–§2.3 + §2.5 as their own doc;
  activation becomes a separate design measuring A first, then B only if A fails."
- Controller observations (pre-existing, outside this row, measured in V28–V31): #854's browser
  allowance grant judges a `world-approval/v1` mint-shaped message under a synthetic mint row, while
  terminal SSHSIG grants use `world-allowance/v1` (`AllowanceMessage`). The grant also does not advance
  the passkey counter. These are candidates for a separate issue, not work for this doc.
- Activation is a separate future doc (row 269 Phase 2b). It measures option A first: a live
  single-profile load that extends the daemon's existing boot-snapshot re-probe/promote path (V08).
  It considers B, a restart under a fence, only if A fails.

## 9. Verification Log

All commands ran in this worktree at `fb4d1fde`. Each Observed entry is an excerpt.

| ID | Command | Observed |
|---|---|---|
| V01 | `git rev-parse HEAD`; `grep -n '^269\. ' design_docs/world-mission.md`; `grep -n 'D-WORLD-141' design_docs/world-mission.md` | `fb4d1fdefc46…`. Row at 6463 begins `[PHASE 1 LANDED attended 2026-11-25 (PR #664, #665` and ends "with live single-profile probe, no full daemon restart". Ledger line 1121 ends `**ANSWERED — C (split):** … (Mark Edmondson, attended 2026-12-08…)`. |
| V02 | `grep -n '"preset", "profile"\|profile list\|preset list' host/verbs/lookup.go`; `grep -n 'surface/profiles\|surface/presets\|surface/repos' host/daemon/daemon.go` | `lookup.go:39` puts both words in Other; `:102–106` give `Class: Read` to the two list forms. `daemon.go:1311–1312` register the profiles/presets GETs, `:1324–1325` the Repos page/script. |
| V03 | `grep -n 'proposed\.json\|os.OpenFile(path\|toolprobe.Output(' cmd/ailang-worldd/profile_init.go` | `:23` "It never activates a profile: serve skips *.proposed.json"; `:363 os.OpenFile(path, os.O_WRONLY\|os.O_CREATE\|os.O_EXCL, 0o644)`; `:587 toolprobe.Output(ctx, goBin, rootAbs, "env", "GOROOT", …)`; `:621 toolprobe.Output(ctx, uv, rootAbs, "python", "find")`. |
| V04 | `grep -n 'ExecProposedSuffix' host/broker/exec_startup.go` | `:106 ExecProposedSuffix = ".proposed.json"`; `:382` the directory loop skips a name when `strings.HasSuffix(name, ExecProposedSuffix)`. |
| V05 | `nl -ba cmd/ailang-worldd/profile_init.go \| sed -n '848,932p'` | `:848 func runProfileActivate`; `:905 os.ReadFile(proposed)`; `:909 broker.ParseExecProfile(raw)`; `:913 parsed.Project != project`; `:922` dry-run prints `parsed.Digest … would activate`; `:926 os.Rename(proposed, active)`; `:929` `"activated exec profile %q (%s, root %s, cmds [%s]): %s\n"`, with no restart text. |
| V06 | `nl -ba cmd/ailang-worldd/episode.go \| sed -n '584,605p'` | `:589` "left exec profile %s out at startup: %s; fix %s and restart serve once"; `:599` "restart serve so it loads the bytes you are about to confirm"; `:603–604` "has not loaded exec profile %s (loaded: %s); serve loads its --exec-profiles-dir at startup: put %s there and restart serve once". |
| V07 | `grep -n 'checkDaemon(' cmd/ailang-worldd/*.go \| grep -v _test`; `grep -n 'type HealthExecProfile\|type HealthExecExclusion' -A7 host/daemon/daemon.go`; `grep -n 'excludedWhy\[project\]\|p.Digest != b.Digest' host/daemon/workspace.go` | `episode.go:553 func checkDaemon` is called at `episode.go:449`, `episode_preset.go:51`, `episode_resume.go:172` and `approve.go:394`. Health has `Project`/`Digest`/`File` (`daemon.go:722–725`) and an exclusion with `Reason`/`OutOfTime` (`:732–736`). `workspace.go:214` refuses an excluded project and `:221` a bound digest mismatch. |
| V08 | `nl -ba host/daemon/workspace.go \| sed -n '320,400p'`; `grep -n startOutOfTimeReprobe host/daemon/daemon.go` | `:323–325` "one-shot background re-probe for any directory exec profiles that ran out of the 9 s startup budget … promoted live without a restart"; `:345` copies `e.outOfTimeProfiles`; `:359` caps the budget at 3 min; `:384 e.toolState.RegisterProfile(p)`; `:394` publishes to `byProject`. `daemon.go:1084` calls it once. |
| V09 | `grep -n 'Workspace.Exec\|loadMintProfile(\|O_EXCL\|"origin"' cmd/ailang-worldd/preset.go`; `nl -ba cmd/ailang-worldd/preset.go \| sed -n '641,656p'` | `:457` "Workspace.Exec requires a preset profile", `:459` the same for ExecLong; `:548` remote default `"origin"`; `:641 json.MarshalIndent`; `:649 os.OpenFile(path, …O_EXCL, 0o600)`; `:653 f.Write(append(data, '\n'))`. |
| V10 | `nl -ba cmd/ailang-worldd/preset.go \| sed -n '612,623p'`; `grep -n 'Protocol' cmd/ailang-worldd/preset.go`; `git log --oneline 90c7b40a..HEAD -- cmd/ailang-worldd/preset.go` | `:614–615` runs `worktree.Output(ctx, git, …)` for `rev-parse`, `check-ref-format` and `remote get-url`; `:620 loadMintProfile`. `:59 Protocol string \`json:"protocol,omitempty"\``; `:416` "launch protocol must be acp when set". The init flags (`:548–553`) include no protocol flag. Three commits since the parent base, including `056e8fb9 … headless ACP launcher (#951)`. |
| V11 | `sed -n '1,6p' host/store/operator_schema.sql`; `grep -n 'operatorSchemaVersion\s*=' host/store/*.go` | Header "Credentials schema 10. Used for both a fresh store and the v9 upgrade" (the version that introduced these tables); `episode_id TEXT NOT NULL`; `kind … CHECK (kind IN ('start', 'finish'))`. `operator_runner.go:12 const operatorSchemaVersion = 10`. The current version is in V25. |
| V12 | `grep -n 'p.Preset.Agent != "codex"\|start.Agent != "codex"\|filepath.Base(in.binary) != "codex"' cmd/ailang-worldd/operator_{catalogue,launch}.go`; `grep -n 'func TestOperatorStartWalkthroughInChrome\|virtualPasskey(t' cmd/ailang-worldd/operator_browser_chrome_test.go` | `operator_catalogue.go:64 … p.Preset.Agent != "codex" \|\| p.ProfileDigest == "" {`; `operator_launch.go:57` and `:88` pin Codex. The existing Chrome test at `:143` creates a virtual passkey at `:167`. |
| V13 | `grep -n 'episode-launch' host/daemon/daemon.go`; `nl -ba host/daemon/surface_episode_launch.go \| sed -n '98,101p;226,250p;318p'` | `daemon.go:1317 POST /surface/episode-launch`. The handler comment reads "validates the preset and active standing allowance … spawns `ailang-worldd run <preset> --headless --task <file>`". `:240` "no active standing allowance covers preset %q; grant one at /surface/repos" (code `AllowanceRequired`); `:244 al.PresetSHA256 != presetSHA256` → `AllowanceDrift`; `:318 args := []string{"run", preset, "--headless", …}`. |
| V14 | `git show --stat 5740167f \| head -16`; `grep -n "episode-launch" host/surfacepage/app/composer.js` | #862 changed `app/composer.js` (+2162), `app.css` and a test only. `composer.js:2039 fetchFn('/surface/episode-launch', {`. |
| V15 | `git show --stat a00b8d7e \| tail -6`; `grep -n "fetch('/surface\|credentials: 'omit'" host/surfacepage/repos/repos.js \| head`; `nl -ba host/surfacepage/repos/repos.js \| sed -n '163,175p'` | #868 changed `surface_resources.go`, `repos/index.html` (+4) and `repos.js` (+70). `repos.js:566–569` fetch presets/profiles/allowances/resources with `credentials: 'omit'`; `:165` "Grant allowance (Passkey)"; `:173 'ailang-worldd episode start <ep> --preset ' + p.name + ' --task <file> --launch'` is a copy box. |
| V16 | `grep -n 'deny_read' cmd/ailang-worldd/profile_init.go; echo rc=$? control=$(grep -c deny_read host/broker/exec_profile.go)` | The init grep printed nothing, `rc=1`; the positive control printed `control=4` (`exec_profile.go:80 DenyRead … json:"deny_read,omitempty"`, `:209` strict key list adds `"deny_read"`, `:235–236` parse). |
| V17 | `nl -ba host/daemon/surface_onboarding.go \| sed -n '84,112p'` | `:86–88` state `proposed`; `:96 ProbeStatus: "unloaded"`; `:97–99` an `active` row becomes `loaded` when `loadedByProj[project]` exists, keyed by project with no digest comparison; `:112 row.Digest = parsed.Digest` from disk. |
| V18 | `nl -ba host/surfacepage/app/app.js \| sed -n '3400,3405p'`; `grep -n 'operatorPath =' host/daemon/surface_operator.go`; `nl -ba host/daemon/surface_operator.go \| sed -n '139,141p'`; `grep -n 'id, suffix, hasSuffix' host/daemon/surface_operator.go` | `reviewValid` accepts `ailang-worldd episode start <id> --preset <p> --launch [--headless]`; `operatorPath = "/surface/operator-actions"` at `:21`; `:140 family := func(p string) bool { return p == operatorPath \|\| strings.HasPrefix(p, operatorPath+"/") }`; `:162 id, suffix, hasSuffix := strings.Cut(strings.TrimPrefix(r.URL.Path, operatorPath+"/"), "/")`. |
| V19 | `grep -n 'sha256.Sum256(data)' host/broker/exec_profile.go` | `:225 sum := sha256.Sum256(data)`. The digest is computed over the exact bytes read. |
| V20 | `grep -n 'usage: ailang-worldd service' cmd/ailang-worldd/service.go; grep -c '"restart"' cmd/ailang-worldd/service.go` | `:40 usage: ailang-worldd service install\|status\|upgrade\|stop\|start\|uninstall`, a positive control that lists `stop`/`start`. The `"restart"` count is `0`. |
| V21 | `grep -n 'func TestOperatorDerivationLaws' host/store/*_test.go`; `grep -n 'export func allowed' design_docs/sketches/operatoraction.ail` | `operatorderive_drift_test.go:43`; sketch `:157 export func allowed(kind: string, from: string, to: string) -> bool`. |
| V22 | `grep -n '"release": "v1.0.0-rc.5"\|"role": "gate-primary"' pins/ailang-releases.json` | `:28 "release": "v1.0.0-rc.5"`; `:35 {"role": "gate-primary", "since": "2026-12-07", …}`. CLAUDE.md's v0.64.1 text is older than this pin. |
| V23 | `git log --oneline 90c7b40a..HEAD -- cmd/ailang-worldd/profile_init.go \| wc -l`; same for `scripts/verify_ail.sh` | `0` (empty); control `17` (e.g. `63720775 fix(connector): … (row 273 S2a)`). |
| V24 | For each `git worktree list` entry: `git -C <wt> diff --name-only fb4d1fde...HEAD -- <S1 files>` | 71 worktrees. Only `docs/QUICKSTART.md` appears, in `eval/world-iter362-row256-r1`, `review/world-iter362-validation`, `mergecheck/world-iter451` and `check/world-iter456-merge` (stale). No other S1 file appears. |
| V25 | `nl -ba host/store/credentials.go \| sed -n '52,61p'`; `grep -n 'user_version\|version < ' host/store/credentials.go` | `:58–60` "version 10 adds operator actions; version 11 adds standing session allowances and draw ledger (row 224); version 12 adds package reservations; version 13 adds narrow_children"; `:61 const credentialsSchemaVersion = 13`. `:418` "user_version %d is newer than this binary's %d; use a compatible binary"; `:457 if version < 10`, `:460 if version < 11`, `:463 if version < packageReservationsVersion`, `:466 if version < narrowChildrenVersion`; `:490` fresh store execs `credentialsSchemaSQL + operatorSchemaSQL + allowanceSchemaSQL + packageReservationsSQL + narrowChildrenSQL`. |
| V26 | `git show --stat e85b6482 \| tail -6`; `grep -n 'allowances' host/daemon/daemon.go \| sed -n '2,3p'`; `grep -n 'function grantAllowanceWithPasskey\|function revokeAllowance\|Waiting for passkey' host/surfacepage/repos/repos.js` | #854 changed `daemon.go` (5), `surface_allowances.go` (+546), `surface_allowances_test.go` (+151), `surface_approve_post_guard_test.go` (2), `repos.js` (+138). `daemon.go:1313 GET /surface/allowances.json`, `:1314 POST /surface/allowances`, both `d.approvalRoute(…)`. `repos.js:51 async function grantAllowanceWithPasskey`, `:73` "Waiting for passkey to grant allowance for ", `:103 async function revokeAllowance`. |
| V27 | `nl -ba host/daemon/surface_allowances.go \| sed -n '28p;52,98p;228,233p'`; `grep -n 'allowanceChallenges' host/daemon/daemon.go` | `:28 maxPreparedAllowances = 64`; `:52–55 type allowanceChallengeStore struct { mu sync.Mutex; items map[string]preparedAllowance }`; `:93 delete(s.items, challengeHex)`; `:94 if now >= p.PrepareExpiry`; `:229–232` actions "prepare", "grant", "revoke". `daemon.go:451 allowanceChallenges allowanceChallengeStore` is a plain struct field, with no persistence. |
| V28 | `nl -ba host/daemon/surface_allowances.go \| sed -n '430p;444,453p;471,476p;130,131p'` | `:430 prep, ok := d.allowanceChallenges.take(now, body.Challenge)`; `:444–452 syntheticRow := store.MintRequestRow{RequestID: "mr-0000000000000000", … EpisodeID: prep.PresetName, …}`; `:453 authority.JudgeAssertion(ctx, ro, syntheticRow, …)`; `:471 d.openAllowanceWriter()` → `:131 store.OpenCredentials(d.credentialsPath)`; `:476 wr.GrantAllowance(ctx, store.StandingAllowanceRow{…`. |
| V29 | `grep -n 'allowanceSchemaVersion\s*=\|func .*GrantAllowance\|INSERT INTO' host/store/allowances.go`; `sed -n '23,26p' host/store/allowance_schema.sql`; `grep -c 'os.WriteFile\|os.OpenFile\|os.Create' host/daemon/surface_allowances.go; echo control=$(grep -c 'os.OpenFile' host/daemon/surface_episode_launch.go)` | `:12 allowanceSchemaVersion = 11`; `:70 func (c *Credentials) GrantAllowance`; `:83 INSERT INTO standing_allowances (`. Schema: `CREATE UNIQUE INDEX … standing_allowances_active_preset ON standing_allowances(preset_name) WHERE revoked_at IS NULL`. File-write count in `surface_allowances.go`: `0`; control `1` (`surface_episode_launch.go:54`). |
| V30 | `nl -ba host/surfacepage/repos/repos.js \| sed -n '66,71p'`; `grep -n 'func MessageHash' -A2 host/approval/request.go`; `grep -n 'MessagePrefix =\|AllowancePrefix =\|OperatorActionPrefix ' host/approval/*.go \| grep -v _test`; `grep -n 'MessageHash(in.Admit' host/approval/passkey_assert.go` | `repos.js:66 new Uint8Array(90)`, `:67 msg.set(new TextEncoder().encode('world-approval/v1'), 0)`, `:71 crypto.subtle.digest('SHA-256', msg)`. `request.go:225 func MessageHash` → `SignedMessage`; `request.go:26 MessagePrefix = "world-approval/v1"`; `allowance.go:29 AllowancePrefix = "world-allowance/v1"` (used by `AllowanceMessage`, called only from the SSHSIG verifier at `:251`); `operator_action.go:29 OperatorActionPrefix = "world-operator-action/v1"`; `passkey_assert.go:40 h, hErr := MessageHash(in.Admit.StoredDigest, in.Challenge, in.Admit.ExpiresAt)`. |
| V31 | `for f in host/store/allowances.go host/store/operator_cas.go; do echo $f $(grep -c 'usePasskey(' $f); done`; `grep -n 'usePasskey(' host/store/operator_cas.go`; `grep -n 'OperatorActionMessageHash' host/approval/operator_signed.go` | `allowances.go 0`; `operator_cas.go 1` (positive control): `:100 if err := usePasskey(ctx, tx, binding.Name, PasskeyUse{CredentialID: id, SignCount: int64(count)})`. `operator_signed.go:120 h, hErr := OperatorActionMessageHash(d, challenge, expiry)`. |
| V32 | `grep -n 'pending >= 16' host/store/operator_actions.go` | `:206 case pending >= 16:` |
| V33 | `sed -n '2726,2733p;3393,3405p;3430,3445p;3469,3470p;3492p' host/surfacepage/app/app.js`; `grep -n -i 'prefill\|episode start' host/surfacepage/repos/repos.js` | `:2726` "parseAppQuery is /surface's query grammar: none ({}), or exactly one brane and one at; else null". `:3393 OPERATOR_PATH = '/surface/operator-actions'`; `:3396 PRESET_ID = /^[a-z0-9][a-z0-9-]{0,50}…/`; `:3398–3399 taskValid`: string, length > 0, no `\0`, ≤ 8192 UTF-8 bytes. `:3434 request = { argv: panel.argv, operationId, catalogueGeneration: panel.catalogueGeneration, task }`; `:3443 io.fetch(OPERATOR_PATH, {method: 'POST', … credentials: 'omit' …})`. `:3469–3470` a `review` outcome yields `{argv, catalogueGeneration, body: b.text}` after `reviewValid`. `:3492 io.fetch('/surface/verb.json?q=' + encodeURIComponent(raw), …)`. `repos.js`: no `prefill` match; only `:173` the copy-box `episode start` text (control: the grep matches). (Controller-measured, r2.) |
| V34 | `grep -n 'type surfaceProfileEntry' -A9 host/daemon/surface_onboarding.go`; `grep -c 'Credentials\|credentialsPath\|OpenCredentials' host/daemon/surface_onboarding.go`; control `grep -c OpenCredentials host/daemon/surface_allowances.go` | `:27–36 surfaceProfileEntry{Project, State, ProbeStatus, ExcludeReason, Root, Commands, Digest, Error}` — no receipt fields. Credentials references in `surface_onboarding.go`: `0`; control in `surface_allowances.go`: `3`. `:64 func (d *Daemon) readSurfaceProfiles()` scans the directory only. (Controller-measured, r2.) |
| V35 | `sed -n '345,354p;359,363p;583,597p' cmd/ailang-worldd/profile_init.go` | `:345 func marshalProposal` uses `json.NewEncoder`, `SetEscapeHTML(false)`, `SetIndent("", " ")`, `enc.Encode(p)` (Encode appends the final LF). `:363 os.OpenFile(path, os.O_WRONLY\|os.O_CREATE\|os.O_EXCL, 0o644)`. `:583 goBin, err := exec.LookPath("go")`; `:587 toolprobe.Output(ctx, goBin, rootAbs, "env", "GOROOT", "GOMODCACHE", "GOVERSION")`; `:593` refuses output that is not three lines. The preview reuses `marshalProposal` and replaces the `go env` child with the operator-pinned facts (§2.1). (Controller-measured, r2.) |

## 10. Quorum log

| Round | Doc | Author | Seats | Verdicts | Where the objections landed |
|---|---|---|---|---|---|
| r0 pick-time (2026-12-12T10:20:27Z) | r0, 423 lines | `claude:claude-opus-5-5` | oc-glm-5-4, oc-kimi-k3-1-pro, codex:gpt-6.3-astra all ABSENT (unreachable ×2, quota); reserve gemini-4-neon | gemini-4-neon reject; controller pass; $0.0546 | §2.2 had no precedent analysis of #854's existing Repos passkey ceremony, and #854's backend was missing from the collision surface. P6/V11 cited the wrong credentials schema version (10, not 13). r1 adds §2.2.1, §2.2.2 and P12, fixes P6/V11, adds V25–V32 and the cross-kind arms in O03 and O13. |
| r1 re-quorum (2026-12-12T10:27:57Z) | r1, 504 lines | `claude:claude-opus-5-5` | same seats, same three ABSENT (unreachable ×2, quota); reserve gemini-4-neon | gemini-4-neon reject; controller pass; $0.0647 | New surfaces, not r0's: the Repos→V4 start-card handoff was unverified (V18 read only `reviewValid`; `app.js` missing from §7), and §2.6's receipt fields had no data source (`surface_onboarding.go` scans disk only; missing from §7; terminal proposals unspecified). The reviewer's `proposed_fix` is concrete and does not dispute the design direction. |
| r2 (controller, narrow-refinement carve-out) | r2 | controller applies the r1 reviewer's `proposed_fix` text | — (no further quorum round: the protocol allows one revision and one re-quorum) | — | Applied verbatim: V33–V35 (measured by the controller at `fb4d1fde`); §2.5 names the exact handoff and takes the reviewer's first option (`/surface?start-preset=` prefill parsed by `app.js`); §2.6 left-joins receipts and marks terminal proposals; §7 adds `app.js` (S5) and `surface_onboarding.go` (S3); §2.2's proof message is the raw byte string with challenge `base64url(SHA-256(message))`. |
