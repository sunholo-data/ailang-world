# `w-agent-world-context-and-messages`: Agent World Context (S1) and the Messages Question (deferred)

**Status:** Planned (r2, 2026-12-03, iteration 479; r2 = the r1 quorum's verbatim fixes under the ratified narrow-refinement carve-out, §0.1)
**Filed:** 2026-11-26 from dogfooding interactive episode `world-agy-interactive-2611261006` (r0, PR #684, commit `91d1cabf`; provenance kept)
**Charter row:** 273 (`grep -n '^273\.' design_docs/world-mission.md` → line 6436); goal D-WORLD-94 ("all of Mark's agent work through World")
**Sibling (landed, must agree):** [`w-skill-grants.md`](w-skill-grants.md) r2, row 272 S1 merged at `64fdd314` (PR #810)
**Applies to:** all confined harnesses (`agy`, `claude`, `codex`)
**Base measured:** `36ade49b` (V01). §13 is the Verification Log: every sentence claiming the
codebase, the CLI or the rig does X today cites a V-row with the command and the observed output.
A negative grep is paired with a positive control in the same row (S6).

---

## 0. r0 objections → r1 answers

The pick-time quorum blocked r0 3 of 3 plus the controller (§14). Each objection, answered:

| Who | r0 objection | r1 answer |
|---|---|---|
| oc-glm-5-3 | Every premise asserted, none verified | §1 measures 14 premises (V01–V32). Three were FALSE and are designed around: `episode-files.json` is not a diff (P3, V07), `why` takes no file/row/PR target (P5, V16), skills cannot mint grants (P7, V04). |
| oc-glm-5-3 | "Planned" doc says Phase 0 "landed alongside" | Phase 0 is PR #684 / `91d1cabf`. Each item is checked against the diff (V02, §2). It is history, not a phase of this doc. |
| oc-glm-5-3 | `ailang-feedback` "already declares" an `Agent.Messages` grant | Removed. Landed row 272 code REFUSES any skill whose frontmatter claims `world_grants` (V04), so no skill can carry a grant. r1 never asks a skill to mint authority. Any grant comes from the session or preset, as in row 272. |
| oc-glm-5-3 | Identity format inconsistent (`episode:<id>` vs `world:<id>`) | S1 tools take **no episode argument**. The handler is built per episode, so identity is structural, not a string (§3.2, V14, V15). Messaging identity is deferred (§11.1), with the measured fact that the CLI's `--from` is self-asserted (V22). |
| oc-glm-5-3 | Double ledger; `world.db` shaped for message ops? | World Go has no message-store integration (V24, negative + control). Phase 3 is deferred to its own doc (§11.1), so S1 records nothing about messages. |
| oc-glm-5-3 | `workspace-search` default and backward compatibility | Already landed: `regex` defaults to `false` (literal), RE2 when `true`, and a 0-match hint ships (V03). r0 §3.3 is dropped. Nothing about search changes. |
| oc-kimi-k3 | Could a `workspace-exec` allowlist entry replace the new tools? | Measured no, for both phases (§4). The exec sandbox denies reads of the operator HOME and the state dir and allows no network (V18). Every live preset's repo, and so the git object store behind the worktree's `.git` pointer, lies under HOME (V19, V20). Budgets and TTL live in the state dir. The message store is remote (V22). |
| oc-kimi-k3 | `episode-files.json` / `why` reuse is unverified | Both measured. `episode-files.json` reports ledger file activity (reads, writes, produced), not a diff against a base (V07). `why` walks one ledger item (index, ref or invocation id) to its provenance (V16). S1 reuses what does fit: `runWorktreeGit`, `gitEnv` and the filter refusal (V08), the episode start and finish records (V09, V10), and the seedGrants budget law (V12). |
| oc-kimi-k3 | `metadata.world_grants` schema from PR #683 | There is no such schema. The landed code treats the key as an EXCLUSION marker (V04). Row 272's §11.1 defers grant-bearing skills behind a pin contract, and this doc does not depend on them. |
| claude-fable-5-2 | No conflict-surface analysis | §4 compares every overlapping route (exec allowlist, `/surface` routes, `GET /v1/episodes/{ep}/report`, `why`, row 272 skills, `ailang messages`, the operator boundary line), and §9 lists files and collision risk. |
| claude-fable-5-2 | New effect plus seven MCP tools on the broker, with no route-to-extension argument | S1 adds **no new effect name**: two tools under the existing `Workspace.Read` with a new scope, `episode`, the row-272 pattern (V14, row 272 W22/W23). They are two descriptor rows in the `se-tools` package. Kernel `world/`: zero lines (§5). `Agent.Messages` is not designed here (§11.1). |
| claude-fable-5-2 | CLI quirks, timeouts, failure modes, wildcard `*` scope, injection and exfiltration ignored | S1: every store or git call is bounded and has a typed refusal (§3.5, T1–T9). Messaging: the threat surface is enumerated as the input to a product decision (§11.1, D-row text), with measured facts. A send to 11 inboxes DISPATCHES a cloud agent on another repo (V23), `--github` / `--type bug` create GitHub issues (V22), `ack --all` spans every inbox by default (V22). |
| controller | (1) contradicts landed row 272 code | Same as glm row 3: no skill grants anywhere (V04). |
| controller | (2) no Verification Log | §13. |
| controller | (3) regex already exists | Dropped (V03). |
| controller | (4) Phase 2 writes fleet-wide state with no threat model | Deferred to its own doc, behind a proposed decision row (§11.1). Whether a confined episode may write to the shared store is a product question, so r1 does not answer it. |
| controller | (5) no tests, mutations, Z3 placement or `.ail`/Go split | §7 (named tests, hostile fixtures, mutation table M1–M15), §3.4 (laws, checked on v0.64.1: 10/10 contracts VERIFIED, V26), §5 (split). |
| controller | (6) phases not sprint-sized | §10: S1 is two read tools, the size of row 272 S1 (V29). S2 (`world-history`) is a separate sprint with its own premise gate. Messages get a separate doc. |


### 0.1 r1 objections → r2 answers (narrow-refinement carve-out)

The r1 re-quorum blocked 3 of 3 (§14). No reviewer disputed the direction, and each objection
carried a concrete `proposed_fix`, so r2 applies those fixes verbatim (controller-applied, no new
design choices) and measures the premises they named (V33, V34).

| Who | r1 objection | r2 fix (reviewer's own) |
|---|---|---|
| codex:gpt-6.2-astra | A never-staged untracked file appears as added in the list, but `git diff <base> -- <path>` returns a successful empty patch | A patch request for such a file returns a typed `UntrackedPatchUnavailable` refusal, documented in §3.1. V33c records the list output and the patch command's exit status and byte count (rc 0, 0 bytes). `TestWorkspaceDiffUntrackedPathIsExplicit` fails if the handler returns an empty success (M17). |
| gemini-4-carbon | The coordinator-to-handler wire contract (`op`/args decoding, refusal envelope) is asserted by analogy | V33a/V33b inspect `skill_read.ail`, one full `transitions.json` entry and `handlers_ailang.go`'s request and refusal shapes; §3.3 now pins the exact `op`/args/refusal contract. A path absent from both base and worktree returns `PathNotInBaseOrWorktreeRefusal` (`TestWorkspaceDiffMissingPathRefuses`, M18). §3.5 separates the 10 s store-read sub-context from `workspace-diff`'s single 30 s outer context. |
| oc-glm-5-3 | The 40-hex base shape is unmeasured (sha256 repos would make `workspace-diff` dead); no unknown-op refusal at the new router | V34: the base comes from `git rev-parse --verify refs/heads/<base>^{commit}` (full hash), 20 of 20 start records carry a 40-character base, and 13 of 13 live preset repos report `sha1`, so the 40-only law stands (the reviewer's conditional 64-hex disjunction does not fire). `TestEpisodeContextRefusesUnknownOp` plus M16 cover the router boundary. |

---

## 1. Premises: measured, not asserted

| # | r0 premise | Measured answer at `36ade49b` |
|---|---|---|
| P1 | Phase 0 landed alongside the doc | TRUE as PR #684 / `91d1cabf`, 5 files, +85/−8 (V02): `workspace-exec` lists commands on a missing or unknown command; the agy spill-file `read_file` allow, in both gate copies; agy MCP settle 0.5 s → 1.2 s; `worldUsageTips` appended to the codex and agy rules. Also in it, though r0 did not list them: the `ask_question` gate allow and the regex 0-match hint. |
| P2 | `git status` / `git diff` are excluded from `workspace-exec` | Wrongly framed. There is no git exclusion list: exec runs only the operator profile's declared commands (V18, V21). Adding a git command would not work as-is. The sandbox denies reads of HOME, the state dir and the workspace root, and allows no network (V18). The worktree's `.git` is a pointer into the main repo (V19), and all 10 live presets' repos are under HOME (V20). Whether git under srt with a `.git` pointer works with a `read_roots` entry is UNMEASURED and not needed (§4.1). |
| P3 | `/surface`'s `episode-files.json` has reusable diff logic | **FALSE.** It is a ledger projection: reads, writes and produced files from committed invocation intents, with no git and no base SHA (V07). The diff machinery that does exist is the broker's git-status snapshot (`worktree_delta.go`, V08), and S1 reuses its runner, environment and filter refusal. |
| P4 | `ailang-worldd` already indexes episode, merge and decision history | PARTLY. Three facts were measured. (a) A per-episode report route (`GET /v1/episodes/{ep}/report`) covers calls, effects and budgets minted, used and left (V11). (b) Start and finish records exist (V09, V10). (c) The `/surface` follow index keys branes `row-NNN` from branch names and carries merges with PR numbers and `landed_files`. It holds steps, files and decisions only when built with a rig (V17). The surface index has no Human.Approve field (V32, negative + control). |
| P5 | `world-history` can ride `ailang-worldd why` | **FALSE as stated.** `why` targets are an entry index, `head`, `sha256:<ref>` or an `a2a:/mcp:/rest:` invocation id (V16). A file, row or PR lookup would need a new index walk, so S2 is its own sprint (§10). |
| P6 | Confined episodes cannot see their own budgets, TTL or diff vs base | TRUE for World tools: none of the 14 served tools reports them (V05, V06 negative + control). The data exists host-side: grants and expiry per session (V13), spend per episode (V12), and base branch and SHA in the start record (V09). |
| P7 | `w-skill-grants` lets a skill declare `metadata.world_grants` | **FALSE.** `skills_read.go` refuses any SKILL.md whose frontmatter matches `^\s*world_grants\s*:` (V04). |
| P8 | `workspace-search` lacks regex | FALSE: it landed (V03). |
| P9 | `ailang messages list|read|send|ack` exists | TRUE on the pinned CLI (V22). It also has `forward`, `reply` (GitHub), `ack --all`, `send --github`, `--type` and `--inputs-file` (cloud task inputs). |
| P10 | The message store can stamp `from_agent` | The CLI's `--from <agent>` is free text, default `cli` (V22). Identity is self-asserted at the store boundary, so no stamp is unforgeable unless something else owns the store write. That question is deferred (§11.1). |
| P11 | A broker handler knows its calling episode | Not by request: `EffectRequest` is `{Effect, Scope, Cost, Now}` (V15). By construction, yes: the daemon builds a per-episode registry, `registry(episodeID)` (V14). S1 relies on construction. |
| P12 | Budget left is computable without a new law | TRUE: the coordinator's `seedGrants` computes `max(budget − spent, 0)` per (effect, scope) from `EffectSpend(episode)` (V12). S1 twins this law in `.ail` (§3.4). |
| P13 | A new scope gates new tools without a new effect | TRUE: row 272's W22/W23 (scopes compare by exact string, vocabulary open) and the landed `Ailang.Discover/skills` pattern (V05, V14). |
| P14 | Messages would be a bounded, local side channel | **FALSE.** The store is the plane's shared registry. 11 inboxes DISPATCH an agent task on another repo, 8 file for a human, 8 do nothing (V23). |

---

## 2. Phase 0 (PR #684), for the record

Landed 2026-11-26 in `91d1cabf` (V02). Not part of any sprint here. Items, each checked
against the diff:

1. Both agy gate copies admit `read_file` only for paths matching
   `*/.gemini/antigravity-cli/brain/*/.system_generated/steps/*/output.txt`, with `..` refused
   first.
2. Both also admit `ask_question` / `AskQuestion` (UI-only).
3. The agy session-start settle wait went from 0.5 s to 1.2 s, in both copies.
4. `handlers_exec.go`: a missing `command` and an unknown command now list the profile's
   commands.
5. `worldUsageTips` is appended to the codex `AGENTS.md` and agy rules. `worldToolMap` stays
   byte-intact.
6. `workspace_search_list.go`: a 0-match literal search with regex metacharacters returns a
   `hint` naming `regex: true`.

---

## 3. S1 mechanism: two read tools about the calling episode

### 3.1 Tools and gate

Two rows appended to `packages/se-tools/transitions.json` (the row-228/row-272 route, V05):

- `episode-status`: **no arguments**. Returns the calling episode's own facts:
  - start record fields: started_at, branch, base `{branch, sha}`, agent, model, ttl_s,
    declared check names;
  - live sessions: created_at, expires_at, `seconds_left`, and per grant
    `{effect, scope, budget, spent, left}`;
  - the finish record, if any: outcome, commit, PR, finished_at.
- `workspace-diff`: optional `path` and `max_chars` (1000..200000, default 40000).
  - Without `path`: the changes between the episode's recorded base commit and the worktree,
    as `[{path, status: A|M|D, untracked}]`, plus `total`, `truncated` and `basis`. The list
    is capped at 256.
  - With `path`: that one path's unified diff against the base. Over `max_chars` it refuses;
    it never truncates (the ailang-read law).
  - With `path` naming an **untracked** file (listed by
    `git ls-files --others --exclude-standard -z -- <path>`): a typed `UntrackedPatchUnavailable`
    refusal. `git diff <sha> -- <path>` exits 0 with an empty patch for such a file (V33c), so
    an empty success would be a silent lie. The agent reads the file with `ailang-read`.
  - With `path` absent from both `<sha>` and the worktree: `PathNotInBaseOrWorktreeRefusal`,
    never empty stdout (V33c: rc 0, 0 bytes for an absent path).

Both declare one gate:

```json
"access":           {"effect": "Workspace.Read", "scope": "episode", "cost": 0},
"declaredEffects": [{"effect": "Workspace.Read", "scope": "episode", "cost": 1}]
```

**Gate choice.** The tools read the calling episode's own state: its worktree against its own
base, and its own start, session and finish records. That is a read, so `Workspace.Read`, but
under a **distinct scope, `episode`**. Scopes match by exact string (row 272 W22), so no
existing `Workspace.Read/worktree` grant, preset or standing allowance reaches these tools.
A session gains them only from a preset or `--grant` carrying `Workspace.Read/episode`, and
changed preset bytes force the D5/D7 attended re-approval (row 272 W10).

There is no new effect name, which keeps r0's kernel-surface objection answered as it was for
row 272. `Ailang.Discover` was rejected: its scopes name corpora (`worktree` docs, `skills`),
not the agent's own state.

**Default grant sets: unchanged in S1.** Adding `Workspace.Read/episode` to `preset create
--se-tools` or `sePresetGrants` would change every new preset's bytes. That is a one-line
follow-up for Mark (§11.3), not an S1 change.

### 3.2 Identity by construction (no forgeable argument)

`EffectRequest` carries no episode or session (V15). The daemon builds each episode's registry
as `registry(episodeID)` (V14). S1 binds a per-episode handler that captures `episodeID` at
construction:

- `episode-status` refuses ANY argument key (`argKeyAllowed` is constant false, §3.4).
- `workspace-diff` admits only `path` and `max_chars`.

So no input can name another episode, base or repo. The base SHA comes from the start record
(V09), never from the agent.

### 3.3 Placement of the handler (daemon, not broker)

The registry maps an effect name to one handler, and `Workspace.Read` is already bound to the
AILANG tool handler (V14). S1 registers a **scope router** for `Workspace.Read` in
`host/daemon/workspace.go`:

- `worktree` goes to the existing AILANG handler, unchanged;
- `episode` goes to the new `episodeContextHandler`;
- any other scope gets a typed refusal.

The AILANG handler's own scope gate (`handlers_ailang.go:429`) is untouched, as a second line.

**Wire contract (V33a, V33b), pinned rather than assumed.** `EffectRequest` carries no tool
name (V15); the AILANG handler learns the operation from the payload. Each transition's `.ail`
emits a `world/effect-plan/v1` whose effect `payload` is a JSON object carrying `op`
(`skill_read.ail:159`, `:203`). `Execute` decodes it with `decodePayloadObject`, refuses a key
that case-folds onto a reserved key, checks `op` against the effect's op allowlist (`opsFor`),
then checks that op and scope match (`handlers_ailang.go:428-470`). Refusals are
`AilangToolRefusalError{Effect, Op, Why}` (`:391-402`). `episodeContextHandler` reuses exactly
this contract: payload `op` is `episode_status` or `workspace_diff`, an allowlist holding only
those two, and the same refusal type. A `Workspace.Read/episode` request whose payload names any
other op (for example `ailang-read`'s) gets a typed refusal and never the status payload (M16).

The new handler lives in `host/daemon/episode_context.go`. The daemon owns the store and
credentials handles; this is the `episode_report.go` "why not a package" answer (V11). It
reads three things:

- `readEpisodeStart` and `readEpisodeFinish` (V10);
- `ListEpisodeSessions` on a read-only credentials open, the same open `readEpisodeStart`
  uses (V10, V13);
- `Store.EffectSpend(episode)` (V12).

The git half is a new exported `broker.WorktreeDiff(ctx, root, baseSHA, path, caps)` in
`host/broker/worktree_diff.go`. It reuses `runWorktreeGit` (`runBounded`, 30 s timeout),
`gitEnv` (no system or global config, `GIT_OPTIONAL_LOCKS=0`, no terminal prompt) and the
`configuredGitFilters` refusal (V08). Exact argv:

- list: `git diff --no-ext-diff --no-textconv --no-renames --no-color --name-status -z <sha> --`
  plus `git ls-files --others --exclude-standard -z` for untracked (gitignored stays out of
  scope, as in `worktree_delta`'s basis);
- patch: `git diff --no-ext-diff --no-textconv --no-renames --no-color -U3 <sha> -- <path>`.

### 3.4 Laws (`.ail`, contracted, checked on the pinned binary)

The pure decisions are package `.ail` per S3, in two modules:
`packages/se-tools/se_tools/episode_status.ail` and `workspace_diff.ail`. Each carries the
capsule (shaped like `skill_read.ail`) plus the laws below, keyed into `REQUIRED_VERIFIED` by
name. Each law has a Go twin pinned by a drift test that **parses** the source (the
skills_law_drift pattern).

A sketch of exactly these laws was checked with `~/.pinned-ailang/v0.64.1/ailang`
`check` / `verify` / `test`: 4/4 and 6/6 contracts VERIFIED, inline tests all pass (V26).

- `episode_status.ail`
  - `budgetLeft(budget, spent)`:
    `requires {budget >= 0, spent >= 0, both <= 1e12}`;
    `ensures {result >= 0 && result <= budget && (spent >= budget || result == budget - spent)}`.
    Twins `seedGrants` (V12).
  - `grantLive(now, expiresAt)`: `ensures {result == (now >= 0 && now < expiresAt)}`.
    Twins the broker's `capabilityLive` (V12).
  - `secondsLeft(now, expiresAt)`: bounded `requires`;
    `ensures {result >= 0 && (now >= expiresAt || result == expiresAt - now) && (now < expiresAt || result == 0)}`.
  - `argKeyAllowed(k)`: `ensures {result == false}`.
- `workspace_diff.ail`
  - `noDotDotSegment` and `pathOk`: the SE_CORE predicates, copied per module as every
    se-tools module does.
  - `argKeyAllowed(k)`: `== (k == "path" || k == "max_chars")`.
  - `baseShaShapeOk(s)`: `== (strLength(s) == 40 && not startsWith(s, "-"))`. The hex
    alphabet is checked at the Go boundary and pinned by inline tests, since a regex is not
    Z3-encodable. Measured (V34): the recorded base is `git rev-parse --verify
    refs/heads/<base>^{commit}` (`preset.go:478`, a full hash), 20 of 20 start records carry a
    40-character base, and 13 of 13 live preset repos report object format `sha1`. If a sha256
    repo ever appears, the law becomes `(strLength(s) == 40 || strLength(s) == 64) && not
    startsWith(s, "-")`, which stays Z3-decidable.
  - `changeCountOk(n)`: `== (n >= 0 && n <= 256)`, which is `WorktreeDeltaMaxChanges`, V08.
  - `maxCharsOk(n)`: `== (n >= 1000 && n <= 200000)`, the shared read-cap law.

Effects, I/O, store reads and git stay Go (S2). No `world/` module changes.

### 3.5 Bounds, ordering and failure semantics

- **One context per call.** Every call runs under the coordinator's handler budget.
  `episode-status` adds a 10 s store-read sub-context. `workspace-diff` runs under a single
  30 s outer context shared across both git invocations (`git diff` and `git ls-files`), each
  also under `runWorktreeGit`'s own cap. `EffectSpend` and `ListEpisodeSessions` require a deadline (V12,
  V13), and git uses `runWorktreeGit`'s 30 s cap (V08). A timeout or store error returns a
  typed three-part refusal (`EpisodeContextUnavailable`), never an empty success.
- **Ordering.** Sessions are ordered by `created_at, credential_id`, the store's own order
  (V13). Grants keep their minted order. Changes are sorted bytewise by path, and untracked
  files merge into the same order.
- **Truncation is explicit.** Over 256 changes, the first 256 are listed with
  `truncated: true` and `total`, the `worktree_delta` convention (V08).
- **No base record.** An episode minted without `episode start` has no start record (V10).
  `workspace-diff` then refuses `NoEpisodeBaseRefusal`. It never guesses HEAD or a branch
  name. `episode-status` returns `start: null` with a note.
- **Bad base.** A recorded base failing `baseShaShapeOk` or the hex check gets a named
  refusal, and git is never called.
- **Filters.** If the repo configures any `filter.*`, the call refuses with
  `WorktreeFilterRefused` (V08).
- **Ledger.** Each call charges one unit of the session's `Workspace.Read/episode` grant. Its
  output is committed like every se-tools call, so the ledger records what the agent was
  shown.

---

## 4. Conflict surface: existing routes, and why each does or does not suffice

| Existing route | Overlap | Decision |
|---|---|---|
| `workspace-exec` + a `git` profile command (kimi) | Would give raw `git diff` | **Insufficient.** (1) The sandbox denies reads of HOME, where all 10 live repos are and so the object store behind the `.git` pointer (V18–V20). A `read_roots` entry for the repo's `.git` may not be a HOME ancestor, but is otherwise allowed (V18), so an operator *can* add one. That exposes every branch's objects, other worktrees' indexes and the repo config, and needs a per-repo profile edit. (2) It cannot show budgets, TTL or the finish state: the state dir is denied (V18). (3) It needs no World change, so it remains an operator option. This doc neither forbids nor depends on it. |
| `GET /v1/episodes/{ep}/report` (row 198) | Budgets minted, used and left, calls, refusals | **Reused for semantics, not served as-is.** It is an unauthenticated operator read that takes any episode id (V11). Exposing it to an agent would allow cross-episode reads. Its budgets come from exercised effect records only (V11), so an unexercised grant would not show. S1 reads sessions and spend directly (V12, V13) and reports only its own episode. |
| `/surface/episode-files.json` | Ledger file activity | Not a diff (V07). Keep it as the operator's view. A later S2 might show it to the agent too. Out of S1. |
| `ailang-worldd why` | Provenance of one ledger item | Different question (V16). S1 outputs are committed, so `why` can explain any S1 call afterwards. |
| `/surface` follow index | Merges, PRs, row branes, landed files | S2's source (§10). It holds several repos and needs a repo-scoping premise first. |
| Row 272 `skill-list` / `skill-read` | Same delivery pattern | Mirrored: distinct scope, opt-in grant, `.ail` laws plus drift, both agy gates, `worldToolAccess`. Skills never mint grants, and S1 relies on none. |
| `ailang messages` CLI / store | Phase 3 | Deferred (§11.1). An exec allowlist cannot reach it: no network, HOME config denied (V18, V22). |
| Operator boundary line (`worldBoundary`) | "Say so; the operator mints it" | Unchanged. S1 helps the agent say *precisely* what it is out of. |

---

## 5. Placement: why host Go, why package laws, why zero kernel

- **Store and git reads are host Go** (S2: effects at the boundary). The handler is in
  `host/daemon`, which owns the store and credentials handles, the `episode_report.go`
  precedent (V11). The git runner stays in `host/broker` beside `worktree_delta.go`, to share
  its unexported runner and environment (V08). No new Go package.
- **Decisions are package `.ail`** (S3): budget, liveness, TTL, argument keys, base shape and
  caps, in two `se_tools` modules (§3.4). They are gated by name in `verify_ail.sh` and
  drift-tested from Go.
  - "Where is its `.ail` law?" For every S1 law: in those two modules.
  - The two Go twins (`budgetLeft` against `seedGrants`, `grantLive` against
    `capabilityLive`) are pinned by the S1 drift test. `seedGrants` and `capabilityLive`
    themselves are unchanged.
  - The se-tools laws are not in `design_docs/semantic-laws.json` (0 `se_tools` matches,
    V30). They follow the row-272 route (REQUIRED_VERIFIED by name), and S1 does not open a
    second inventory.
- **Tool descriptors are package data**: two `transitions.json` rows, published by the
  existing attended `world-publish transitions --store --manifest` verb.
- **Kernel (`world/`): zero lines.** No new effect name, no preset schema change, no
  self-mod surface. The new pieces are host wiring: a scope router, one handler and one git
  helper.

---

## 6. Threat model (S1)

| # | Threat | Mechanism / disposition |
|---|---|---|
| T1 | Reading another episode's state | No episode argument exists (§3.2). The handler is constructed per `episodeID` (V14). A hostile fixture with two episodes in one store proves no cross-read (M3). |
| T2 | Command execution through git config or attributes (`diff.<drv>.command`, textconv, external diff, clean filters, fsmonitor) | `--no-ext-diff --no-textconv`; `gitEnv` drops system and global config; `core.fsmonitor=false`; any `filter.*` refuses (V08). The agent cannot plant attributes or config: `.gitattributes` and `.gitmodules` are protected names, write-denied (V32), and the exec sandbox write-denies `.git`, `.git/config` and `.git/hooks` (V18). The residual is the operator's own repo config, which the flags above neutralise. Hostile fixtures carry a marker-writing driver and textconv in the fixture repo's config plus a filter (M5, M6). |
| T3 | Flag or ref injection via the base or path | The base is a 40-hex record value (measured, V34), never input (`baseShaShapeOk` plus a hex check). Paths go through `pathOk` and `filepath.IsLocal`, after `--` (M7, M8). |
| T4 | Leaking host secrets in output | Allowlisted output fields only. Never emitted: repo path, remote URL (it may carry a token), task path, check argv/cwd, `credential_id` (a hash of the bearer token, V13), allowance id (M9). |
| T5 | Reading outside the worktree | The diff compares base objects with worktree paths. The base content is the repo's committed content at the base, which was checked out into the worktree at start. Untracked listing excludes gitignored. A symlink is diffed as its link text, git's behaviour, never followed. Residual: deleted-file content at the base becomes visible. It is committed repo content and already ledgered. Accepted, named. |
| T6 | Resource exhaustion | 256-change cap, `max_chars` cap with refusal, git 30 s and 96 MiB output bounds, 10 s store deadline. Each call charges one grant unit against an operator-set budget. |
| T7 | Silent empty success on failure | Every failure is a typed refusal: store timeout, missing base, filter, bad base (M10, M11), an unknown op under scope `episode` (M16), an untracked path's patch (M17), a path absent from base and worktree (M18). |
| T8 | Scope honesty (existing allowances widened) | New scope `episode`. No existing grant carries it (V05), so presets and allowances reach nothing new (M12). |
| T9 | Prompt injection via diff content | The agent sees its own worktree's bytes, already readable by `ailang-read`, and committed base content. Same trust class. Nothing in S1 executes or stages output. |

---

## 7. Acceptance: named tests, hostile fixtures, mutation table

All gates are fixture-only (S6). There is no attended step, no live daemon and no real repo:
`t.TempDir()` git repos, the row-228/272 fixture-daemon pattern and the existing gate-execution
fixture.

**Named tests**

- `host/broker`, run with `go test ./host/broker/ -run 'TestWorktreeDiff' -count=1`:
  - `TestWorktreeDiffListsAddedModifiedDeletedAndUntracked`
  - `TestWorktreeDiffRefusesConfiguredFilter`
  - `TestWorktreeDiffRunsNoExternalDiffOrTextconv`: the hostile driver and textconv write a
    marker file, and the marker must be absent.
  - `TestWorktreeDiffRefusesBadBase` (`dev`, `--output=/tmp/x`, 39 hex, uppercase)
  - `TestWorktreeDiffRefusesTraversalPaths` (`../x`, `/etc/hosts`, `-p`, empty)
  - `TestWorktreeDiffCapsAndFlagsTruncation`: 257 changes give 256 listed,
    `truncated:true`, `total:257`.
  - `TestWorktreeDiffPatchOverCapRefuses`
- `host/daemon`, run with `go test ./host/daemon/ -run 'TestEpisodeContext|TestEpisodeStatus|TestWorkspaceDiff' -count=1` (the three r2 tests below match this pattern):
  - `TestEpisodeStatusReportsOnlyItsOwnEpisode`: two episodes, two sessions each; A's output
    never names B's grants, sessions or base.
  - `TestEpisodeStatusRefusesAnyArgument`
  - `TestEpisodeStatusBudgetMatchesSeedGrants`: spend fixtures; `left` equals what
    `seedGrants` would seed.
  - `TestEpisodeStatusOmitsHostPathsAndCredentials`: the fixture's remote URL carries
    `https://tok@`, plus a repo path and credential id; none of these bytes appear in the
    output.
  - `TestEpisodeStatusStoreTimeoutIsTypedRefusal`
  - `TestWorkspaceDiffRefusesWithoutStartRecord`
  - `TestWorkspaceDiffUsesRecordedBaseNotInput`
  - `TestWorkspaceDiffUntrackedPathIsExplicit`: a nonempty file absent from both the base and
    the index; request the patch for the exact path the list returned; the test fails if the
    handler returns an empty success, and passes only on `UntrackedPatchUnavailable`.
  - `TestWorkspaceDiffMissingPathRefuses`: a path absent from base and worktree gets
    `PathNotInBaseOrWorktreeRefusal`.
  - `TestEpisodeContextRefusesUnknownOp`: a `Workspace.Read/episode` request whose payload
    names `ailang-read`'s op gets a typed refusal and never the status payload.
  - `TestWorkspaceReadRouterDispatchesByScope`: `worktree` reaches the AILANG handler,
    `episode` the context handler, and `other` gets a typed refusal.
  - `TestEpisodeContextToolsAbsentUnderWorktreeReadOnly`: a session holding only
    `Workspace.Read/worktree` sees neither tool in `tools/list` and is refused on direct
    invoke.
  - `TestEpisodeContextToolsEndToEnd`: fixture registry, one round trip per tool.
  - `TestEpisodeContextLawDrift`: parses both `.ail` modules and binds §3.4's names and Go
    twins.
- `cmd/ailang-worldd`, run with `go test ./cmd/ailang-worldd/ -run 'TestAgyGatesAdmitEpisodeContextTools|TestEpisodeToolEffectsMatchTheManifest' -count=1`:
  - both staged agy gates allow the two names and deny an unlisted control;
  - the existing manifest-mirror test goes RED on any `worldToolAccess` divergence, which
    covers claude's `--allowedTools`.
- Whole repo: `./scripts/verify_ail.sh` (Leg-1 membership and REQUIRED keys for the two new
  modules) and `python3 scripts/floor/test_arms.py` (the extension set gains exactly these
  two).

**Harness coverage**

| Harness | How the tools reach it |
|---|---|
| claude | `worldToolAccess` → `--allowedTools` |
| codex | MCP `tools/list`, plus one `worldToolMap` line in `AGENTS.md` |
| agy | both gate allowlists |

This is the same three-mirror set as row 272 (V28).

**Mutation table**

| # | Branch (§) | Mutation | Killing test |
|---|---|---|---|
| M1 | budget law (§3.4) | `left = budget` (spend ignored) | `TestEpisodeStatusBudgetMatchesSeedGrants` |
| M2 | liveness (§3.4) | `<=` for `<` in `grantLive` | drift test + `TestEpisodeStatusBudgetMatchesSeedGrants` expiry row |
| M3 | identity (§3.2/T1) | handler reads sessions without the episode filter | `TestEpisodeStatusReportsOnlyItsOwnEpisode` |
| M4 | no-args (§3.2) | `argKeyAllowed` admits `episode` | `TestEpisodeStatusRefusesAnyArgument` |
| M5 | ext diff (T2) | drop `--no-ext-diff` / `--no-textconv` | `TestWorktreeDiffRunsNoExternalDiffOrTextconv` |
| M6 | filter refusal (T2) | skip `configuredGitFilters` | `TestWorktreeDiffRefusesConfiguredFilter` |
| M7 | base shape (T3) | accept any non-empty base | `TestWorktreeDiffRefusesBadBase` |
| M8 | path law (T3) | `pathOk` always true, or `--` dropped | `TestWorktreeDiffRefusesTraversalPaths` |
| M9 | output allowlist (T4) | marshal the whole `EpisodeStart` | `TestEpisodeStatusOmitsHostPathsAndCredentials` |
| M10 | typed failure (T7) | store timeout returns `ok:true` with empty sessions | `TestEpisodeStatusStoreTimeoutIsTypedRefusal` |
| M11 | no-base refusal (§3.5) | fall back to `HEAD` | `TestWorkspaceDiffRefusesWithoutStartRecord` |
| M12 | scope gate (§3.1/T8) | descriptors or mirror declare `worktree` | `TestEpisodeContextToolsAbsentUnderWorktreeReadOnly` + `TestEpisodeToolEffectsMatchTheManifest` |
| M13 | router (§3.3) | unknown scope falls through to the AILANG handler | `TestWorkspaceReadRouterDispatchesByScope` |
| M14 | caps (§3.5) | truncate silently (no `truncated`/`total`), or patch truncates instead of refusing | `TestWorktreeDiffCapsAndFlagsTruncation`, `TestWorktreeDiffPatchOverCapRefuses` |
| M15 | agy admission (§7) | omit a name from one gate copy | `TestAgyGatesAdmitEpisodeContextTools` |
| M16 | op allowlist (§3.3/T7) | `episodeContextHandler` dispatches without an op allowlist | `TestEpisodeContextRefusesUnknownOp` |
| M17 | untracked patch (§3.1/T7) | patch for an untracked path returns `ok:true` with an empty diff | `TestWorkspaceDiffUntrackedPathIsExplicit` |
| M18 | absent path (§3.1/T7) | patch for a path in neither base nor worktree returns an empty success | `TestWorkspaceDiffMissingPathRefuses` |

---

## 8. What S1 guarantees (and does not)

**Guaranteed:** a confined episode holding `Workspace.Read/episode` can read four things about
itself and nothing more:

- its own base, branch and TTL;
- live per-grant budget left, computed by the same law the coordinator enforces;
- its finish state;
- its changes against its recorded base.

It reads nothing about any other episode, and is told by typed refusal when an answer is
unavailable.

**Not claimed:** World history across episodes (S2), messages (§11.1), and any change to what
sessions get by default (§11.3).

---

## 9. Files and collision surface (S1)

Row 272 S1, the template, landed as 37 non-doc files, +1927/−100, of which tests were +906
(V29). S1 is the same shape. Estimate: ≈1,500–2,000 changed lines including tests.

| File | Change | Collision |
|---|---|---|
| `packages/se-tools/transitions.json` | +2 descriptor rows | any se-tools row |
| `packages/se-tools/se_tools/episode_status.ail`, `workspace_diff.ail` | new capsules + laws (§3.4) | none |
| `host/broker/worktree_diff.go` (+`_test.go`) | exported `WorktreeDiff` over the existing runner (V08) | row 184 file neighbour, read-only reuse |
| `host/daemon/episode_context.go` (+`_test.go`, `episode_context_law_drift_test.go`) | handler + router | none |
| `host/daemon/workspace.go` | `registry(episodeID)` binds the router for `Workspace.Read` (~+20) | **high**: every workspace-tools row |
| `host/daemon/daemon.go` | pass store and credentials path to `workspaceTools` | medium |
| `cmd/ailang-worldd/episode.go` | `worldToolAccess` +2 rows, scope `episode` | drift-pinned |
| `cmd/ailang-worldd/mcp_stdio.go`, `hosts_awareness.go` | both agy gate allowlists +2; one `worldToolMap` line | **high**: row 272 touched both |
| `cmd/ailang-worldd/{episode_test,mcp_stdio_test,cliwalk_e2e_test,quickstart_se_test}.go` | expected tool strings, gate execution, census | medium |
| `host/coordinator/setools_{descriptor,package}_test.go`, `host/daemon/setools_{descriptor,e2e}_test.go`, `cmd/world-publish/setools_manifest_test.go` | census +2 | medium |
| `host/verifygate/module_manifest_gate_test.go` | pristine-control count +2 | **high** |
| `scripts/verify_ail.sh` | `LEG1_MODULES` +2, `REQUIRED_VERIFIED` +2, `SE_TEST_MODULES` + counts (V28) | **high** |
| `scripts/floor/test_arms.py`, `scripts/trial/testdata/launch_vectors.json` | extension set +2; allowedTools vectors | medium |
| `docs/QUICKSTART.md` | S7 rows: grant line + one call each | low |

---

## 10. Sprint split

**S1, one sprint, independently landable, fixture-only gates.** Covers §3 and §9, in this
order:

1. `.ail` modules, `transitions.json` rows and verify-gate manifests, until
   `./scripts/verify_ail.sh` is green.
2. `worktree_diff.go`, the handler and the router, until the §7 `go test -run` lines are
   green.
3. Harness mirrors, floor arms, the verifygate marker and QUICKSTART, until
   `go build ./... && go test ./...` is green.

Post-merge land path, outside S1's gates and standard: the attended `world-publish transitions`
republish plus a daemon restart. No S1 gate needs an attended step.

**S2, `world-history`, a separate sprint with its own premise gate before planning.**

- **Input:** exactly one of `path`, `row` (`row-NNN`), `pr` (int) or `episode`.
- **Output:** at most 20 states, newest first. Each carries PR, branch, title, merge time and
  the matching `landed_files` paths. Decisions are included only when the index has rig facts
  (V17).
- **Scope:** `Workspace.Read/history`, a distinct opt-in scope. fable is right that this reads
  beyond the workspace: other episodes' merged work.
- **Source:** the daemon's follow index (V17). With no follow index configured it refuses
  `NoHistoryIndexRefusal`.
- **Premises S2 must measure first (UNMEASURED today):**
  - (a) how a follow-index repo qualifier maps to the episode's start `repo`, so that output
    is filtered to the episode's own repo and never shows other configured repos;
  - (b) whether rig `Decision.Text` can carry content that should not reach an agent;
  - (c) the index's per-request read cost at `MaxStates` 5000.

---

## 11. Deferred

### 11.1 Phase 3: messages, behind a product decision (its own doc)

**Why it is not designed here.** It is a widening of authority onto shared fleet state, and
whether a confined episode may do that at all is Mark's question. Measured:

- The store is the plane's shared registry. A send to any of 11 inboxes **creates an agent
  task on another repo** (`design-doc-creator`, `ailang-core`, `sprint-executor`, …). Eight
  inboxes file for a human, and eight accept and drop (V23).
- `send --github` and `--type bug|feature` open GitHub issues, which is outward, Mark's
  approval class. `--inputs-file` carries cloud-task inputs (V22).
- `--from` is self-asserted free text, so identity is forgeable at the CLI (V22).
- `ack --all` spans every inbox by default (V22).
- The exec route cannot reach the store: no network, HOME config denied (V18).
- World Go has no messages code today (V24).
- Quirks carried from the controller and the `ailang-messages-send-flags` record, not
  re-executed here because doing so would write to the shared store:
  - the body is positional, and an unknown flag becomes the body with exit 0;
  - the `read` id form depends on the store;
  - `--type` lands in `category`.

  The help text confirms `send <inbox> <msg>` is positional and that `--payload` is the flag
  alternative (V22, V25).

**Whatever is chosen, the later doc must specify:**

- **Inboxes:** named inboxes only, no `*`. Never a DISPATCHES inbox without a separate
  decision.
- **Identity:** the sender is stamped by the World host, from the per-episode handler (§3.2's
  construction), never taken from input.
- **Ledger order:** the ledger row is written *before* the store call.
- **Bounds and failure:** a per-call timeout with a typed refusal, and per-inbox budgets.
- **Inbound bodies:** treated as untrusted data (prompt injection), wrapped and marked.
- **Outbound bodies:** an exfiltration channel. Size-capped, ledgered with a digest, and
  never auto-populated: the CLI's code envelope auto-reads git-modified paths (V22), so it
  needs `--no-envelope`.
- **Ack:** only messages addressed to the episode. Never `--all`.
- **Store calls:** through a library or a fixed argv. Never a free-text flag passthrough.

**Proposed decision row** (text for the attended ledger; id = the next free `D-WORLD-NNN` at
filing, 142 at `36ade49b`, V30. Re-check across sessions):

> **Row 273 Phase 3: may a confined World episode touch the shared `ailang messages` store?**
> Measured at `36ade49b`: the store is fleet-wide; 11 inboxes dispatch a cloud agent task on
> another repo; `--github`/`--type bug` open GitHub issues; `--from` is self-asserted.
>
> - **A:** read-and-draft only. A preset may grant read of *named* inboxes. The episode may
>   *draft* outbound messages, which World records on the episode and shows on `/surface`.
>   Mark, or a Human.Approve decision packet, sends them. No confined write to the store.
> - **B:** mediated send to named non-dispatching inboxes. Per-inbox preset grants, inbox
>   class TRIAGE or NOTHING only, World-stamped sender `world:<episode>`, ledger before send,
>   per-inbox budget, ack limited to the episode's own correlation.
> - **C:** no messaging inside World. Confined episodes coordinate only through World's own
>   records (reports, finish, approvals); messaging stays an operator activity.
>
> **Recommendation: A.** It delivers r0's coordination need, reading replies and proposing
> sends, without letting an agent dispatch agents or publish. Moving from A to B is additive
> later.
>
> **Default while unanswered: C.** Nothing is built, and authority is not widened on silence.

### 11.2 S2 premises

These are §10's (a)–(c). S2 is not planned until they are measured.

### 11.3 Default grant sets

Whether `preset create --se-tools` and `sePresetGrants` should carry `Workspace.Read/episode`
(budget, e.g., 500) is a small follow-up after S1 lands. It changes new presets' bytes only, and
existing allowances stay pinned (row 272 W10). Default if not raised: opt-in only.

---

## 12. Out of scope

- **`workspace-search` changes:** landed (V03).
- **Phase 0 items:** landed (V02).
- **Skill-minted grants:** refused by landed code (V04); row 272 §11.1 owns any future
  design.

---

## 13. Verification Log

Run in the slot worktree at `36ade49b`, from the repo root unless stated. Outputs are trimmed to
the inspected signals, and commands can be rerun verbatim. No git write, no build, no daemon, no
harness launch, nothing sent to the message store. `B` = `host/broker`, `D` = `host/daemon`,
`F` = `cmd/ailang-worldd`.

- **V01 base.**
  - Cmd: `git log -1 --format='%H %s'`.
  - Observed: `36ade49b9190784efd587450e8be23e02013c939 Merge pull request #811 …`. The
    session-start status was clean.
- **V02 Phase 0 = PR #684.**
  - Cmd: `git show --stat 91d1cabf`; `git show 91d1cabf -- cmd host`.
  - Observed: "feat(broker,hosts): file agent world-context/messages design and fix UX paper
    cuts (#684)". 5 files, +85/−8: `hosts_awareness.go` (+`worldUsageTips` const, appended to
    `codex/AGENTS.md` and agy rules), `mcp_stdio.go`, `handlers_exec.go` (+5/−1),
    `workspace_search_list.go` (+2), and the r0 doc.
  - Both gate copies gain the `read_file)` arm for
    `*/.gemini/antigravity-cli/brain/*/.system_generated/steps/*/output.txt`, after a `..`
    case, and `|ask_question|AskQuestion` in the allow list.
  - `sleep 0.5` → `sleep 1.2`.
  - Exec: `"command is required; profile %q commands: %s"` and `"… (available: %s)"`.
- **V03 search regex landed.**
  - Cmd: `grep -n 'parseOptionalBool\|regexp.Compile\|useRegex\|hint' B/workspace_search_list.go`;
    `sed -n 110,122p` and `300,334p` of the same file; a python read of the `regex` property
    in `transitions.json`.
  - Observed: `:110 func parseOptionalBool`, which returns `false` when the key is absent
    (`:112-114`); `:302 useRegex …"regex"`; `:324-332` QuoteMeta unless regex, then
    `regexp.Compile`; `:511-512` the 0-match hint.
  - Schema: `"False (default) for fixed string; true for Go RE2 regex"`.
- **V04 skills cannot claim grants (row 272 landed).**
  - Cmd: `grep -n 'world_grants\|grantsClaim\|GrantsClaim' B/skills_read.go`.
  - Observed: `:30 skillGrantRefusal = "SKILL.md frontmatter claims world_grants"`;
    `:45 regexp.MustCompile(^\s*world_grants\s*:)`; `:226 skillGrantsClaimFree`;
    `:251 if !skillGrantsClaimFree(line)`.
- **V05 tool census.**
  - Cmd: a python parse of `packages/se-tools/transitions.json`.
  - Observed: 14 ids. `ailang-read/write/edit/delete/check/run`, `builtins-search`,
    `examples-search`, `ailang-cli`, `workspace-exec/search/list` are all scope `worktree`.
    `skill-list/read` are `Ailang.Discover/skills`. No scope `episode` or `history`.
- **V06 no context tools today (negative + control).**
  - Cmd: `grep -rn 'episode-status\|workspace-diff\|world-history' --include='*.go' --include='*.json' host cmd packages | grep -v _test`;
    control `grep -rln 'workspace-search' --include='*.go' host cmd | grep -v _test`.
  - Observed: the first prints nothing. The control prints `B/workspace_search_list.go`,
    `B/read_cap.go`.
- **V07 `episode-files.json` is ledger activity, not a diff.**
  - Cmd: `grep -n 'episode-files' D/daemon.go`; `sed -n 1,60p;78,235p D/surface_episode_files.go`.
  - Observed: route `daemon.go:1180`, schema `world/surface-episode-files/v1`.
  - Fields `Reads/Writes/Produced []surfaceFileUse{path, op, count, firstEntry}`.
  - `buildEpisodeFileActivity` (`:151`) pages `InvocationIntents` per surface for committed
    outcomes and feeds `newReportBuilder` with `filesOnly`.
  - There is no git call and no base SHA anywhere in the file.
- **V08 the git machinery S1 reuses.**
  - Cmd: `sed -n 1,120p;260,300p B/worktree_delta.go`; `grep -n '^func ' B/worktree_delta.go`.
  - Observed: header — row 184, `git status --porcelain=v1 -z --untracked-files=all
    --ignored=no` plus sha256; gitignored out of scope.
  - `:41 WorktreeDeltaMaxChanges = 256`; `worktreeGitTimeout = 30 * time.Second`;
    `worktreeGitMaxOutput = 96 << 20`.
  - `gitEnv` `:274-277` = `PATH=/usr/bin:/bin`, `LC_ALL=C`, `GIT_CONFIG_NOSYSTEM=1`,
    `GIT_CONFIG_GLOBAL=/dev/null`, `GIT_OPTIONAL_LOCKS=0`, `GIT_TERMINAL_PROMPT=0`.
  - `runWorktreeGit` `:279-289` runs `-c core.fsmonitor=false -c core.quotePath=false` via
    `runBounded`.
  - `:292 WorktreeFilterRefused = "filter configured; snapshot refused"`;
    `:297 configuredGitFilters`.
  - Used by exec (`handlers_exec.go:340,409`).
- **V09 start record carries base and TTL.**
  - Cmd: `grep -n 'type EpisodeStart struct' -A20 host/store/episode_starts.go`;
    `grep -n 'Base: store.StartBase' F/episode_preset.go`.
  - Observed: `EpisodeStart` `:20-39` has `Branch`, `Base StartBase`, `Agent`, `Model`,
    `Checks []StartCheck`, `TTLS`, `Remote StartRemote`, `Task`, `Allowance`.
  - `StartBase` `:60-63` is `{Branch, SHA}`. `StartCheck` `:69-74` has
    `Name/Argv/Cwd/TimeoutS`.
  - Written at `episode_preset.go:303` (`SHA: p.BaseSHA`).
- **V10 start and finish reads.**
  - Cmd: `grep -n 'func (d \*Daemon) readEpisodeStart\|readEpisodeFinish' -A8 D/episode_start.go D/episode_finish.go`;
    `grep -n 'type EpisodeFinish struct' -A16 D/episode_finish.go`.
  - Observed: `readEpisodeStart` `episode_start.go:13`. It returns `nil, nil` when
    `credentialsPath == ""` (`:14-15`) or the store is absent (`:18-19`), via
    `OpenCredentialsReadOnly`.
  - `readEpisodeFinish` `episode_finish.go:74` reads a registry head.
  - `EpisodeFinish` `:26-42` has `Commit`, `PR`, `Outcome`, `FinishedAt`, `Checks`, …
- **V11 the operator report route.**
  - Cmd: `sed -n 1,40p;744,800p D/episode_report.go`; `sed -n 121,128p D/episode_report.go`;
    `grep -n 'episodes/{episode}/report' D/daemon.go`.
  - Observed: `daemon.go:1159 GET /v1/episodes/{episode}/report`.
  - The header says it reads journal intents, then records, then broker effect records, with
    an "episode-scoped" scan, and gives its S3 answer: "an AILANG package cannot reach the
    store".
  - `ReportBudget{Effect, Scope, Minted, Used, Left}`.
  - The handler comment `:744-746` calls it "unauthenticated under residual R1".
  - It takes any `{episode}` path value.
- **V12 the budget and liveness laws.**
  - Cmd: `grep -n 'func (c \*Coordinator) seedGrants' -A12 host/coordinator/effectful.go`;
    `sed -n 1138,1150p host/store/journal.go`;
    `grep -n 'func capabilityLive' B/decide.go`; `grep -n 'type Capability struct' -A5 B/decide.go`.
  - Observed: `effectful.go:112-124` reads `spend := EffectSpend(ctx, episodeID)`, then
    `Budget = max(Budget-spent, 0)` per `EffectKey{Effect, Scope}`.
  - `EffectSpend` `journal.go:1138` calls `requireDeadline(ctx)` and scans the `effect:<ep>:`
    key range.
  - `decide.go:112 capabilityLive … now >= 0 && now < c.ExpiresAt`.
  - `Capability{Effect, Scope, ExpiresAt, Budget}` `:15-20`.
- **V13 sessions per episode.**
  - Cmd: `sed -n 110,126p;626,660p host/store/credentials.go`;
    `sed -n 120,145p host/authority/resolver.go`.
  - Observed: `SessionRow{CredentialID, EpisodeID, GrantsJSON, ExpiresAt, CreatedAt, Project, ProfileDigest}`.
  - `ListEpisodeSessions` `:635` calls `requireDeadline`, takes the complete set, and orders
    `ORDER BY created_at, credential_id`.
  - `resolver.go:140 credentialID := hashHexToken(token)`: the id is a hash of the bearer
    token.
- **V14 per-episode registry and scope gate.**
  - Cmd: `sed -n 66,90p;590,640p D/workspace.go`; `sed -n 428,470p B/handlers_ailang.go`;
    `grep -n 'SkillScope *=' B/*.go`.
  - Observed: `ailangToolEffects` `:73-77` (nine names, incl. `Workspace.Read`).
  - `registry(episodeID)` `:606-627` builds `reg[name] = h` per episode plus
    `reg[Workspace.Exec]`.
  - The comment `:68` says "R8 refuses a plan whose declared effects lack a handler".
  - `handlers_ailang.go:429` refuses scope ≠ `worktree`, except `Ailang.Discover/skills`.
  - `:462-465` match op and scope. `skills_read.go:19 SkillScope = "skills"`.
- **V15 requests carry no identity.**
  - Cmd: `sed -n 24,29p B/decide.go`; `grep -n 'type Handler interface' -A2 B/broker.go`.
  - Observed: `EffectRequest{Effect, Scope, Cost, Now}`;
    `Execute(context.Context, EffectRequest, []byte)`.
- **V16 `why` targets.**
  - Cmd: `sed -n 1,14p;293,315p host/why/why.go`; `grep -rn 'why.Run(' --include='*.go' host cmd | grep -v _test`.
  - Observed: "walks a result, an object, an invocation id or an entry back to its whole
    provenance chain".
  - `ParseTarget` accepts `head`, `a2a:/mcp:/rest:<id>`, `sha256:<ref>` or an index. Anything
    else errors with `"%q is not an entry index, head, sha256:<ref>, a2a:/mcp:/rest:<id>, or -"`.
  - Callers: `D/surface_verb_why.go:133`, `F/why_cli.go:141`.
- **V17 the follow index.**
  - Cmd: `sed -n 30,110p;185,215p host/surface/surface.go`;
    `grep -n 'type Decision struct\|type FileChanges struct' -A6 host/surface/episodes.go`.
  - Observed: `MaxStates = 5000`.
  - `Index{Branes, States, Steps, Files, Reads, Decisions, LandedFiles}`, where the episode
    facts are "present only when the index was built with a rig".
  - `Brane.Key "row-189"`; `BraneOf` parses `rows?([0-9]+)` from branch names.
  - `State{ID, Kind, At, PR, Brane, Base, Merge, Branch}`.
  - `Decision{Step, Actor, Kind, Text, At}`.
- **V18 the exec sandbox.**
  - Cmd: `sed -n 58,125p B/exec_settings.go`; `sed -n 677,712p B/exec_startup.go`.
  - Observed: `execDenyNames` = `.git/hooks`, `.git/config`, `.git` plus the episode denies,
    all write-denied (`:98-101`).
  - `DenyRead: {OperatorHome, StateDir, WorkspaceRoot}`;
    `AllowRead: {Worktree, Cache, read_roots…}`.
  - `:118 Network … AllowedDomains: []string{}`.
  - `CheckExecReadRoots` refuses an entry equal to or an ancestor of HOME, the state dir or
    the workspace root, or one inside the state dir or workspace root.
- **V19 worktrees are `git worktree add`.**
  - Cmd: `sed -n 60,90p host/worktree/worktree.go`; `sed -n 62,69p B/exec_settings.go`.
  - Observed: `Add` runs `git -C repo worktree add [-b branch|--detach] dir`. The
    exec_settings comment: "With a .git pointer file both are skipped".
- **V20 live repos under HOME.**
  - Cmd: a loop over `~/.ailang-world/presets/*.json` printing only the preset file name and
    whether `repo` starts with the operator home.
  - Observed: 10 presets, all `True`. No paths printed.
- **V21 profile command shape (test data).**
  - Cmd: `grep -o '"argv": *\[[^]]*\]' F/testdata/profile-init/ailang-world.commands.json`.
  - Observed: `["go","test","-count=1"]`, `["go","vet"]`, `["gofmt","-l"]`. Commands are
    declared argv; there is no exclusion list. This is test data, cited only for the schema
    shape.
- **V22 `ailang messages` CLI (pinned).**
  - Cmd: `~/.pinned-ailang/v0.64.1/ailang messages --help` (help only).
  - Observed: subcommands `list`, `search`, `dedupe`, `triage`, `activity`, `inboxes`,
    `ack <id>`, `unack`, `send <inbox> <msg>`, `reply`, `read <id>`, `forward`, `watch`,
    `cleanup`, `import-github`, `github-sync`.
  - Send flags: `--payload`, `--title`, `--inputs-file <f> JSON array of cloud task inputs`,
    `--from <agent> Sender name (default: cli)`, `--correlation`, `--envelope-code`
    ("auto-populated from git modified files" when omitted and an embedder is configured),
    `--no-envelope`, `--github`, `--type <type> … bug/feature imply --github`.
  - Ack: `--all Acknowledge all unread messages (every inbox by default)`.
  - "Flags can appear before or after positional arguments."
  - The 3 GB observatory warning lines on stderr were ignored.
- **V23 what a send does.**
  - Cmd: `perl -e 'alarm 30; exec @ARGV' ~/.pinned-ailang/v0.64.1/ailang messages inboxes`
    (read-only), saved under `/tmp/world-iter479-designer/`; then `grep -c` per class.
  - Observed: rc 0.
  - 11 `DISPATCHES` lines, e.g. `design-doc-creator` ("creates a task for design-doc-creator
    on sunholo-data/ailang"), `ailang-core`, `sprint-planner`, `sprint-executor`,
    `pkg:sunholo/ailang_parse`.
  - 8 `TRIAGE` lines, among them `mission-world` and `user`. 8 `! NOTHING`.
  - Registry: the plane's `config.yaml`.
- **V24 World has no messages code (negative + control).**
  - Cmd: `grep -rln '"messages", "send"\|messages send\|AILANG_STORAGE_MESSAGING' --include='*.go' host cmd | grep -v _test`;
    `grep -rn 'Agent.Messages' --include='*.go' --include='*.json' host cmd packages`;
    control `grep -rln 'Human.Approve' --include='*.go' host cmd | grep -v _test | head -2`.
  - Observed: both print nothing. The control prints `host/coordinator/decisionpacket.go`,
    `host/coordinator/effectful.go`.
- **V25 carried, not re-measured.**
  - Unknown-flag-becomes-body with exit 0, the store-dependent `read` id, and `--type` →
    `category` come from the controller brief and the `ailang-messages-send-flags` record.
  - Re-executing them would write to the shared store, so they were not run. They are used
    only in deferred §11.1. V22 independently shows the positional body and `--type` as
    "Message category".
- **V26 `.ail` law sketch on the pinned binary.**
  - Cmd, in `/tmp/world-iter479-designer/sketch`: `~/.pinned-ailang/v0.64.1/ailang {check,verify,test} se_tools/episode_status.ail`
    and the same for `se_tools/workspace_diff.ail`.
  - Observed: check `✓ No errors found!` ×2.
  - verify: `budgetLeft`, `grantLive`, `secondsLeft`, `argKeyAllowed` VERIFIED (4/4);
    `argKeyAllowed`, `baseShaShapeOk`, `changeCountOk`, `maxCharsOk`, `noDotDotSegment`,
    `pathOk` VERIFIED (6/6), on Z3 4.16.0.
  - test: 25 tests, 21 passed, 0 failed, 4 skipped. The skips are the auto-generated
    `budgetLeft_property_{1,2}` and `secondsLeft_property_{1,2}` for the two
    `requires`-guarded functions, per `test --json`. The second file: 31 passed, 0 failed.
- **V27 r0 quorum artifact.**
  - Cmd: a python read of
    `~/.ailang/state/mission-quorum-world/w-agent-world-context-and-messages-2026-12-03T13-18-55Z.json`.
  - Observed: `iso_ts 2026-12-03T13:18:55Z`; reviewers `oc-glm-5-3` (reject, $0.0274),
    `oc-kimi-k3` (reject, $0.0321), `claude-fable-5-2@claude-p` (reject, $0);
    `synthesis.verdict "blocked"`; `absent_reviewers []`; `total_cost_usd 0.0595174`.
- **V28 harness mirrors and gates.**
  - Cmd: `grep -n` over `F/episode.go`, `F/mcp_stdio.go`, `F/hosts_awareness.go`,
    `scripts/verify_ail.sh`, `scripts/floor/test_arms.py`.
  - Observed: `worldToolAccess` `episode.go:142`, with skill rows `:158-159`.
  - Gate allowlists `mcp_stdio.go:416` and `hosts_awareness.go:245`, both incl.
    `skill-list|skill-read`. `worldToolMap` skills line `hosts_awareness.go:14`.
  - `verify_ail.sh:204-205` (LEG1), `:422-423` (REQUIRED_VERIFIED), `:834`
    (SE_TEST_MODULES), `:863-865` (test counts). `test_arms.py:72,79`.
- **V29 row 272 S1 size.**
  - Cmd: `git diff --numstat 64fdd314^1 64fdd314 | awk '$3 !~ /^design_docs\// …'` and the
    test-file filter.
  - Observed: `37 files +1927 -100`; tests `+906`.
- **V30 inventory and decision ids.**
  - Cmd: a python read of `design_docs/semantic-laws.json` keys and `ratchet.scope`;
    `grep -c 'se_tools' design_docs/semantic-laws.json`;
    `grep -o 'D-WORLD-[0-9]\+' design_docs/world-mission.md | sort -t- -k3 -n | uniq | tail -1`.
  - Observed: keys `schema`, `note`, `bindings`, `unbound`, `go_only`, `sources`, `ratchet`.
  - The ratchet scope is `host/approval`, `host/coordinator`, five `host/broker` law files,
    `host/store/operator_*` and `journal.go`. It does not include `host/daemon` or
    `worktree_*.go`.
  - `se_tools` count: 0. Highest id: `D-WORLD-141`.
- **V31 worldBoundary text.**
  - Cmd: `sed -n 8,20p F/hosts_awareness.go`.
  - Observed: `worldBoundary = "Out of budget or need a new grant? Say so; the operator mints
    it. Don't try to work around World."`
- **V32 protected git names; no approvals in the surface index (negative + control).**
  - Cmd: `sed -n 58,65p B/handlers_ailang.go`; `grep -rn 'Approve' host/surface/*.go | grep -v _test`;
    control `grep -c 'LandedFiles' host/surface/surface.go`.
  - Observed: `episodeDenyDirs = {.github, .pi, .claude, .ailang}` and
    `episodeDenyFiles = {.gitmodules, .gitattributes}`, described as "the git metadata files a
    worktree does not protect by itself". The Approve grep prints nothing; the control prints
    `2`.

- **V33 handler wire contract and git patch behaviour (r2, controller, at `36ade49b`).**
  - (a) Cmd: `sed -n 391,402p;428,470p host/broker/handlers_ailang.go`.
    Observed: `AilangToolRefusalError{Effect, Op, Why}`; `Execute(ctx, req EffectRequest,
    payload []byte)` refuses scope ≠ `worktree` except `Ailang.Discover/skills`, decodes the
    payload with `decodePayloadObject`, refuses a key that case-folds onto a policy-tool key,
    reads `op` as a string, refuses `op` outside `opsFor(req.Effect)` ("not in this effect's op
    allowlist"), and refuses when op and scope do not match.
  - (b) Cmd: `grep -n '"op"' packages/se-tools/se_tools/skill_read.ail`;
    `jq '.[] | select(.id=="skill-read")' packages/se-tools/transitions.json`.
    Observed: `:159` builds `[kv("op", js("skill_read")), kv("name", js(name))]`; `:203` pins
    `{"plan":"world/effect-plan/v1","effects":[{"id":"e1","effect":"Ailang.Discover","scope":"skills","cost":1,"payload":{"op":"skill_read","name":"example"}}],…}`.
    The descriptor's keys are `access, declaredEffects, description, id, inputSchema,
    outputSchema, title, transitionFnFile`; `inputSchema` has `additionalProperties: false`.
  - (c) Cmd: in a `mktemp -d` repo with one empty base commit, create `newfile.txt` (never
    staged), then run `git ls-files --others --exclude-standard -z` and
    `git diff --no-ext-diff --no-textconv --no-renames --no-color -U3 <base> -- newfile.txt`,
    and the same diff for `nosuch.txt`; control: a committed change to a tracked file.
    Observed: the list prints `newfile.txt`; untracked patch **rc=0, 0 bytes**; absent path
    **rc=0, 0 bytes**; control 120 bytes.
- **V34 recorded base shape (r2, controller).**
  - Cmd: `grep -n 'BaseSHA' cmd/ailang-worldd/preset.go cmd/ailang-worldd/episode_preset.go`;
    `sqlite3 -readonly ~/.ailang/world/credentials.db "select length(json_extract(start_json,'$.base.sha')), count(*) from episode_starts group by 1"`;
    a loop over `~/.ailang-world/presets/*.json` running `git -C <repo> rev-parse
    --show-object-format` (read-only), printing only counts.
  - Observed: `preset.go:478` `r.BaseSHA, err = query("rev-parse", "--verify",
    "refs/heads/"+p.Base+"^{commit}")` (no `--short`), written at `episode_preset.go:303`;
    start records `40|20` (20 of 20 are 40 characters); presets 13, `sha1` 13, other 0. (r1's
    V20 counted 10 presets earlier the same day; the count was re-read here.)

---

## 14. Quorum log

| Round | Doc | Author | Seats | Verdicts | Where the objections landed |
|---|---|---|---|---|---|
| r0 pick-time (2026-12-03T13:18:55Z; artifact `w-agent-world-context-and-messages-2026-12-03T13-18-55Z.json`) | r0, 50 lines | `gemini-4-carbon` (filing episode; benched as author) | oc-glm-5-3, oc-kimi-k3, claude-fable-5-2@claude-p | reject ×3 + controller reject; **BLOCKED**; $0.0595 (V27) | whole doc: unverified premises, landed-code contradiction (skill grants), stale regex scope, an unscoped messages threat surface, no tests or mutations, not sprint-sized |
| r1 re-quorum (2026-12-03T13:34:54Z; artifact `w-agent-world-context-and-messages-2026-12-03T13-34-54Z.json`) | r1, 768 lines | `claude:claude-opus-5-5` (designer, iteration 479; Anthropic benched) | codex:gpt-6.2-astra, gemini-4-carbon, oc-glm-5-3 (none absent) | reject ×3 + controller pass; **BLOCKED**; $0.1742 | narrow, direction undisputed: untracked-path patch (astra), handler wire contract + absent path + deadlines (gemini), base shape + unknown op (glm); every objection carried a `proposed_fix` |
| r2 | this doc | controller (iteration 479), applying the r1 reviewers' verbatim fixes under the ratified narrow-refinement carve-out | — (no third quorum round; carve-out routes to planning) | — | §0.1 |

---

*r0's filing provenance is kept in the header. Every r0 section that asserted an unmeasured
premise has been measured (§1, §13), scoped into one landable sprint (S1, §3), sequenced with
its own premise gate (S2, §10), or deferred behind a product decision (Phase 3, §11.1).*
