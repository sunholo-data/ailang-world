# w-package-scoped-grants — r2

**Status** — Planned, design first. Row 291, clause 3, mission iteration 487.
**Authority** — Mark, filed attended 2026-12-06. W2 and W8 from the AILANG swarm pilot.
**Base** — World `dev` at `aa6e0bde`. The external pilot source was read at AILANG `9a7e18a08`.

## 0. What r2 changes (narrow-refinement carve-out, controller-applied)

The r1 re-quorum (artifact `w-package-scoped-grants-2026-12-06T18-35-52Z`)
BLOCKED 2/2 present (claude-fable-5-2, gemini-4-carbon; oc-glm-5-3 and
oc-kimi-k3 absent, unreachable). Neither reviewer disputes option D. Both
objections land on one surface — the **path frame** between worktree-relative
tool arguments and the re-rooted child — and both carry a concrete
reviewer-authored fix. r2 applies those fixes verbatim (§3.3a, §3.4, §6 S2)
and first measures every premise they name (V31, V32, R12, R13), all four
confirming the reviewers:

| Objection (reviewer) | r2 change |
|---|---|
| Path frame unspecified; an unrewritten `packages/san/x.ail` lands at `packages/san/packages/san/x.ail` (fable, gemini) | **Measured V31: it does.** New §3.3a (fable's text verbatim, with gemini's empty-remainder refusal). |
| Textual nested-package veto bypassed by an in-root symlink or a case variant (fable catch 2, gemini catch 2) | **Measured R12, R13: both write into the nested package.** §3.3a makes the veto physical (`Lstat` walk, no-follow, V26 fold). |
| Cached handler's root identity and nested census go stale when the lead changes the tree (gemini catch 1) | §3.3a: root identity and nested census re-checked per mutation request (gemini's fix 2 verbatim). |
| `RebaseProtectedForSandbox` has no row (fable catch 3) | V32. |
| R9 inferred a swap from two invocations (fable catch 4) | R9 relabelled INFERRED; the per-request identity check is the control. |
| Leaf mkdir is not transactional (fable catch 5) | §3.4 states the ordering and the cleanup; a `TestAttendedPackageMintReuse` arm. |

## 0.1 What r1 changed (history)

The pick-time quorum (claude-fable-5-2, gemini-4-carbon) both rejected r0's
strongest single point: §3.3 built a second, broker-native file-mutation
engine in Go beside the pinned policy-tool child, with unmeasured parity
premises. r1 resolves that by measurement, not argument.

| Objection | r1 change |
|---|---|
| Re-rooting the pinned policy-tool child at the granted package directory was never listed or measured | §4 option D added and **measured with the pinned v0.64.1 binary** (V24–V25). **D is ADOPTED**: the child is the one mutation implementation; the Go engine is deleted (§3.3 rewritten). |
| `exec_protected.go:214–256` cited with no row; "where its pattern semantics agree" unmeasured | V26: exact matcher comparison; §3.3 replaces the hedge with the two-form grammar contract plus a parity test gate (S2). |
| fd-relative no-follow primitives and case-alias checks asserted with no toolchain row | Obsolete: no Go mutation code remains. V27 records the toolchain (go 1.26.6; upstream confines via `os.Root` through `internal/fileguard`). |
| No row for the frozen-core boundary vs §3.2's changes | V28. |
| Reservation persistence implies a schema with no row showing the current one | V29. |
| Unverified `verify_ail.sh` anchors and test names | V30: all anchors and names re-verified; all exist. |

Slices: S1–S2 ship the core (scope vocabulary, selector, scoped file tools
through the re-rooted child, mint, ledger, replay); S3–S4 ship later exactly
as in r0. The doc is revised in place, not split into a second doc.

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

Recommend **A, package write grants in one shared worktree**, implemented as
**option D**: re-root the pinned policy-tool child at the granted package
directory. Ship brokered file changes first. Keep dependency reads
worktree-wide. Extend the same ownership rule to checkpoint and lease
targets through a host binding that can be tested with fixtures before
AILANG ships those verbs to World.

## 2. Verification log

World line numbers are from the clean `aa6e0bde` checkout before the design
was written. In this table, **Pilot** means
`design_docs/planned/v0_63_0/m-pkg-swarm-escalation-experiment.md` in the
separate AILANG checkout. Commands for the new rows V24–V26, V30 are shown
below; V25's fixture commands and outputs are the rows themselves.

| ID | Claim measured | Observation at base |
|---|---|---|
| V01 | Base and charter | `git rev-parse --short=8 HEAD` returned `aa6e0bde`. Initial `git status --short` returned no lines. `design_docs/world-mission.md:6460` says "NEXT — design first" and "yes put it in the queue rows". |
| V02 | Queue's six tools and broader tool table | `cmd/ailang-worldd/episode.go:146–151` has the six names in the row, each with `Scope: "worktree"`. Lines 152–164 include CLI, short/long exec, search/list, and the non-worktree scopes. `packages/se-tools/transitions.json:123–132,183–192` sets write/edit access cost 0 and declared write cost 1. |
| V03 | Published and preset scope census | The manifest access-scope census returns `2 episode`, `1 history`, `2 skills`, `14 worktree`. `cmd/ailang-worldd/session_new.go:149–162` contains ten default worktree grants. `docs/presets.md:54–59` shows `Workspace.Read/worktree`, `se-tools`, and explicit `Workspace.ExecLong/worktree`. The non-worktree JSON example search there returns no matches, with a worktree match on line 57. |
| V04 | Package scope absent at the named surfaces | The bounded literal search returns no `package:` lines. The `worktree` control returns 170 matching lines with the same file set. V05–V08 measure runtime authorization directly. |
| V05 | Admission and instantiation are separate | `host/transitionreg/bind.go:59–80,86–103,130–151` uses `broker.Allows` on access, copies declared effects, and compares proposal requirements exactly. `host/broker/confined.go:87–98` checks the whole effect/scope/cost triple. `host/broker/decide.go:46–62,95–115` checks effect, exact scope equality, expiry, then budget. |
| V06 | Same gate for launch and discovery, prior scope precedent | `cmd/ailang-worldd/episode.go:626–639` also calls `broker.Allows`. `host/broker/handlers_ailang.go:428–465` allows `skills` for Discover/skill ops and otherwise demands `worktree`. `host/daemon/workspace.go:648–659` routes reads to the worktree, episode or history handler. `host/daemon/world_history.go:102–112` checks `Workspace.Read/history`. |
| V07 | Actual file-effect path boundary | `host/broker/handlers_ailang.go:439–473,496–509,641–658` checks op/fields and sends the re-encoded request to pinned `policy-tool`. In AILANG `v0.64.1` (`ede2e94b4`), `internal/fileguard/resolve.go:22–85,89–126` follows in-root links, preserves missing suffixes and rejects absolute or escaping links; every operation goes through an `os.Root` handle. `internal/policytool/fs_ops.go:195–217,222–289,292–316` checks protected paths and hard links, creates missing write parents and unlinks the final delete symlink itself. World search/list separately walks with `Lstat` and refuses symlink traversal (`host/broker/workspace_search_list.go:176–225`). |
| V08 | Root and case behavior | `host/daemon/workspace.go:743–755` requires the episode directory to resolve to itself. `host/daemon/workspace_layout.go:85–104` selects an optional module subdirectory for tools. `host/broker/handlers_ailang.go:58–82` records the mixed-case APFS finding and the pinned upstream case-fold fix. Upstream `internal/policytool/fs_ops.go:193–204` says protected names are case- and normalization-folded. |
| V09 | Check, CLI and Run differ | `host/broker/handlers_ailang.go:502–508,529–532` observes worktree changes for Check and CLI. `packages/se-tools/se_tools/cli.ail:108–149` allowlists operations and refuses `fmt` with `write`. `host/broker/handlers_ailang.go:537–553` independently checks the flag. `host/broker/handlers_ailang_run.go:46–53,163–177` includes FS in the base run capabilities. `host/broker/handlers_ailang.go:58–64` identifies the in-tree run cache. |
| V10 | Exec is a process boundary | `host/broker/exec_settings.go:92–118` emits `AllowWrite: []string{spec.Worktree, spec.Cache}` and the protected denies. `host/broker/handlers_exec.go:267–272` requires worktree Exec. `host/broker/handlers_exec_long.go:27–30,61–79` requires worktree ExecLong, charges one for start and zero for collect. `host/broker/exec_long.go:526–535,984–999` gives the child its snapshot and later records the snapshot delta and cleans up. |
| V11 | Enumeration sites from an earlier scope | The `world-history` grep finds 37 lines across the manifest/descriptions, launch table and tests, host awareness/stdio, publish tests, coordinator fixtures, daemon routing/MCP tests and usage docs. The row-273 S2 diff names `host/projection/mcp.go` as well. |
| V12 | Current agent-launch seam | `cmd/ailang-worldd/episode.go:642–671` instructs operators to launch outside the checkout, disables Codex shell/unified exec and uses Claude's empty native tool list. `cmd/ailang-worldd/episode_launch.go:533,612–614` calls `childenv.AllowedForAgent`; `host/childenv/childenv.go:144` defines it. Row 292's landed allowlist is independent of file authority. |
| V13 | Budget, provenance and replay | `host/coordinator/effectful.go:97–123` locks by episode and seeds budget from durable spend; `host/store/journal.go:1127–1164` groups by effect/scope and sums intent costs. `host/daemon/session_self.go:79–86` uses the same keys. `host/broker/broker.go:182–229,261–267,402–407,438–478` persists authority decisions and requests, debits after intent and checks replay tuples. `host/coordinator/effectful.go:448–501` re-runs the plan and seeds replay from recorded scopes. |
| V14 | Attended mint can bind multiple credentials to one tree | `cmd/ailang-worldd/session_new.go:277–291,435–460,541–564,570–596,643–679` shows reuse, the grant review prompt, mint and one-time private file output. `cmd/ailang-worldd/session.go:510–534` splits grant budget at the final colon. `host/authority/resolver.go:64–77,149–164` binds a credential to episode and grants and deliberately omits credential ID from the downstream binding. |
| V15–V18 | Pilot topology, confinement, store layout, lease footprint | As in r0: Pilot:72–75,361–367,387; `tools/pkgpar_swarm/pilot.sh:50–58,79–85,87–104,287–301`; AILANG `internal/pkg/checkpoint_store.go:102–158`; `internal/pkg/lease.go:17–33,73–88,298–336`; `internal/pkg/atomic_write.go:20–45`. |
| V19 | The pin and unreleased seam | `pins/ailang-releases.json:28–37` pins five active roles at v0.64.1. The checkpoint/lease source search at the tag finds no matches in the specified registration and store files; HEAD supplies six. The World CLI package-op search is empty, with `pkg_docs` as a positive control. |
| V20 | Scope-law precedent and binding rules | `CLAUDE.md:12–27`, `design_docs/coding-standards.md:10–45,90–103`, `design_docs/DESIGN.md:27–45,610–639` require pure law, host effects, package-first and mutation gates. `design_docs/sketches/worlddapi.ail:23–36` has the exact `isLoopbackHost` postcondition and seven rows. `host/broker/sketch_laws_test.go:19–24` loads and replays those rows. `design_docs/semantic-laws.json:12–13` binds both mirrors. `.github/workflows/ci.yml:398–410` runs the law ratchet. The targeted base tests below passed. |
| V21 | Rulings checked before opening a decision | `design_docs/world-mission.md:1052,1058,1065,1070,1096,1111,1113,6358,6460–6462` records the long lane, attended/key ceremony, standing allowance bounds, preset model, semantic-law ratchet, open messaging scope, conditional long-delta promotion, delegated-minting gate and swarm rows. Pilot:574–588 records the attended choice of World as the long-term swarm home. |
| V22 | Same-episode A2A reconciliation | `host/projection/projection.go:363–364` passes the client task ID into Dispatch. `host/coordinator/coordinator.go:136–149,294–333` keys by surface/episode/task and reconciles a committed receipt before effect binding. `host/projection/mcp.go:138,159` uses a host-generated task ID for MCP. |
| V23 | Attended issuance while serving | `cmd/ailang-worldd/session.go:161–174` takes the separate credentials writer lock and explains the pre-migration exception. `cmd/ailang-worldd/session_new.go:424–432,514–522` takes the episode lock before the prompt and opens credentials for writing after approval. |
| V24 | Where the child's root is set; can it be per request? | Three sites fix the child's root. **Selection**: `host/daemon/workspace_layout.go:85–104` (`sandboxRoot`) chooses the episode's module root `REL` from the `--workspace-module-root` / `--workspace-episode-module-root EP=REL` daemon flags, requires `EvalSymlinks(want) == want` and a real directory. **Binding**: `host/daemon/workspace.go:872–880` renders `RenderEpisodePolicy(sandbox, protected)` and passes `Root: sandbox` into `AilangToolConfig`. **Invocation**: `host/broker/handlers_ailang.go:644–658` runs `ailang policy-tool --policy <policy>` with `dir: h.root` and the minimal `childEnv()`; `host/broker/handlers_ailang_run.go:197` writes `fs_sandbox = "<root>"`. The root is chosen at handler build and cached per episode (`workspace.go:789–845`, re-keyed at :808 on `cached.root == sandbox`), **not per request** — but the cache is already keyed by root, so a per-credential handler per concrete scope is a cache-key extension, not a new mechanism. |
| V25 | Pinned v0.64.1 child re-rooted at a package directory (option D fixture) | Measured with `/Users/voightkampff/.pinned-ailang/v0.64.1/ailang policy-tool --policy <policy>` invoked exactly as World invokes it (cwd = root, minimal env, JSON on stdin), on a scratch tree under the worktree. Rows R1–R11 below. Containment, protected paths, transfer bounds, unique-match edit and hard-link refusal all come from the child. Three gaps require host vetoes: symlinked/alias root is followed (R4, R9), missing leaf root is refused (R5), nested package writes succeed (R6). |
| V26 | Matcher parity: `exec_protected.go` vs pinned child | `matchProtected` (`exec_protected.go:214–256`) and upstream `fileguard` `MatchDenyWrite` (`internal/fileguard/protect.go:87–113` at v0.64.1) use the **same fold** — NFC then the smallest SimpleFold-orbit rune (`foldProtectedKey` :224–238 vs upstream `foldKey` :153–161) — and the same two forms: a directory form `D/**` (dir or beneath) and a base-name glob at any depth. World's `parseProtectedEntry` (:50–150) **rejects at configuration time** every pattern outside that two-form grammar (interior `**`, non-`D/**` slash patterns, braces, `!`), which is upstream's only wider capability (`**` as an interior component). Equivalence over the legal grammar is therefore exact by construction; S2 adds `TestProtectedMatcherParity` running both matchers over the canonical two-form fixture set as the gate. |
| V27 | Toolchain / no-follow API | `go.mod` declares `go 1.26.6` (toolchain go1.26.6 darwin/arm64). Upstream confinement is `os.Root` (`internal/fileguard/fileguard.go`: "A Root wraps os.Root"), so no Go mutation code and no custom openat syscalls are needed anywhere in this row. |
| V28 | Frozen-core boundary | The frozen core is `tools/launchd/*` (CLAUDE.md:28; world-mission D-WORLD-DRIVER-1). Every file §3.2–§3.3 touches — `host/transitionreg/bind.go`, `host/broker/*`, `host/daemon/workspace*.go`, `host/coordinator/*`, `host/store/*`, `cmd/ailang-worldd/*`, `packages/se-tools/*` — is outside it. No frozen file changes. |
| V29 | Credentials schema and hydration site | `session_credentials(credential_id, episode_id, grants_json, expires_at, created_at, project, profile_digest)` (`host/store/credentials.go:84,575–596`); `grants_json` is an opaque JSON `[]broker.Capability` the store never interprets. Hydration is per request: `host/daemon/middleware.go:56` calls `authority.Resolver.ResolveContext`, which returns the `SessionBinding` with grants. The package reservation rides `grants_json` (a structured scope form) plus an episode-keyed reservation record in the world store, both validated at this site. |
| V31 | Path frame: worktree-relative argument sent unrewritten to the re-rooted child (r2, controller) | Policy rendered with World's own `broker.RenderEpisodePolicy(<fx>/wt/packages/san)` (a scratch `main` importing `host/broker`); child invoked as World does (cwd = root, `env -i PATH=/usr/bin:/bin`, JSON on stdin) with the pinned `/Users/voightkampff/.pinned-ailang/v0.64.1/ailang policy-tool --policy <state>/policy.toml`. `{"op":"write","path":"packages/san/x.ail"}` → accepted; `find <fx>/wt -name x.ail` → **`<fx>/wt/packages/san/packages/san/x.ail`**. A silent wrong-target write inside the grant: the host must rewrite (§3.3a). Control `ok.ail` → `<fx>/wt/packages/san/ok.ail`. |
| V32 | `RebaseProtectedForSandbox` (r2, controller) | `host/broker/exec_protected.go:261` wraps `rebaseForSandbox` (:272–288; per entry `rebaseProtected` :291 ff.). A `D/**` strictly under the root loses the root segments; `D` equal to or an ancestor of the root renders `*` (the whole sandbox is protected); `D` outside the root is dropped; base-name forms pass unchanged; segments compare under `foldProtectedKey`. Pinned by `TestProtectedRebase` (`exec_protected_test.go:247`: `under-sub`, `ancestor`, `equal`, `disjoint`, `sibling-prefix`, `case`, `basename`, …), `go test -count=1 -run Rebase ./host/broker` → `ok` at base. Its only production caller today is `host/daemon/workspace.go:804` (module-root rebasing), which is the same call option D makes with `<dir>` as the module root. |
| V30 | §6 anchors and test names | `scripts/verify_ail.sh`: module list at 177–215, `REQUIRED_VERIFIED` at 336–345, `SE_TEST_MODULES` at 844–846, `EXACT_SE_TESTS = 1048` at 913–915. All six §6 test names grep-verified: `TestEpisodeStartDefaultGrantsAndAllowedTools` (episode_test.go:377), `TestSeToolsManifestPublishes` (setools_manifest_test.go:25), `TestSeToolsPlansAdmittedByPlanLaw` (setools_package_test.go:258), `TestSeToolsDescriptorLiveExactEight` (setools_descriptor_test.go:16), plus `TestEpisodeToolEffectsMatchTheManifest` (:435), `TestSessionNewPresetEqualsDeclaredEffects` (session_new_test.go:263). |

### V25 fixture rows (pinned v0.64.1, `policy-tool --policy`, root at `packages/san`)

| Row | Request / condition | Measured result |
|---|---|---|
| R1 | sibling write `{"op":"write","path":"../san-extra.ail"}` | `ok:false` — `path ".." escapes sandbox ... mkdirat ..: path escapes from parent`. `packages/san-extra.ail` absent. |
| R2 | `../../escaped-top.ail` | `ok:false` — same escape refusal. File absent. |
| R3 | in-root symlink `link -> ../other`, write `link/escape.ail` | `ok:false` — `mkdirat link: statat link: path escapes from parent`. Sibling file absent. Traversed symlinks are refused by the syscall-level root. |
| R4 | root supplied through a symlink (`pkg-alias -> wt/packages/san`) | `ok:true` — **the child follows the symlink** and writes at the target. Host must canonical-check the root (the `sandboxRoot` `EvalSymlinks==self` rule) before building the handler. |
| R5 | missing leaf root | structured refusal `fileguard: open sandbox root ".../missing": no such file or directory`. A reserved-but-absent leaf cannot be a root; the host must create the reserved directory at grant record. |
| R6 | write `sub/new.ail` where `sub/ailang.toml` exists | `ok:true` — **nested-package write succeeds**; the child has no nested-package veto. This veto is host-side. |
| R7 | protected dir form `.github/workflows/x` under `fs_deny_write [".github/**",...]` | `ok:false` — `matches fs_deny_write ".github/**"`. |
| R8 | base-name pattern `ATTR_TEST` at worktree-rooted control | `ok:false` — base-name forms match at any depth in both matchers. |
| R9 | root swapped between resolve and spawn (alias repointed between two invocations) — **INFERRED, not a measured swap** (r2) | Each invocation roots at whatever the policy's `fs_sandbox` names at spawn; there is no host-side pre-resolution in D. The pinned `os.Root` handle removes in-process resolve/use TOCTOU (one `Open` at process start); the build-time canonical check (R4) is the remaining host control, plus the recorded root identity. |
| R10 | normal in-root write `ok.ail` | `ok:true` — control. |
| R11 | edit on a hard-linked file; write over `max_fs_transfer_bytes` | `ok:false` — `the file has more than one hard link, so another of its names may be protected`; `content exceeds the 10-byte transfer cap` (11-byte write refused, 9-byte control `ok:true`). Unique-match edit verified in source: `fs_ops.go:261–289` refuses `old_text` with count 0 or >1. |
| R12 | (r2, controller, same harness as V31) in-root symlink `alias -> sub` where `sub/ailang.toml` exists; write `alias/y.ail` | accepted; the file lands at **`packages/san/sub/y.ail`** — the child follows the in-root link into the nested package. A textual veto on `alias/…` would pass it. |
| R13 | (r2, controller, APFS case-insensitive volume) write `SUB/z.ail` with `sub/ailang.toml` present | accepted; lands at **`packages/san/sub/z.ail`**. A byte-compare veto on `sub/` would pass it; the V26 fold is required. |

**UNMEASURED** — arm E merge overhead and relative performance (pilot records
A versus D for chess only); the live daemon's feature flags; end-to-end
checkpoint workflow under World. A socket test was not run here.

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
  require the daemon's AILANG module root to equal the worktree root.
  Refuse an incompatible override at binding and report it at attended mint
  when the daemon can resolve it. This prevents two meanings of `packages/a`.
- A package grant is a strict narrowing for the corresponding **source
  mutation** effect. It conveys no checkpoint or lease authority in a store
  outside the checkout. Read is a separate grant. The literal `skills`,
  `episode` and `history` scopes keep exact matching.
- Any package grant makes that credential a package worker. One worker
  credential names one package directory. The lead may keep a separate
  worktree-write credential in the same episode. Refuse mixed package and
  worktree mutation grants, duplicate scoped grants, and process grants
  outside the worker allowlist. Worker grants are source Write/Delete,
  worktree Read, and optional existing read/discovery scopes. Validate the
  complete set at issuance and on session hydration (V29 site). Expiry
  cannot switch a credential from worker mode to legacy worktree mode.

### 3.2 Admission, selection and budget

Use the literal `worktree-file` for the *requirement* in the three updated
descriptors and their plans. It is a broker selector for a single typed
file mutation, never an issued scope. Keep the existing package and
descriptor wire schemas. Publish the three changed descriptors and their
AILANG sources together, with an attended activation on the updated daemon.

1. For access cost zero, MCP listing, A2A discovery and launcher
   preapproval call the same selector-aware `broker.Allows`. It admits a live
   grant for the requested effect and either `worktree` or the worker's
   canonical `package:<dir>`. Access to an ordinary literal `worktree`
   requirement still uses exact matching.
2. The bound invoker first checks the original declared triple. Constrain
   the selector to a single cost-one Write/Delete requirement under the
   matching cost-zero access requirement. Then bind it privately to the
   credential's concrete scope, before the existing exact `Decide`, intent
   and handler dispatch. A plan or tool payload cannot supply a concrete
   scope, change the effect or change the cost. The handler accepts only
   write/edit for Write and delete for Delete and rejects unexpected
   payload keys. Limit the selector to the three built-in file transitions
   at manifest validation and at bind. Pass the transition ID from the
   trusted registry snapshot in the in-memory bind envelope.
3. Ordinary worktree grants continue through the existing handler. The
   narrowed scope dispatches to the re-rooted child (§3.3) and can resolve
   only source paths. Reuse the existing episode lock and spend seed. The
   debit key is `(episode, effect, concrete scope)`. Sibling write budgets
   are distinct. Read spend stays shared by the episode under
   `Workspace.Read/worktree`. Renewing or replacing a worker for the same
   package keeps its accumulated spend.

A2A client task IDs are episode-wide at base (V22). With package workers,
key their A2A receipts and in-flight requests by the canonical worker scope
as well, with a host-produced scope discriminator in the existing episode
prefix. This prevents a worker from reconciling a sibling or lead receipt
by reusing its task ID. Keep same-scope retries idempotent and preserve the
legacy ID for ordinary sessions.

### 3.3 Filesystem boundary — re-rooted pinned child (option D)

The scoped mutation implementation is **the pinned policy-tool child itself,
rooted at the granted package directory**. World writes one policy per
(episode, concrete scope) into the state directory — `fs_sandbox` = the
canonical package root, `fs_deny_write` = the episode deny list plus the
exec-profile protected set rebased by the existing
`RebaseProtectedForSandbox` — and invokes `ailang policy-tool --policy`
exactly as the worktree path does (V24). The child supplies, measured in
V25: syscall-level containment (R1–R3), refusal of traversed symlinks,
transfer bounds, expected-content unique-match edit, hard-link refusal and
protected matching (R7, R8, R11). **No Go mutation code is added to World.**

The host adds only what V25 shows the child cannot decide:

- **Symlinked / swapped root** (R4, R9): the child follows whatever
  `fs_sandbox` names. On every mutation request (§3.3a; r1 said "at handler
  build") the daemon applies the `sandboxRoot`
  rule — the package root must resolve to itself, be a real directory, and
  match the identity (dev/ino pair) recorded at reservation — refusing
  otherwise. Policy bytes are host-written in the state directory, outside
  the worktree.
- **Nested package veto** (R6): the child has no notion of packages. The
  host finds `ailang.toml` below the root per mutation request with a
  no-follow `Lstat` walk of the request's components (§3.3a; r1 said a
  textual check cached per handler build, which R12 and R13 show is
  bypassable) and vetoes (a) any request whose physical path passes
  through or into a nested package boundary and (b) any
  write/edit/delete whose target basename is `ailang.toml` at depth > 0,
  so a parent worker cannot create a nested package or write through one.
  This is a check-only walk; the mutation stays in the child.
- **Missing leaf** (R5): the child cannot root at a directory that does not
  exist. Mint therefore creates the single reserved leaf directory (see
  §3.4) after approval and all validations, before the transaction commits.
  A refusal or decline creates nothing.
- **Protected-path rebasing**: `RebaseProtectedForSandbox` renders the
  operator's worktree-relative set against the package root; base-name forms
  pass through unchanged (R8). The matcher contract is the two-form grammar
  of `ParseProtectedPatterns`; the Go matcher and the child matcher are
  measured equivalent over that grammar (V26), and S2's parity test gates
  any divergence. Scope cannot override a protected path.

Reserved roots: an intermediate directory below the granted root with a real
`ailang.toml`, or a reserved package root, belongs to another package and is
refused by the veto above. R0 allows reservations for disjoint worker roots
only; a trusted operator can assign an existing nested package if the
covering package has no worker reservation. Serialize overlap validation
when recording the reservation. Retain the reserved root for the life of
the episode, including during expiry or escalation.

Handler plumbing: the episode handler cache (workspace.go:789–845) gains
the concrete scope as a cache key; dispatch selects the handler by the
credential's bound scope. A lead (worktree credential) and workers
(package credentials) in the same episode use distinct handlers; policies
are per (episode, scope).

### 3.3a Path frame and per-request preflight (r2 — reviewers' fixes, applied verbatim)

V31, R12 and R13 measure why this section is required: an unrewritten
worktree-relative path is written one level too deep, and the child follows
both an in-root link and a case variant into a nested package.

From claude-fable-5-2's proposed fix, verbatim: *"Tool arguments are
worktree-relative. Before spawning, the host requires the argument to begin
with the byte-exact canonical `<dir>/` of the bound scope. Any other path is
refused with `PackageScopeDenied` (intent recorded, cost one, zero children
spawned). The host strips that prefix and passes the package-relative
remainder to the child; a worktree-relative path is never passed to a
re-rooted child. Both the original argument and the package-relative target
are recorded for replay. Under a package scope the host Lstat-walks each
component of the remainder without following links, refuses any symlink
component, and compares components to nested-package roots under the V26
fold, so the veto is physical, not textual."*

From gemini-4-carbon's proposed fix, verbatim: *"(1) Before invoking the
re-rooted `policy-tool`, the scoped handler validates that the incoming
worktree-relative `path` is lexically beneath `<dir>/` (or refuses with
`PackageScopeDenied` before spawning the child) and strips `<dir>/` so the
child receives a package-relative path (refusing empty remainder `.` so the
package root directory itself cannot be deleted). (2) Run the root
`EvalSymlinks == self` + `dev/ino` identity check and nested-package /
reserved-subroot check per mutation request (or invalidate/re-verify against
lead mutations), walking existing path components with `Lstat` so an
in-root symlink cannot alias into a nested `ailang.toml` subtree."*

Consequences for the rest of this doc, and the only host code the frame adds:

- The prefix check, the strip and the `Lstat` walk are host-side **checks**,
  not a mutation path; the child still performs every write, edit and delete.
  This narrows §3.3's "the host adds only" list: it is now the root identity
  check, the nested-package veto, the missing-leaf creation and this frame.
- The checks run **per mutation request**, not once per cached handler build,
  so a lead that renames the package root, creates `sub/ailang.toml` or plants
  an in-root link after the worker's handler was built is seen on the next
  call. The handler cache (§3.3, `workspace.go:789–845`) keeps the policy
  file and child invocation only.
- The `Lstat` walk refuses any symlink component of the remainder. That is
  stricter than the child, which follows in-root links (R3, R12), and it is
  the measured reason the veto cannot be textual.
- Residual (kept from §8): the walk and the child are two steps, so a
  concurrent writer with host access can still race them; the lead's own
  brokered writes serialise on the episode lock (V13), and trusted host
  writers are outside this guarantee.
- The pure part — "is the canonical worktree-relative argument strictly
  beneath `<dir>/`" — is `packageSourceContains` in §5, with the prefix
  lookalike (`packages/san-extra/x`) and the bare root (`packages/san`, the
  empty remainder) as named law rows. The unrewritten-frame defect (V31) is
  NOT a law row: `packages/san/packages/san/x` is genuinely beneath
  `packages/san/`, so the law correctly answers true; what V31 guards is that
  the host passes the child the stripped remainder, which only the Go
  strip and `TestPackageScopedFileOps`'s unrewritten-path mutant can pin.

### 3.4 W8 and attended issuance

The lead proposes the directory, effect budgets and TTL using the task
brief or its recorded output. Mark reviews and issues an explicit grant on
the **existing** episode with the attended `session new` reuse path, for
example `--grant Workspace.Read=worktree:50 --grant Workspace.Write=package:packages/san:20`. Add Delete only when needed. Use a distinct private
`--out` destination for each worker. The prompt shows the episode, scope,
physical parent, missing/existing leaf, budgets and TTL. Operator approval
remains the mint authority. The credential itself conveys no mint
authority. The existing separate credentials writer lets the operator do
this while the current daemon serves (V23).

The leaf need not yet have an `ailang.toml`; its immediate parent must be
an existing safe directory. Mint reserves the path and **creates exactly
the reserved leaf directory** in the credentials transaction after
approval and full validation (R5 makes creation required for D); nothing
else is created. A first authorized write can create `ailang.toml` and
descendants below the reserved leaf. It cannot create a missing shared
parent such as `packages/`. If a symlink, file or case alias occupies the
reservation, refuse without replacing it. Record the approved parent and
leaf identity; refuse a replaced parent or root at use. A same-scope
reissue reuses the reservation. Failed mint validation or a declined
prompt changes no files or credentials.

**Leaf creation ordering (r2, answers fable catch 5; the crash-recovery sentence at the end of this paragraph is a CONTROLLER-ADDED choice beyond the reviewer's fix, flagged for the S2 planner and the next quorum).** A directory create
is not part of the credentials transaction. The order is: validate, approve,
create the empty leaf with a no-follow exclusive create under the recorded
parent identity, then commit the transaction. If the commit fails, the host
removes the leaf it just created when it is still empty and still the same
directory identity, and reports the failure; a non-empty or replaced leaf is
left in place and reported, never removed. A crash between create and commit
can leave one empty reserved-name directory and no credential; the next mint
for that scope finds an existing empty leaf with no reservation and treats it
as an existing directory, re-validated like any other. Persist the reservation and grant
together in the credentials transaction (V29 schema); hydrate at the V29
site.

R1 issues package grants through attended `session new --grant` on a reused
Git episode, with the usual persisted JSON grant shape. Refuse package
grants in launch presets, published App grants, unattended allowance draws
and pending launch requests. When a launch path cannot establish no native
workspace writes, use an MCP-only client outside the checkout.

### 3.5 Tool behavior

| Tool | Package worker | Reason |
|---|---|---|
| `ailang-write`, `ailang-edit`, `ailang-delete` | Opt in per effect with `package:<dir>`. | The target is enforced by the re-rooted child plus the host vetoes. |
| `ailang-read`, `workspace-search`, `workspace-list` | Existing `Workspace.Read@worktree`; can see sibling dependencies. | Read authority and protected read policy stay separate from package ownership. |
| `ailang-check`, `ailang-cli` | Block in S2. In S3 optionally grant their existing worktree scopes only through an enforced read-only-worktree runner, with private writable scratch. | Static check and allowlisted CLI are for diagnostics, but the existing path observes production side effects after execution. Fail closed if policy, cache, interpreter or read roots cannot be verified. |
| `ailang-run` and RunEnv/RunNet | Refuse in package credentials, including explicit worktree grants. | Program-selected FS writes and run cache do not have a single broker-visible target. A future narrowed runner must bind all writes. |
| `workspace-exec` | Refuse in package credentials. | Command allowlist and CWD are insufficient. Allow-write must be rendered from resolved per-package targets — a new process profile needing an OS denial probe. |
| `workspace-exec-start`, `workspace-exec-collect` | Refuse both, including zero-cost collect and supplied run IDs. | The long lane uses a writable whole-tree snapshot owned by episode. A future scoped lane needs package-bound owner identity and snapshot write confinement. D-WORLD-84/144 stay in force. |

Do not treat a worktree delta as a write guard. S3's read-only profile is
for the existing pinned Check/CLI children, with a deny-by-default write
fixture on supported hosts.

### 3.6 Checkpoint and lease targets

Unchanged from r0: the host owns a binding from `(episode, canonical
package dir)` to the canonical task store root, upstream checkout ID and one
validated `ns/pkg` identity; the reusable authorization rule takes an
explicit target kind (checkpoint subtree, or exact lease record/lock/temp
names); S4 proves the mapping with a fixture and no new agent-facing state
writer. `package:packages/san` does not implicitly grant any outside path.
[checked against AILANG `internal/pkg/lease.go:17–33,73–88,298–336` and
`internal/pkg/atomic_write.go:20–45`, V18]

### 3.7 Refusal, provenance and replay

Unchanged from r0: refusal envelope with additive code `PackageScopeDenied`;
an admitted call refused by the file handler has an intent, a recorded
structured result and costs one; record the plan selector, concrete
effect/scope/cost, request hash and resolved target; replay the original
plan against its archived source — the selector's presence marks the new
replay path — refusing a scope outside the selector's legal concrete forms;
replay never resolves current symlinks or consults current credentials. A
filesystem refusal remains the historical result even when a missing path
has since appeared. [V13]

## 4. Alternatives

| Option | Benefits | Costs and broken assumptions |
|---|---|---|
| **A. (r0 form) shared worktree, broker-native Go mutation engine** | Local control of every syscall. | A second file-mutation implementation parallel to the pinned child: unbounded parity surface (r0 never measured it), duplicate Darwin/Linux descriptor code, and the upstream route ignored. **Rejected by measurement and by quorum.** |
| **B. Worktree per package (pilot arm E)** | Existing grants and exec profiles, no new scope. | Each checkout gives write access to the whole copy; AILANG derives a different checkout ID per Git top level; shared dependency view and checkpoint HEADs split. Comparison cost UNMEASURED. [V10, V15, V17] |
| **C. Per-agent OS profile alone** | Closest to the pilot; one profile covers native tools and subprocesses. | The daemon-side child and exec sandbox still write the whole tree; an agent profile cannot narrow them. [V06, V07, V10, V16] |
| **D. Re-root the pinned policy-tool child at the granted package directory** | One mutation implementation; transfer bounds, unique-match edit, hard-link refusal, case-folded protections and syscall-level containment come from the pinned, released child (V25). No parity surface: scoped and worktree mutations are the same code. | The child follows symlinked/alias roots (R4, R9), cannot root at a missing leaf (R5) and has no nested-package veto (R6) — the host adds those checks plus, in r2, the §3.3a path frame (prefix check, strip, per-request no-follow walk). All are checks; none mutates. |

**Choose A implemented as D.** The upstream route: no AILANG change is
required; the three host vetoes use World domain knowledge (reservations,
package manifests) that does not belong in `sunholo-data/ailang`. Nothing
here needs a policy-tool option; if the nested-package veto ever grows
language-level semantics, it is filable upstream then.

## 5. Pure law and host responsibility

Place the law in `packages/se-tools/se_tools/package_scope.ail`. Inputs are
decoded canonical relative names, the selected effect, target kind and host
facts; the proof covers decision semantics. Contract identities as in r0
(`packageSourceContains`, `packageSourceAllowed`,
`packageEffectSelectable`, `packageStateAllowed`), each with named test
rows, Go drift test via `sketchtest.Load`/`Pick`/`Replay` per V20, and the
CI ratchet. The broker owns scope issuance, vetoes, policy rendering and
state binding; **it no longer owns any file mutation** — mutation authority
lives in the pinned child.

The contract identities, restored verbatim from r0 (`992e3945`) so the doc stands alone. r2 adds named rows to `packageSourceContains` for the path frame (§3.3a): the prefix lookalike `packages/san-extra/x` (false) and the bare root `packages/san` (false). The unrewritten frame is a Go-strip test, not a law row (§3.3a). As planned for S1 and verified on v0.64.1, `packageSourceContains` also refuses an empty remainder (`packages/san/`), which is stricter than the literal `startsWith(path, root + "/")` below and matches §3.3a.

| Law | Intended contract |
|---|---|
| `packageSourceContains(root, path)` | Given a nonempty canonical root and canonical resolved target, `result == startsWith(path, root + "/")`. Equality with the root itself returns false. Use the pinned string API and verify the slash in the law and named tests. |
| `packageSourceAllowed(contains, protected, nested, regularTarget)` | `result == (contains && !protected && !nested && regularTarget)`. The host sets the last fact for a valid operation, including an unlink of a final link entry or a valid proposed new file. |
| `packageEffectSelectable(effect, scope, canonicalPackage)` | `result == ((effect == "Workspace.Write" or effect == "Workspace.Delete") and (scope == "worktree" or canonicalPackage))`. The parser supplies `canonicalPackage` from the exact scope bytes. This predicate applies only to the selector. Ordinary scopes still use equality. |
| `packageStateAllowed(bound, sameIdentity, kind, inCheckpointTree, exactLeaseName)` | `result == (bound and sameIdentity and ((kind == "checkpoint" and inCheckpointTree) or (kind == "lease" and exactLeaseName)))`. The name fact means record, lock or valid operation-owned temp. Source is a separate kind. |

## 6. Sprint slices and gates

Each named gate has a positive arm and an independent negative assertion;
run the stated mutant, restore, run the pristine control. A socket bind
permission failure in the design sandbox is **UNINFORMATIVE UNDER SANDBOX**.

### S1 — Scope vocabulary and laws

| Test | Assertion | Mutant killed |
|---|---|---|
| `TestPackageScopeGrammar` | CLI spec and JSON accept the same canonical directory, reject aliases and wrong effects, round-trip the literal with two colons. Existing history and skills still decode. | Split at first colon or clean the grant's input spelling. |
| `TestPackageScopeLawDrift` | Parsed AILANG rows agree with the Go selector and both source laws. | Erase the slash, remove a veto, or remove the law from the binding. |
| `TestPackageScopeBindExactTriple` | Bound file selector instantiates only canonical grant scopes for the declared effect and cost. | Let selector matching run for literal `worktree` requirements or let the caller set the scope. |

### S2 — Scoped file tools via the re-rooted child, attended mint, ledger, replay

| Test | Assertion | Mutant killed |
|---|---|---|
| `TestAttendedPackageMintReuse` | Two explicit scopes to an existing episode, including one absent leaf, are issued; the leaf directory is created exactly on approval. Decline, overlap, mixed broad grant, wrong module root, unattended draw refuse. **r2 arm:** an injected commit failure after the leaf create removes the empty leaf and issues no credential; a leaf made non-empty before the cleanup is left and reported. | Create the leaf before approval, skip overlap under the lock, coerce to the preset, or skip the post-commit-failure cleanup. |
| `TestPackageScopedFileOps` | Write, edit and delete succeed in `packages/san` through the child; a sibling (`../san-extra`, symlink `link/…`), a nested package, root files, protected paths and hard-link aliases are unchanged (R1–R3, R6–R8, R11 reproduced as fixtures). Read sees the sibling. **r2 rows (V31):** `path: "packages/san/ok.ail"` writes `<wt>/packages/san/ok.ail`; `path: "ok.ail"` and `packages/san-extra/x.ail` are refused as outside `packages/san` with zero children spawned; the empty remainder (`packages/san` or `packages/san/`) is refused for delete. | Point the rendered policy's `fs_sandbox` at the worktree, drop a host veto, skip the identity check, or **pass the worktree-relative path unrewritten** (asserts `packages/san/packages/` is absent). |
| `TestPackageScopeVetoes` | Symlinked or swapped package root, non-canonical root, missing unreserved root, replaced parent: refused (R4, R9). Nested `ailang.toml` creation and writes crossing a nested boundary are refused (R6). **r2 arms (R12, R13, gemini catch 1):** a write through `alias/` with `alias -> sub` and `sub/ailang.toml`; a case-variant `SUB/x.ail` on a case-insensitive fixture; a lead that creates `sub/ailang.toml`, plants a link or renames the root **after** the worker's first successful call — each refused on the next call. | Follow a symlinked root, skip the canonical check, route a nested-boundary write to the child, make the veto textual (byte compare, no `Lstat`), or run the root/nested checks only at handler build. |
| `TestProtectedMatcherParity` | The Go matcher and the pinned child's matcher agree on the full two-form grammar fixture set (fold orbit, dir form at depth 0/1, base-name form, `.git` behavior), and `ParseProtectedPatterns` rejects out-of-grammar patterns. | Weaken one matcher's fold or form handling. |
| `TestPackageScopedBrokerSurfaces` | MCP list/call, A2A and launch preapproval expose the three file tools when both write effects are granted; a sibling write is a recorded typed refusal of cost one; a blocked process tool spawns zero children. | Change listing alone, keep the access table literal, route a refused call to the legacy handler. |
| `TestPackageA2ATaskScope` | The lead and two workers using the same client task ID each receive their own record; retries are idempotent with a single debit. | Derive the receipt key from episode+task alone. |
| `TestPackageScopedConcurrentBudgetReplay` | Two same-episode roots keep independent write debits; a replacement credential inherits the same scope's spend; replay refuses tampered request refs and live-filesystem consultation; a legacy worktree receipt still replays. | Charge against the worktree, skip request-ref validation, or consult the live filesystem. |

### S3 — Read-only diagnostics; S4 — checkpoint/lease seam

Unchanged from r0 (`TestWorkerCheckCLIReadOnly`;
`TestPackageCheckpointLeaseTargetBinding`, `TestPackageStateLawDrift`).

### Enumeration and rollout

- Update the three manifest entries and plan sources; align `worldToolAccess`,
  host awareness and protocol projections; update the six verified test names
  (all grep-verified, V30) and the name censuses in
  `host/daemon/setools_e2e_test.go:51–59` and
  `cmd/ailang-worldd/cliwalk_e2e_test.go:36–45`.
- Wire the proof and tests into `scripts/verify_ail.sh` at the verified
  anchors: module list 177–215, required identities 336–345, se-tools census
  844–846 and 913–915 (V30). Update count anchors only where coverage
  actually increases.
- Document the explicit opt-in grant in `docs/presets.md`, session CLI help
  and Quickstart.

## 7. Decision for Mark

**D-291-1 — World swarm isolation model.** A uses package grants in the
shared checkout and preserves one checkout identity. B gives every package
its own worktree. Recommend **A, implemented as D**. Default if unanswered
is **A for design and sprint planning**, with attended activation under the
existing World process.

## 8. Risks, exclusions and conflict surface

- Shared reads can see a sibling's latest source, including an incomplete
  edit sequence across calls; this is write isolation. Dependency
  snapshots and cascade belong to row 293. An attended lead retaining a
  worktree grant can still change a sibling. Local processes with
  independent host write access have their own authority outside this broker.
- The nested-package veto's check-only preflight has a residual TOCTOU
  against a worker creating a nested manifest and racing the walk; the
  basename veto on `ailang.toml` closes the creation path, and the manifest
  check runs per mutation request (§3.3a). Residual exposure is confined to
  the worker's own granted tree (its own writes), not to siblings.
- The AILANG pin, argv, package-store release and native launch stack
  remain separate sources of capability; a launch setup giving an agent
  independent native writes voids the guarantee.
- Row 293 owns released checkpoint verbs, store placement and cascade;
  row 196 delegated minting; row 292 launch environment filtering; row 145
  the snapshot lane. Their rulings are not prerequisites for S1–S2.
- **Conflict surface.** With D adopted there is exactly one file-mutation
  implementation (the pinned child); the Go matcher and the child matcher
  are pinned by `TestProtectedMatcherParity` over the two-form grammar.
  Descriptor, plan-byte and MCP-description changes at activation are gated
  by the existing manifest and census tests.

## 9. Quorum log

| Round | Doc | Artifact | Seats present | Verdict | Surface each objection named |
|---|---|---|---|---|---|
| r0 | `992e3945` (codex:gpt-6.2-sol) | `w-package-scoped-grants-2026-12-06T18-26-12Z` | claude-fable-5-2, gemini-4-carbon (oc-glm-5-3, oc-kimi-k3 absent: unreachable) | BLOCKED 2/2 | both: a second Go mutation engine beside the pinned child, re-rooting never weighed; unverified anchors |
| r1 | `02180716` (pi:openrouter/z-ai/glm-5.3) | `w-package-scoped-grants-2026-12-06T18-35-52Z` | same two; same two absent | BLOCKED 2/2 | both: the path frame of option D (prefix strip, physical nested veto, per-request checks); fable also the leaf mkdir ordering and an inferred R9 |
| r2 | this revision (controller, narrow-refinement carve-out) | none — the carve-out routes to planning after the one re-quorum | — | — | applies both reviewers' `proposed_fix` text verbatim (§3.3a) after measuring V31, V32, R12, R13; neither objection disputes option D |

The authors' vendor sat out every round (`--author codex:gpt-6.2-sol`, so the
OpenAI seat was benched). The r1 co-author's seat (oc-glm-5-3) was absent on
the Ollama weekly limit in both rounds, so no reviewer judged its own text.

**Post-r2 judge (sonnet evaluator, iteration 487): PASS 84, 0 blocking.** It reproduced V31, R12 and
R13 on its own fixture and confirmed V32's anchors. Its non-blocking fixes are applied in this
revision: §3.3, §4 (option D) and §8 no longer describe a textual or build-time-cached veto; §3.3a
and §5 no longer claim the unrewritten frame is a `packageSourceContains` row (it is beneath the
root, so the law is true there; only the Go strip catches V31); the §3.4 crash-recovery sentence is
marked controller-added.
