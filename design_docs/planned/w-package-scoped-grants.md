# w-package-scoped-grants — r0

**Status** — Planned, design first. Row 291, clause 3, mission iteration 487.
**Authority** — Mark, filed attended 2026-12-06. W2 and W8 from the AILANG swarm pilot.
**Base** — World `dev` at `aa6e0bde`. The external pilot source was read at AILANG `9a7e18a08`.

## 1. Why

Two agents can use credentials for the same episode and therefore the same
checkout. Today both must hold `Workspace.Write@worktree` to edit any file.
Both can then edit a sibling package. Delete has the same problem under its
own effect. The three write tools have identical worktree authority at
discovery and dispatch. The tool handler binds the worktree or its configured
module root, and the pinned child confines writes to that root and protects
selected paths. The current boundary cannot express package ownership. [V02–V08, V14]

The queue headline needs a qualification. All six named tools still declare
`worktree`, and all ten grants in the built-in `se-tools` set use it. The
explicit JSON example in `docs/presets.md` does too. The statement that
*every* tool grant is worktree-scoped is false as a daemon-wide claim.
There are 19 published tools in the checked-in manifest, including two using
`skills`, two using `episode`, and one using `history`. Those scopes name
different resources. The rest of the table includes reads and commands
whose writes are incidental or program-controlled. [V02–V06, V09–V12]

The pilot reports 15 agent runs in chess arm D, including three lead runs.
It started with seven packages and added `san` and `game` over the first two
requests. Its worker profile allows the package source, its checkpoint
subtree, and lease-related names. Its lease is advisory. The pilot lead is
itself confined, with the harness doing setup. W8 here asks for an attended
World lead workflow with worktree write authority. It is a proposed role,
not a description of the pilot lead's permissions. [V15–V18]

Recommend **A, package write grants in one shared worktree**. Ship brokered
file changes first. Keep dependency reads worktree-wide. Extend the same
ownership rule to checkpoint and lease targets through a host binding that
can be tested with fixtures before AILANG ships those verbs to World.

## 2. Verification log

World line numbers are from the clean `aa6e0bde` checkout before the design
was written. In this table, **Pilot** means
`design_docs/planned/v0_63_0/m-pkg-swarm-escalation-experiment.md` in the
separate AILANG checkout. Commands in V03, V04, V11, V19–V21 are shown below.

| ID | Claim measured | Observation at base |
|---|---|---|
| V01 | Base and charter | `git rev-parse --short=8 HEAD` returned `aa6e0bde`. Initial `git status --short` returned no lines. `design_docs/world-mission.md:6460` says “NEXT — design first” and “yes put it in the queue rows”. |
| V02 | Queue's six tools and broader tool table | `cmd/ailang-worldd/episode.go:146–151` has the six names in the row, each with `Scope: "worktree"`. Lines 152–164 include CLI, short/long exec, search/list, and the non-worktree scopes. `packages/se-tools/transitions.json:123–132,183–192` sets write/edit access cost 0 and declared write cost 1. |
| V03 | Published and preset scope census | The manifest access-scope census returns `2 episode`, `1 history`, `2 skills`, `14 worktree`. `cmd/ailang-worldd/session_new.go:149–162` contains ten default worktree grants. `docs/presets.md:54–59` shows `Workspace.Read/worktree`, `se-tools`, and explicit `Workspace.ExecLong/worktree`. The non-worktree JSON example search there returns no matches, with a worktree match on line 57. |
| V04 | Package scope absent at the named surfaces | The bounded literal search returns no `package:` lines. The `worktree` control returns 170 matching lines with the same file set. V05–V08 measure runtime authorization directly. |
| V05 | Admission and instantiation are separate | `host/transitionreg/bind.go:59–80,86–103,130–151` uses `broker.Allows` on access, copies declared effects, and compares proposal requirements exactly. `host/broker/confined.go:87–98` checks the whole effect/scope/cost triple. `host/broker/decide.go:46–62,95–115` checks effect, exact scope equality, expiry, then budget. |
| V06 | Same gate for launch and discovery, prior scope precedent | `cmd/ailang-worldd/episode.go:626–639` also calls `broker.Allows`. `host/broker/handlers_ailang.go:428–465` allows `skills` for Discover/skill ops and otherwise demands `worktree`. `host/daemon/workspace.go:648–659` routes reads to the worktree, episode or history handler. `host/daemon/world_history.go:102–112` checks `Workspace.Read/history`. |
| V07 | Actual file-effect path boundary | `host/broker/handlers_ailang.go:439–473,496–509,641–658` checks op/fields and sends the re-encoded request to pinned `policy-tool`. In AILANG `v0.64.1` (`ede2e94b4`), `internal/fileguard/resolve.go:22–85,89–126` follows in-root links, preserves missing suffixes and rejects absolute or escaping links. `internal/policytool/fs_ops.go:195–217,222–289,292–316` checks protected paths and hard links, creates missing write parents and unlinks the final delete symlink itself. World search/list separately walks with `Lstat` and refuses symlink traversal (`host/broker/workspace_search_list.go:176–225`). |
| V08 | Root and case behavior | `host/daemon/workspace.go:743–755` requires the episode directory to resolve to itself. `host/daemon/workspace_layout.go:83–104` selects an optional module subdirectory for tools. `host/broker/handlers_ailang.go:58–82` records the mixed-case APFS finding and the pinned upstream case-fold fix. Upstream `internal/policytool/fs_ops.go:193–204` says protected names are case- and normalization-folded. |
| V09 | Check, CLI and Run differ | `host/broker/handlers_ailang.go:502–508,529–532` observes worktree changes for Check and CLI. `packages/se-tools/se_tools/cli.ail:108–149` allowlists operations and refuses `fmt` with `write`. `host/broker/handlers_ailang.go:537–553` independently checks the flag. `host/broker/handlers_ailang_run.go:46–53,163–177` includes FS in the base run capabilities. `host/broker/handlers_ailang.go:58–64` identifies the in-tree run cache. |
| V10 | Exec is a process boundary | `host/broker/exec_settings.go:92–118` emits `AllowWrite: []string{spec.Worktree, spec.Cache}` and the protected denies. `host/broker/handlers_exec.go:267–272` requires worktree Exec. `host/broker/handlers_exec_long.go:27–30,61–79` requires worktree ExecLong, charges one for start and zero for collect. `host/broker/exec_long.go:526–535,984–999` gives the child its snapshot and later records the snapshot delta and cleans up. |
| V11 | Enumeration sites from an earlier scope | The `world-history` grep finds 37 lines across the manifest/descriptions, launch table and tests, host awareness/stdio, publish tests, coordinator fixtures, daemon routing/MCP tests and usage docs. The row-273 S2 diff names `host/projection/mcp.go` as well. See the command and selected lines below. |
| V12 | Current agent-launch seam | `cmd/ailang-worldd/episode.go:642–671` instructs operators to launch outside the checkout, disables Codex shell/unified exec and uses Claude's empty native tool list. `cmd/ailang-worldd/episode_launch.go:533,612–614` calls `childenv.AllowedForAgent`; `host/childenv/childenv.go:144` defines it. This is row 292's landed allowlist, independent of file authority. |
| V13 | Budget, provenance and replay | `host/coordinator/effectful.go:97–123` locks by episode and seeds budget from durable spend; `host/store/journal.go:1127–1164` groups by effect/scope and sums intent costs. `host/daemon/session_self.go:79–86` uses the same keys. `host/broker/broker.go:182–229,261–267,402–407,438–478` persists authority decisions and requests, debits after intent and checks replay tuples. `host/coordinator/effectful.go:448–501` re-runs the plan and seeds replay from recorded scopes. |
| V14 | Attended mint can bind multiple credentials to one tree | `cmd/ailang-worldd/session_new.go:277–291,435–460,541–564,570–596,643–679` shows reuse, the grant review prompt, mint and one-time private file output. `cmd/ailang-worldd/session.go:510–534` splits grant budget at the final colon. `host/authority/resolver.go:64–77,149–164` binds a credential to episode and grants and deliberately omits credential ID from the downstream binding. |
| V15 | Pilot topology and scale | Pilot:72–75 names optional arm E “D in worktrees”. Pilot:361–367,387 records seven packages, adds `san` then `game`, and records 15 runs (3 lead, 10 Haiku, 1 Luna, 1 Opus). `tools/pkgpar_swarm/task-chess/requests/r1.new:1` is `san: board fen movegen`; `r2.new:1` is `game: board fen movegen san`. |
| V16 | Pilot confinement and W8 | Pilot:117–131 specifies OS write confinement, nested package exclusions and advisory leases; Pilot:162–167 says the lead never writes the shared checkout. The measured harness call `tools/pkgpar_swarm/pilot.sh:287–301` passes the worker's source and checkpoint directory plus a regex beginning at the lease record name. That argument list does not itself enumerate nested-package denies or bound the lease suffix. Compare the doc's nested rule with those three arguments as a positive control for where roots originate. Pilot:592–599 identifies W2 and W8; `pilot.sh:87–104` creates the new skeletons. |
| V17 | Pilot store layout and checkout identity | `tools/pkgpar_swarm/pilot.sh:50–58,79–85` sets source at `$W/repo`, store at `$W/store`, and locates the checkout's existing store directory. AILANG `internal/pkg/checkpoint_store.go:102–158` hashes the absolute Git top level (falling back to the package directory outside Git), selects the named store or state checkpoints, and creates staging inside the package subtree. `tools/pkgpar_swarm/task-chess/base/board/ailang.toml:2` names `chess/board`. |
| V18 | Lease is more than one file | AILANG `internal/pkg/lease.go:17–33,73–88,298–336` specifies the record, its exact `.lock` sibling and exclusive create/replacement. `internal/pkg/atomic_write.go:20–45` creates a same-directory `.<basename>.tmp-*` before replacement. The remaining lease siblings do not acquire authority through that operation. |
| V19 | The pin and unreleased seam | `pins/ailang-releases.json:28–37` pins **five** active roles at v0.64.1, including the tool role as well as the four named by the pilot. The checkpoint/lease source search at the tag finds no matches in the specified registration and store files. HEAD supplies six matches including command registration and the store selector. The World CLI package-op search is empty, with `pkg_docs` as a positive control. |
| V20 | Scope-law precedent and binding rules | `CLAUDE.md:12–27`, `design_docs/coding-standards.md:10–45,90–103`, `design_docs/DESIGN.md:27–45,610–639` require pure law, host effects, package-first and mutation gates. `design_docs/sketches/worlddapi.ail:23–36` has the exact `isLoopbackHost` postcondition and seven rows. `host/broker/sketch_laws_test.go:19–24` loads and replays those rows. `design_docs/semantic-laws.json:12–13` binds both mirrors. `.github/workflows/ci.yml:398–410` runs the law ratchet. The targeted base tests below passed. |
| V21 | Rulings checked before opening a decision | `design_docs/world-mission.md:1052,1058,1065,1070,1096,1111,1113,6358,6460–6462` records the long lane, attended/key ceremony, standing allowance bounds, preset model, semantic-law ratchet, open messaging scope, conditional long-delta promotion, delegated-minting gate and swarm rows. Pilot:574–588 records the attended choice of World as the long-term swarm home. |
| V22 | Same-episode A2A reconciliation | `host/projection/projection.go:363–364` passes the client task ID into Dispatch. `host/coordinator/coordinator.go:136–149,294–333` keys by surface/episode/task and reconciles a committed receipt before effect binding. `host/projection/mcp.go:138,159` uses a host-generated task ID for MCP. |
| V23 | Attended issuance while serving | `cmd/ailang-worldd/session.go:161–174` takes the separate credentials writer lock and explains the pre-migration exception. `cmd/ailang-worldd/session_new.go:424–432,514–522` takes the episode lock before the prompt and opens credentials for writing after approval. |

### Command observations

V03 scope census and preset examples. The second grep exited 1. The third
found the literal example on line 57.

```sh
jq -r '.[] | .access.scope' packages/se-tools/transitions.json | sort | uniq -c
git grep -n -E '"scope":"(skills|episode|history)"' -- docs/presets.md
git grep -n -F '"scope":"worktree"' -- docs/presets.md
```

V04 bounded absence and positive control. The first exited 1 with no output.
The second printed `170`.

```sh
git grep -n -F 'package:' -- cmd/ailang-worldd/episode.go cmd/ailang-worldd/session_new.go packages/se-tools/transitions.json docs/presets.md host/broker/handlers_ailang.go
git grep -n -F 'worktree' -- cmd/ailang-worldd/episode.go cmd/ailang-worldd/session_new.go packages/se-tools/transitions.json docs/presets.md host/broker/handlers_ailang.go | wc -l
```

V11 row 273 S2 enumeration. The search returned, among others,
`episode.go:162`, `episode_test.go:423`, `session_new_test.go:301`,
`hosts_awareness.go:17,250`, `mcp_stdio.go:416`, `mcp_stdio_test.go:378`,
`cmd/world-publish/setools_manifest_test.go:66,88`,
`host/coordinator/setools_descriptor_test.go:25,152`,
`host/coordinator/setools_package_test.go:170,300,350,547`,
`host/daemon/setools_e2e_test.go:58`, `cliwalk_e2e_test.go:44`,
`transitions.json:1204,1280,1286` and `docs/QUICKSTART.md:982,1006`.
The diff result included `host/projection/mcp.go` and
`host/verifygate/module_manifest_gate_test.go`.

```sh
git grep -n -E 'world-history|historyScope|"scope": "history"' -- cmd/ailang-worldd host/coordinator host/daemon host/broker cmd/world-publish packages/se-tools docs
git diff --name-only 8bde8441^ 8bde8441 | rg 'episode|tool|manifest|mcp|quickstart|presets|history'
```

V19 release-source control and CLI control. The tag grep exited 1. HEAD
reported `commands_pkg_checkpoint.go:20,30`, `commands_pkg_lease.go:7,13,18`
and `checkpoint_store.go:125`. For the World pair the first grep exited 1
and the second found `cli.ail:112,129`.

```sh
git -C /Users/voightkampff/dev/sunholo-data/ailang rev-parse --short=9 v0.64.1
git -C /Users/voightkampff/dev/sunholo-data/ailang grep -n -E 'pkgCheckpointCommand|pkgClaimCommand|pkgReleaseCommand|AILANG_CHECKPOINT_ROOT' v0.64.1 -- 'cmd/ailang/commands_pkg*.go' cmd/ailang/pkg_commands.go internal/pkg/checkpoint_store.go
git -C /Users/voightkampff/dev/sunholo-data/ailang grep -n -E 'pkgCheckpointCommand|pkgClaimCommand|pkgReleaseCommand|AILANG_CHECKPOINT_ROOT' HEAD -- 'cmd/ailang/commands_pkg*.go' cmd/ailang/pkg_commands.go internal/pkg/checkpoint_store.go
git grep -n -E '"(lock|pkg_claim|pkg_checkpoint|pkg_release|pkg claim|pkg checkpoint|pkg release)"' -- packages/se-tools/se_tools/cli.ail host/broker/handlers_ailang.go
git grep -n -E '"(pkg_docs)"' -- packages/se-tools/se_tools/cli.ail host/broker/handlers_ailang.go
```

V20 targeted base gate. It returned `ok` for `host/broker` (0.356 s),
`cmd/ailang-worldd` (0.628 s) and `host/lawratchet` (0.464 s).

```sh
GOCACHE=/Users/voightkampff/.cache/ailang-mission-go go test -count=1 -run '^(TestLoopbackLawSketchRows|TestEpisodeToolEffectsMatchTheManifest|TestSessionNewPresetEqualsDeclaredEffects|TestLawRatchetHoldsAtHEAD)$' ./host/broker ./cmd/ailang-worldd ./host/lawratchet
```

V21 ledger check. Selected hits were D-WORLD-84/89/96/101/127/142/144 and
row 196. No earlier ruling among those grants a lead a mint capability.

```sh
rg -n 'D-WORLD-(8[49]|9[69]|101|142|144)|delegated minting' design_docs/world-mission.md | cut -c1-500
```

**UNMEASURED** — arm E merge overhead and relative performance, since the
pilot records A versus D for chess. The live daemon's feature flags, the
current OS policy on every executor, the full base suite, and the end-to-end
checkpoint workflow under World were outside these read-only measurements.
The pilot's OS results remain pilot results. No socket test was run here.

## 3. Design

### 3.1 Grant and target identity

- `package:<dir>` is an explicit grant scope for `Workspace.Write` and
  `Workspace.Delete` only. `<dir>` is relative to the bound episode's
  Git worktree root. Start with one or more slash-separated lowercase ASCII
  components matching `[a-z0-9][a-z0-9_-]*`, at most 64 bytes each and 256
  bytes in total. The same bytes must appear at mint, in the grant and in
  the broker. Refuse aliases, empty components, separators other than
  slash, drive/volume forms, absolute paths and dot components. Reject
  ambiguous existing names through the physical walk below.
- Tool arguments still use worktree-relative file paths. Scoped mutations
  require the daemon's AILANG module root to equal the worktree root in r0.
  Refuse an incompatible override at binding and report it at attended mint
  when the daemon can resolve it. This prevents two meanings of `packages/a`.
- A package grant is a strict narrowing for the corresponding **source
  mutation** effect. A worktree write grant can directly mutate any package
  source subject to existing protections. It conveys no checkpoint or lease
  authority in a store outside the checkout. Read is a separate grant.
  The literal `skills`, `episode` and `history` scopes keep exact matching.
- Any package grant makes that credential a package worker. One worker
  credential names one package directory. The lead may keep a separate
  worktree-write credential in the same episode. Refuse mixed package and
  worktree mutation grants, duplicate scoped grants, and process grants
  outside the worker allowlist. Worker grants are source Write/Delete,
  worktree Read, and optional existing read/discovery scopes. S3 can add
  the two hardened toolchain effects below. Validate the complete set at
  issuance and on session hydration. Expiry cannot switch a credential
  from worker mode to legacy worktree mode.

### 3.2 Admission, selection and budget

Use the literal `worktree-file` for the *requirement* in the three updated
descriptors and their plans. It is a broker selector for a single typed
file mutation, never an issued scope. Keep the existing package and
descriptor wire schemas. Publish the three changed descriptors and their
AILANG sources together, with an attended activation on the updated daemon.

1. For access cost zero, MCP listing, A2A discovery and launcher
   preapproval call the same selector-aware `broker.Allows`. It admits a live
   grant for the requested effect and either `worktree` or the worker's
   canonical `package:<dir>`. It conveys tool visibility only. Access to
   an ordinary literal `worktree` requirement still uses exact matching.
2. The bound invoker first checks the original declared triple. Constrain
   the selector to a single cost-one Write/Delete requirement under the
   matching cost-zero access requirement. Then bind it privately to the
   credential's concrete scope. This happens before the existing exact
   `Decide`, intent and handler dispatch. A plan or tool payload cannot
   supply a concrete scope, change the effect or change the cost. The
   handler accepts only write/edit for Write and delete for Delete and
   rejects unexpected payload keys. Limit the selector to the three
   built-in file transitions at manifest validation and at bind. Pass the
   transition ID from the trusted registry snapshot in the in-memory bind
   envelope.
3. Ordinary worktree grants continue through the existing handler. The
   narrowed scope dispatches to the broker's anchored file operations in
   §3.3 and can resolve only source paths. Reuse the existing episode lock
   and spend seed. The debit key is `(episode, effect, concrete scope)`.
   Sibling write budgets are distinct. Read spend stays shared by the
   episode under `Workspace.Read/worktree`. Renewing or replacing a worker
   for the same package keeps its accumulated spend. The approved budget
   is the cumulative ceiling for that scope.

A2A client task IDs are episode-wide at base (V22). With package workers,
key their A2A receipts and in-flight requests by the canonical worker scope
as well. Use a host-produced scope discriminator in the existing episode
prefix, delimited outside the client task ID grammar. This prevents a
worker from reconciling a sibling or lead receipt by reusing its task ID.
Keep same-scope retries idempotent and preserve the legacy ID for ordinary
sessions. Keep the existing episode prefix for provenance reads and recovery.

### 3.3 Filesystem boundary

Resolve from the daemon's canonical episode root. A file path may contain
ordinary filename characters beyond the narrower grant grammar, subject to
the existing plan vocabulary. Reject blank, absolute, drive-qualified,
backslash, NUL and `..` paths before filesystem access. Remove harmless
`.` and redundant slash components before the walk, and apply protections
to the resulting canonical relative path and each newly created ancestor.
Never infer containment by slicing a textual directory prefix.

The broker walks from a trusted opened worktree directory and obtains the
real directory entry spelling and identity under each parent. Scoped
write and edit refuse traversed symlinks, including a symlink at the final
name. Scoped delete may unlink a final symlink entry with its real parent
resolved, as today. It never follows that final entry. Refuse links in
package roots and intermediate components even if their destination would
be inside the package. Match actual on-disk spellings exactly on both
case-sensitive and case-insensitive volumes. Reject an input spelling that
opens an existing entry without an exact name match. Missing names count
as missing only after checking for a filesystem alias. Carry the
resolved, worktree-relative component path into the pure rule. A resolved
source file must be strictly beneath the granted directory. Reapply the
existing built-in and operator protected paths with their case and
normalization behavior. Use the existing canonical protected matcher
(`host/broker/exec_protected.go:214–256`) where its pattern semantics
agree with the pinned file handler. Scope cannot override a protected path.

Keep the resolution and use tied to the same directory handles. Use
descriptor-relative, no-follow lookup and mutation on Darwin and Linux,
with exclusive creation of new names. An `EvalSymlinks` preflight followed
by the worktree-wide child would leave the mutation free to resolve a
different path. Reject nonregular files for write/edit and refuse
multiply linked files. Write or edit via a bounded temp file and atomic
replacement in the authorized parent, preserving file mode as needed.
Delete one entry using that parent handle. The edit's unique-match read
and replacement run inside the same episode critical section. If a node
has changed since resolution, fail closed. Refuse unsupported root or
mount configurations. Treat the daemon administrator and people with
independent host writes as trusted to preserve the bound worktree and its
directory topology. Scoped clients get no tool for moving directories.

An intermediate directory below the granted root with a real
`ailang.toml`, or a reserved package root, belongs to another package.
Refuse writes through that boundary, including manifest edits/deletes.
Recognize the manifest alias according to the host filesystem. A parent
worker cannot create a new nested manifest below its own root. R0 allows
reservations for disjoint worker roots only. A trusted operator can assign
an existing nested package if the covering package has no worker
reservation. The covering package, if assigned alone, can still edit its
own files outside that existing nested boundary. Serialize overlap
validation when recording the reservation. Retain the reserved root for
the life of the episode, including during expiry or escalation.

The scoped implementation needs host filesystem primitives. Keep it
behind the existing broker effect handler rather than reimplementing
legacy worktree changes or changing the frozen kernel. Pin scoped behavior
against the upstream policy-tool for transfer bounds, single-file delete,
expected-content edit and protections. Scoped operations deliberately use
the stricter link rules above.

### 3.4 W8 and attended issuance

The lead proposes the directory, effect budgets and TTL using the task
brief or its recorded output. Mark reviews and issues an explicit grant on
the **existing** episode with the attended `session new` reuse path, for
example `--grant Workspace.Read=worktree:50 --grant Workspace.Write=package:packages/san:20`.
Add Delete only when needed. Use a distinct private `--out` destination
for each worker. The prompt shows the episode, scope, physical parent,
missing/existing leaf, budgets and TTL. Operator approval remains the
mint authority. There is no requirement that the lead hold a special new
effect to propose a scope. The credential itself conveys no mint authority.
The existing separate credentials writer lets the operator do this while
the current daemon serves (V23).

The leaf may be absent and need not yet have an `ailang.toml`. Its
immediate parent must be an existing safe directory, and the prompt and
under-lock validation bind that parent and canonical child name. Mint
reserves the path without creating it. A first authorized write to
`packages/san/ailang.toml` can create the reserved leaf and descendants
below it. It cannot create a missing shared parent such as `packages/`.
Revalidate after approval and before first creation. If a symlink, file
or case alias occupies the reservation, refuse without replacing it.
The lead can prepare missing shared ancestors with its existing write
grant. Finish scope and protection checks for the entire proposed path
before creating any ancestor. A refusal during preflight changes no files.
Failed mint validation or a declined prompt also changes no files or
credentials. Persist the reservation and grant together in the credentials
transaction. Record the approved parent identity and leaf state, and
hydrate the resulting binding at use. Refuse a replaced parent or
existing root. A same-scope reissue uses the same reservation.

R0 issues package grants through attended `session new --grant` on a
reused Git episode. The persisted grant uses the usual JSON shape.
Refuse package grants in launch presets, published App grants, unattended
allowance draws and pending launch requests for this slice. When
a launch path cannot establish no native workspace writes, use an
MCP-only client outside the checkout. The tool descriptions and launch
preapproval reflect the package worker's capabilities in either case.

### 3.5 Tool behavior

| Tool | Package worker | Reason |
|---|---|---|
| `ailang-write`, `ailang-edit`, `ailang-delete` | Opt in per effect with `package:<dir>`. | File target is visible to the broker, and the anchored operation can enforce its authority. |
| `ailang-read`, `workspace-search`, `workspace-list` | Existing `Workspace.Read@worktree`; can see sibling dependencies. | Read authority and protected read policy stay separate from package ownership. |
| `ailang-check`, `ailang-cli` | Block in S2. In S3 optionally grant their existing worktree scopes only through an enforced read-only-worktree runner, with private writable scratch. | Static check and allowlisted CLI are intended for diagnostics, but the existing path observes production side effects after execution. Keep dependencies visible. Keep the CLI verb/flag allowlist. Fail closed if policy, cache, interpreter or read roots cannot be verified. |
| `ailang-run` and RunEnv/RunNet | Refuse in package credentials, including explicit worktree grants. | Program-selected FS writes and run cache do not have a single broker-visible target. A future narrowed runner must bind all writes. |
| `workspace-exec` | Refuse in package credentials. | Command allowlist and CWD are insufficient. Allow-write must be rendered from resolved per-package targets, with the worktree read-wide and only private scratch otherwise writable. That is a new process profile and needs an OS denial probe. |
| `workspace-exec-start`, `workspace-exec-collect` | Refuse both in package credentials, including zero-cost collect and supplied run IDs. | The long lane uses a writable whole-tree snapshot and ownership by episode. A future scoped lane needs package-bound owner identity, snapshot write confinement, and the same check at any promotion into the live tree. D-WORLD-84/144 stay in force. |

Do not treat a worktree delta as a write guard. S3's read-only profile is
for the existing pinned Check/CLI children, with a deny-by-default write
fixture on supported hosts. Use the same episode read roots for
dependencies, no profile-supplied arbitrary environment, and separate
scratch per worker or invocation. Check availability at grant admission,
use and discovery. Derive launcher preapproval for worker diagnostics
from the live daemon's admitted list. A deliberate trusted lead action can
still affect the shared checkout. The guarantee is each package
credential's effective writes through World.

### 3.6 Checkpoint and lease targets

The pilot layout is `<store>/<cid>/<ns>/<pkg>/` and
`<store>/<cid>/leases/<ns>/<pkg>.json`. Its store is next to the worktree.
The checkout ID is keyed by checkout location, not the commit SHA. Package
name comes from package identity, not from the source directory basename.
An external store cannot be addressed as a relative source path and
`package:packages/san` does not implicitly grant any outside path.

Define a host-owned binding from `(episode, canonical package dir)` to
the canonical task store root, upstream checkout ID and one validated
`ns/pkg` identity. Pin this binding in scoped provenance when active.
Reject symlinked state roots and namespace aliases, duplicate bindings
for the same state targets and identity drift. Require a trusted binding
validated against the package manifest before enabling state targets for
a W8 reservation. Never take the store path or target package identity
from an agent's effect payload or inherited environment.

The reusable authorization rule takes an explicit target kind. A bound
checkpoint operation can mutate the package's one subtree, including
its staging, HEAD and locks. A bound lease operation can mutate the exact
record and its exact lock plus same-directory temporary names for atomic
replacement, checked by basename and the pinned writer's generated
suffix grammar. Avoid a raw prefix allow for lease paths. Provision
common store/namespace ancestors as host-owned before enabling a child
writer. Store target kinds are separate from source and may only be used
by the trusted adapter for a typed operation. A future OS profile
must enforce the same resolved paths and atomic-write footprint. If its
filesystem primitives can only grant the entire lease namespace, use
typed broker mediation for leases.

S4 proves this scope mapping with a fixture and no new agent-facing
state writer. Before row 293 there is no production store binding, no
extra source file-tool target, and no store environment variable injected
by this row. Row 293 supplies release-dependent store semantics and calls
this seam after verifying the released layout. Its toolchain can read
the task's dependency checkpoints under an explicit read binding.

### 3.7 Refusal, provenance and replay

Return the existing tool refusal envelope with an additive code
`PackageScopeDenied` and, when safe, the worktree-relative requested path
and approved scope. The message should tell the agent which owned directory
it can change. Distinguish invalid paths, invalid bindings and missing
package state, with stable codes. Preserve normal policy refusal accounting:
an admitted call refused by the file handler has an intent, a recorded
structured result and costs one. An authority denial before dispatch
keeps the existing broker denial label and costs zero. Neither type
performs a file mutation on denial. MCP and A2A use the same codes.

Record the plan selector, concrete effect/scope/cost, original request
hash (including the payload), episode, budgets and outcome via the
existing intent and effect record. Include resolved relative target, disposition and a policy
version in scoped results, including refusals when resolution is safe
to disclose. Pin any future state binding by digest with typed target
kind, relative target and checkout/package identity. Use the issuance
record for the attended grant. Distinguish package authorities in
provenance by scope, while keeping row 291 at episode/scope precision
when two credentials are reissued for the same scope. Do not copy
credential IDs from the authentication boundary or record host-absolute
state paths in agent output.

Replay the original plan against its archived source. The presence of
the selector in that plan marks the new replay path. Pair each effect
with its ordered effect record, re-derive the concrete request using
the recorded scope, and verify effect, cost, request hash, recorded
scope form and result/decision consistency. Refuse a scope outside
the selector's legal concrete forms, or a request ref inconsistent with
the re-derived request bytes. A filesystem refusal remains the
historical result even when a missing path has since appeared. Replay
must neither resolve current symlinks nor consult current credentials,
read the live checkpoint store or redispatch. Replay of legacy literal
worktree plans still uses their exact recorded scope and existing bytes.

## 4. Alternatives

| Option | Benefits | Costs and broken assumptions |
|---|---|---|
| **A. Shared worktree and package scope** | One worktree and dependency view. Stored checkout ID and path-linked package graph agree across workers. World records its own write permissions and effects. | Requires broker, descriptor/launcher, mint and replay work, plus path-race and alternate-writer controls. World serializes brokered effects by episode. End-to-end throughput is UNMEASURED. [V05, V07, V13, V17] |
| **B. Worktree per package, pilot arm E** | Existing World grants and exec profiles can be used without a new scope. Concurrent workers do not mutate the same filesystem tree. | Each checkout still gives its worker write access to the whole copy. AILANG derives a different checkout ID for each Git top level, and the pilot's live path dependencies and shared checkpoint HEADs split. Reproducing the shared dependency view requires copying/refreshing, selective promotion and merge/conflict policy, or changing the upstream store contract. Rewriting the store location alone doesn't unify checkout IDs. Arm E comparison cost is UNMEASURED. [V10, V15, V17] |
| **C. Per-agent OS profile alone** | Closest to the pilot. One profile can cover native tools and subprocess writes. | Current explicit file effects go through a child scoped to the worktree/module root and the daemon's Exec sandbox also writes the whole tree. An outer *agent* profile cannot narrow that daemon-side action. Giving each handler a profile could address process writes but would still need trusted binding, MCP visibility, accounting and replay. Use OS enforcement for commands where broker-visible file targets are insufficient. [V06, V07, V10, V16] |

Choose A. B is a useful experimental control if it is compared against
other World arms (Pilot:622–623).

## 5. Pure law and host responsibility

Place the law in `packages/se-tools/se_tools/package_scope.ail`. Its
inputs are already decoded canonical relative names, the selected effect,
the target kind and host facts. The proof covers decision semantics. The
broker owns filesystem resolution, open/rename/unlink, scope issuance and
state binding. Follow row 275's parsed-law binding for the Go mirror.

Use these contract identities. The syntax below is a specification of
the postconditions. Write and verify the corresponding AILANG definitions
against the pinned release during S1.

| Law | Intended contract |
|---|---|
| `packageSourceContains(root, path)` | Given a nonempty canonical root and canonical resolved target, `result == startsWith(path, root + "/")`. Equality with the root itself returns false. Use the pinned string API and verify the slash in the law and named tests. |
| `packageSourceAllowed(contains, protected, nested, regularTarget)` | `result == (contains && !protected && !nested && regularTarget)`. The host sets the last fact for a valid operation, including an unlink of a final link entry or a valid proposed new file. |
| `packageEffectSelectable(effect, scope, canonicalPackage)` | `result == ((effect == "Workspace.Write" or effect == "Workspace.Delete") and (scope == "worktree" or canonicalPackage))`. The parser supplies `canonicalPackage` from the exact scope bytes. This predicate applies only to the selector. Ordinary scopes still use equality. |
| `packageStateAllowed(bound, sameIdentity, kind, inCheckpointTree, exactLeaseName)` | `result == (bound and sameIdentity and ((kind == "checkpoint" and inCheckpointTree) or (kind == "lease" and exactLeaseName)))`. The name fact means record, lock or valid operation-owned temp. Source is a separate kind. |

Add a parsed Go drift test using `sketchtest.Load`, `Pick` and `Replay`
per V20. Include same root, child, prefix lookalike, sibling and case
alias rows, each individual veto with the others held true, and both
state target kinds with cross-kind and unbound negatives. For the source
predicate, prove the contract with actual string prefix construction.
If the pinned encoder cannot prove it, measure that failure, file it
upstream and use the standards' named inline fallback with positive
and negative identities enforced by the gate. A boolean placeholder
for the entire containment assertion would leave the string boundary
unverified. Bind every mirrored law in the inventory and the CI
ratchet. Host tests separately prove that canonical facts describe
the actual operation.

## 6. Sprint slices and gates

Each named gate below has a positive arm and an independent negative
assertion. Run the stated mutant against the test, then restore and run
the pristine control. The standards' full AILANG and Go verification
commands are the implementation gates. Treat a socket bind permission
failure in the design sandbox as **UNINFORMATIVE UNDER SANDBOX**.

### S1 — Scope vocabulary and laws

| Test | Assertion | Mutant killed |
|---|---|---|
| `TestPackageScopeGrammar` | CLI spec and JSON accept the same canonical directory, reject aliases and wrong effects, and round-trip the literal with two colons in the full CLI grant spec. Existing history and skills still decode. | Split at first colon or silently clean the grant's input spelling. |
| `TestPackageScopeLawDrift` | Parsed AILANG rows agree with the Go selector and both source laws. The verifier reports each required law identity, and skipped/missing rows fail. | Erase the slash from the Go path predicate, remove a veto, or remove the selected law from the binding/gate. |
| `TestPackageScopeBindExactTriple` | Bound file selector instantiates only canonical grant scopes for the declared effect and cost. A direct `worktree` requirement or undeclared operation cannot use a package grant. | Let selector matching run for every literal `worktree` requirement or let the caller set the concrete scope. |

### S2 — Scoped file tools, attended mint, ledger and replay

| Test | Assertion | Mutant killed |
|---|---|---|
| `TestAttendedPackageMintReuse` | The operator can issue two explicit scopes to an existing episode, including one absent leaf, without creating it at mint. Decline, overlapping reservation, mixed broad grant, wrong module root, and unattended draw each refuse. | Require scope leaf to exist, skip overlap under the lock, or coerce package workers to the default preset. |
| `TestPackageScopedFileOps` | Write, edit and delete succeed in `packages/san`. A sibling (`packages/san-extra`), a nested package, root files, protected paths and a hard-link alias are unchanged. Read can see the sibling. An authorized first write creates a reserved missing package. | Use lexical prefix without a separator, drop the nested/protected/link rule, or ignore missing-leaf authorization. |
| `TestPackageScopeResolveAndUse` | Exercise absolute and traversal refusals, intermediate and final link cases, actual case aliases on a case-insensitive fixture, and a deterministic replacement between resolution and use. Remove a final symlink in the allowed parent and verify its target is intact. | Reopen the original string by absolute path, accept mismatched real case, or follow the final delete link. |
| `TestPackageScopedBrokerSurfaces` | MCP list/call, A2A and launch preapproval expose the same three declared file tools when both write effects are granted. A sibling write is a recorded typed refusal of cost one. A blocked process tool spawns zero children. The broad control still writes the sibling. | Change listing alone, keep the access table at literal `worktree`, route a refused call to the legacy handler, or exhibit the raw exec grant. |
| `TestPackageA2ATaskScope` | The lead and two workers use the same client task ID. Each receives its own record. Retrying for one worker returns its original record with a single debit and mutation. | Derive the worker receipt key from the episode and task alone, or generate a new key on retry. |
| `TestPackageScopedConcurrentBudgetReplay` | Two same-episode roots keep independent write debits under concurrent calls. A replacement credential gets the used amount for the same scope. Replay success and refusal after changing the filesystem. Tampering with the scoped request ref or replacing a scope rejects the replay. A legacy worktree receipt still replays. | Charge against the plan selector/worktree, skip request-ref validation, or consult live filesystem in replay. |

### S3 — Read-only diagnostics for workers

| Test | Assertion | Mutant killed |
|---|---|---|
| `TestWorkerCheckCLIReadOnly` | Pinned Check of a unit importing a sibling and an allowlisted CLI diagnostic succeed. A controlled child and descendant cannot write to either package, a protected file, or the shared store. Private scratch creation succeeds, and an unavailable profile refuses with zero spawns. Run on supported Darwin and Linux; use a writable fixture as the control. | Put the worktree in the child's write roots, bypass the launch guard, or roll out visibility on an unverified host. |

### S4 — Checkpoint and lease authorization seam

| Test | Assertion | Mutant killed |
|---|---|---|
| `TestPackageCheckpointLeaseTargetBinding` | Fixture binding admits the package subtree, record, lock and atomic temp. It refuses sibling checkout IDs and package identities, a regex/prefix lookalike lease, unbound store, state symlink and identity retargeting. The existing generic file tool still cannot touch the external fixture. | Derive store identity from target text, broaden lease matching to the namespace, or open a production state writer without an adapter. |
| `TestPackageStateLawDrift` | Parsed state law rows agree with Go, with independently negative binding, identity and target-kind cases. | Ignore binding identity, allow source to fall through or accept the opposite target kind. |

### Enumeration and rollout

- V11 identifies the package manifest and published MCP description as
  one source. Update the three entries and their plan sources. Add scope
  and refusal detail to the descriptions and output schemas. Align
  `worldToolAccess`, host awareness and any protocol projections
  that consume those descriptions.
- Update assertions in `TestEpisodeToolEffectsMatchTheManifest`,
  `TestEpisodeStartDefaultGrantsAndAllowedTools`,
  `TestSessionNewPresetEqualsDeclaredEffects`,
  `TestSeToolsManifestPublishes`, `TestSeToolsPlansAdmittedByPlanLaw`,
  `TestSeToolsDescriptorLiveExactEight` and the relevant MCP visibility
  fixtures. The name censuses in `host/daemon/setools_e2e_test.go:51–59`
  and `cmd/ailang-worldd/cliwalk_e2e_test.go:36–45` keep their existing
  tool names and cardinalities. Amend scope expectations, including
  mapping the selector to the legacy default grants for these three
  tools. Keep the built-in preset as an ordinary worktree grant set.
- Document the explicit opt-in grant, allowed combinations, shared
  budgets and attended flow in `docs/presets.md`, alongside the session
  CLI help and relevant Quickstart section. Add the positive worker
  and negative sibling ceremony fixtures and the A2A/MCP call fixtures.
  No new tool name or adapter allowlist entry is required.
- Wire the named AILANG proof and tests into `scripts/verify_ail.sh`
  (module membership at 177–215, required identities at 340 ff.,
  se-tools test census at 844–846 and 913–918),
  `host/verifygate/module_manifest_gate_test.go` and
  `design_docs/semantic-laws.json`. Update count anchors only where the
  new module or new test rows actually increase coverage. Stage registry
  publication with the supporting daemon. An old registry's literal
  worktree descriptors cannot expose writes to a package credential.

## 7. Decision for Mark

**D-291-1 — World swarm isolation model.** A uses package grants in the
shared checkout and preserves one checkout identity. B gives every
package its own worktree and requires a separately designed dependency
and promotion workflow. Recommend **A**. Default if unanswered is **A
for design and sprint planning**, with attended activation under the
existing World process. This decision leaves the pilot's choice of
experimental arms intact.

## 8. Risks, exclusions and conflict surface

- Shared reads can see a sibling's latest source, including an incomplete
  edit sequence across calls. This is write isolation. Dependency
  snapshots and cascade belong to row 293. Per-episode serialization may
  reduce throughput, and a worker can spend its own budget on repeated
  refusals. An attended lead retaining a worktree grant can still change
  a sibling. Local processes given host write access have their own
  authority outside this broker.
- The package grammar trades initial portability for broader directory
  support. Case-insensitive APFS, dir-entry replacement and the lease
  temp footprint require live fixture verification at implementation.
  The AILANG pin, argv, package-store release and the native launch stack
  remain separate sources of capability. A launch setup that gives an
  agent independent native write access cannot claim this guarantee.
- Row 293 owns the released checkpoint verbs, store placement/config,
  swarm preset and cascade. Row 196 owns delegated minting, including
  parent authority, inheritance, transfer and revocation. Row 292 owns
  launch environment filtering. Row 145 owns the existing snapshot
  lane. Their rulings are not prerequisites for S1–S2.
- **Conflict surface.** The three published write-tool descriptors,
  plan bytes, expected scope triples, and MCP descriptions change at
  activation. New package workers get stricter symlink and path rules,
  restricted mint/launch combinations and concrete scope accounting.
  Literal worktree-grant dispatch and historical replay retain their
  existing meaning. Existing skill/history/episode visibility, default
  tool counts, legacy CLI/exec/run behavior and finish/provenance
  receipts should stay green under their existing tests. The new
  tests pin those controls beside the package-specific behavior.
