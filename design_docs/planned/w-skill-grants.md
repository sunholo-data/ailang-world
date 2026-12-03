# `w-skill-grants`: World-Served Knowledge Skills (Harness-Agnostic)

**Status:** Planned — r2 (iteration 478). r1 revised from r0 after a blocked pick-time quorum (designer `pi:ollama/kimi-k3:cloud`); r2 is the controller's bounded revision applying the round-2 reviewers' verbatim `proposed_fix` text under the ratified narrow-refinement carve-out (§13).
**Filed:** 2026-11-26 from dogfooding interactive episode `world-agy-interactive-2611261006` (r0 filing; kept for provenance)
**Applies to:** all agent harnesses (`agy`, `claude`, `codex`, future adapters)
**Base measured:** `90c7b40a` (W01). §12 is the Verification Log: every sentence claiming the
codebase or a harness currently does X has a row there with the command and observed output.

---

## 0. r0 objections → r1 answers

The pick-time quorum blocked r0 (3 of 3 reviewers + controller). Every objection, answered:

| Who | r0 objection | r1 answer |
|---|---|---|
| claude-fable-5-2 | Every load-bearing premise asserted; no Verification Log | §1 measures each premise with W-refs; §12 carries commands and observed outputs; negative greps carry positive controls (W02, W11). Premises that failed measurement (mid-session grant minting, broker-managed host processes) are designed out, not asserted (§6, §11; W11, W15). |
| claude-fable-5-2 | New effect + MCP tools + host package + CLI flags + preset schema land on the kernel surface with no route-to-extension argument, against the frozen core | §5: zero `world/` kernel lines; **no new effect** (both tools ride the existing `Ailang.Discover`, the row-134 corpus precedent); **no new host package**; **no preset schema change**; one operator serve flag. Laws land in the `packages/se-tools` registry package per S3; "why is this not a package" answered per layer. |
| claude-fable-5-2 | Delivery is "MCP tools and/or launch-dir staging": unreconciled | §2 decides: **World MCP read tools**; staging rejected with four measured reasons. No "and/or" remains. |
| codex:gpt-6.2-astra | A preset naming a skill pins only the NAME; editing frontmatter changes grants while the preset SHA (and allowance) stays the same; no evidence allowances check expanded grants | §6: in Phase 1 **grants never derive from skill text** — skill content is content; a `world_grants` line *excludes* the skill (fail closed). Preset/allowance pinning measured intact (W10). Phase 2, the only phase that would derive grants from skill text, is deferred with its required pin contract (§11.1). |
| oc-glm-5-3 | Circular premise: harnesses inject the global catalogue and nothing suppresses it per adapter; unadmitted skills stay advertised | §4, per harness: measured levers with file:line, or UNMEASURED with the named attended probe (SK-CL1, SK-CX1, SK-AG1). §4.4 states what S1 guarantees (delivery + fail-closed authority) and what it does not claim (native-catalogue suppression where unmeasured). |
| controller | Delivery direction left open | §2. |
| controller | No threat model for skill content (symlinks, out-of-root files, secrets beside SKILL.md, prompt injection, trusted roots) | §7, T1–T8. |
| controller | No acceptance tests or mutation rows | §8: named Go tests with exact `go test -run` commands; mutation table M1–M12 (S6). |
| controller | Phase 3 (`Host.TailnetPreview`: host processes + register.py) has no confinement analysis | §11.2 defers it: register.py's contract is UNMEASURED (W19); no long-lived-process supervision evidenced (W15); Phase 1 starts **no** processes — the read is in-process Go, like row 228's search/list (W13). |

---

## 1. Premises: measured, not asserted

| # | r0 premise | Measured answer at `90c7b40a` |
|---|---|---|
| P1 | World Go has no skill handling today | TRUE. Empty grep; positive control `launchDir` matched in the same command (W02). |
| P2 | Confined agents cannot read files outside the worktree | World's own tools: TRUE (`ailang-read` runs under a policy with `fs_sandbox == Root`, cwd the worktree, W13). Harness tools: launch arguments measured — `agy` settings deny `read_file(*)`; `claude` launches `--tools ""`; codex: shell and file tools disabled (`shell_tool`, `unified_exec` among the `--disable` features, W21); `-s read-only` restricts writes, not reads. **What a harness loads into context before its first tool call is UNMEASURED** (r2, astra). |
| P3 | Every episode has a per-episode launch dir | TRUE: `<sessions>/../launch/<ep>`, validated empty/non-symlink/outside workspace at start and at launch (W03). |
| P4 | Each harness's home/config location is the catalogue lever | PARTLY: `claude` gets `--setting-sources ""` + isolation settings, keeps real HOME (W04, W07); `codex` gets `--ignore-user-config --ephemeral`, CODEX_HOME overridden only in the interactive wrapper (W05); `agy` gets a workspace-staged plugin, and r0's dogfooding observed the global catalogue injected anyway — no in-repo lever (W02, W06). |
| P5 | World MCP tools come from the published se-tools registry | TRUE: 12 descriptors in `packages/se-tools/transitions.json`, served from the store registry, filtered by session caps (W08, W09); row 228 added two tools by this route (W18). |
| P6 | Standing allowances pin exact preset bytes | TRUE (W10: `PresetSHA256` = "64 lowercase hex of exact preset bytes"; D7 `slices.Equal` on grants). |
| P7 | `episode start` / `run` flags can be extended | TRUE as mechanics (W20); Phase 1 adds **none**. |
| P8 | `Human.Approve` on /surface can mint a grant into a running session | **FALSE** (W11): approvals stamp content-bound decision packets for named actions (publish / PR finish); session grants are INSERT-only at mint; no production UPDATE of `grants_json` exists. §11.1 redesigns the mid-session story. |
| P9 | The broker can start and reap long-lived host processes | UNMEASURED / not evidenced (W15: child runs are wall-clock-bounded; no reaper). Phase 3 deferred (§11.2). |
| P10 | register.py's contract supports mediated previews | UNMEASURED (W19). Deferred with Phase 3. |

---

## 2. Delivery decision: World MCP read tools (staging rejected)

**Decision.** Knowledge skills reach confined agents through two new se-tools transitions —
`skill-list` and `skill-read` — over the same World MCP channel every confined harness already
uses. There is no staging variant.

**Why MCP (measured):** (1) **uniform across harnesses** — claude connects via
`--strict-mcp-config --mcp-config`, codex via `-c mcp_servers.world.url=… required=true`,
headless agy via the staged `mcp_config.json` `mcp-stdio` bridge (W04–W06); one mechanism, no
per-harness catalogue paths. (2) **read-only by construction** — nothing written, staged, or
torn down; the launch-dir invariants stay untouched (W03: the dir must be EMPTY at validation;
W06: agy's staged `.agents` subtree is force-removed after headless runs). (3) **ledgered
provenance** — every `skill-read` is a committed invocation (W09) whose output carries the
served bytes' `skill_sha256` (§3.4); a staged copy is invisible to the ledger. (4) **zero
harness cooperation** — tools appear in `tools/list` the moment the daemon serves the new
registry head (W09); nothing depends on unmeasured harness skill-loading behaviour.

**Why staging is rejected:** per-harness (three catalogue locations/format classes, codex's
UNMEASURED, W04–W05); write-side bytes inside a launch dir whose invariant is to stay empty
until launch in a locked critical section (W03); invisible to the ledger; unable to serve
episodes launched before the stage lands.

---

## 3. Phase 1 mechanism

### 3.1 Tools and gate

Two rows appended to `packages/se-tools/transitions.json` (the row-228 route, W18):

- `skill-list` — no arguments; lists the operator's knowledge skills visible to World.
- `skill-read` — `{name}`, optional `max_chars` (the ailang-read law: 1000..200000, default
  40000; over cap refuses, never truncates — W13).

Both declare the corpus precedent's gate (`examples-search`'s exact shape, W08):

```json
"access":           {"effect": "Ailang.Discover", "scope": "skills", "cost": 0},
"declaredEffects": [{"effect": "Ailang.Discover", "scope": "skills", "cost": 1}]
```

**Gate choice, argued (r2).** No new effect name answers r0's kernel-surface objection: the
tools keep the effect name `Ailang.Discover` but declare it under a **distinct scope,
`skills`**. Scope discriminates: `broker.Allows` decides through `effectAllowed`, which
requires `scopeMatches(c, r.Scope)` — exact string equality (`host/broker/decide.go:110-117`,
W22) — and `allowedTools`/`worldToolAccess` answer each tool through `broker.Allows` (W15), so a
`Discover/worktree` grant does **NOT** admit `skill-*`. Scope is a free string with no closed
vocabulary (W23), so no new effect is needed. Consequence: no default grant set gains the tools;
**sessions gain them only through a preset (or an explicit `--grant`) whose bytes carry the new
`Ailang.Discover/skills` grant, so D5/D7 force an attended re-approval of any standing allowance**
(W10). Test `TestSkillToolsAbsentUnderWorktreeDiscoverOnly` and mutation M13 ("scope check
dropped") pin it (§8).

### 3.2 Trusted root and admission (host boundary)

One new daemon config, the measured `--examples-dir` mirror (W14): `serve --skills-dir <dir>`,
**opt-in, with no default** (r2: the `~/.agents/skills` default is removed). Unset root ⇒ a named `NoSkillsCorpusRefusal`
(mirror of `NoExamplesCorpusRefusal`, W13), never an empty-success stand-in. `resolveSkillsDir`
mirrors `resolveExamplesDir`: absolute, `EvalSymlinks`, real directory, and
`broker.CheckPolicyOutsideRoot(resolved, workspaceRoot)` — the refusal whose comment names the
threat: *"a corpus an agent can write is a corpus it can poison for every later search"* (W14);
startup refuses an invalid root. Plumbing: `Config.SkillsDir` → per-workspace resolve →
`AilangToolConfig.SkillsDir` → handler, plus the service carry list and doctor parity (W14).

Serving is Go-native methods on the existing `AilangToolHandler` (`executeSkillList` /
`executeSkillRead`), dispatched from `Execute` next to `search`/`list` (W13) — row 228's
structure: in-process reads under a configured root, **no subprocess**. Per call: the skill
dir entry must not be a symlink (`Lstat`); the name must satisfy §3.3's grammar;
`<root>/<name>/SKILL.md` must `Lstat` regular, then be opened with
`unix.Open(..., unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)` and the opened fd's `fstat`
must show `st.Mode().IsRegular()` **and `st.Nlink == 1`**, so a hardlinked outside-root file is
refused (§7 T2); raw read bounded at 256 KiB; §3.3's eligibility law re-applied on read, never
trusted from list. Directory entries are **sorted lexicographically by name before
evaluation**, and the 256-entry cap applies to **total directory entries** in `--skills-dir`:
over 256 total entries refuses with a named refusal rather than silently dropping `excluded`
items. Other caps: ≤1024 description bytes, ≤64-byte names; sibling files never opened — Phase
1 serves SKILL.md only.

### 3.3 Eligibility law (.ail, drift-tested)

The pure decisions are contracted `.ail` per S3 ("where is its .ail law?") —
`packages/se-tools/se_tools/skill_list.ail` and `skill_read.ail` — twinning the Go handler
under a drift test that parses the source (the execargs/effectplan/decisionpacket pattern);
keyed into `REQUIRED_VERIFIED` by name like every se-tools module (W17), path predicates
reusing `SE_CORE` (`noDotDotSegment`, `pathOk`, `argKeyAllowed`, `inputKeyAllowed`):

- `nameOk` — `^[a-z0-9][a-z0-9-]{0,63}$`, equal to the directory name.
- `frontmatterOk` — opens/closes with `---`, parses the restricted line grammar, declares
  `name` and `description`.
- `grantsClaimFree` — no frontmatter line matches `^\s*world_grants\s*:`. Any grant claim, any
  depth, any value EXCLUDES the skill from Phase 1. Fail closed: a false positive costs the
  operator a rename, never a grant.
- `descriptionBytesOk` (≤1024), `catalogCountOk` (≤256), `contentBytesOk` (≤256 KiB),
  `maxCharsOk` (the shared read-cap law).

Ineligibility (parse failure, oversize, grant claim) is observable: `skill-list` reports
`excluded: [{name, why}]` (bounded); `skill-read` refuses by name.

### 3.4 Serving and provenance

`skill-read` returns `{ok, name, content, bytes, skill_sha256}` — the digest of the exact
served bytes; `skill-list` returns per-skill digest, name, description. The coordinator's
existing path commits the output object per call (W09), so the ledger answers "which skill
bytes entered this episode's context, and did they change between calls" without trusting the
root. Each call charges one unit of the session's `Ailang.Discover/skills` grant, whose budget the operator sets when adding the grant (r2; no default grant set carries it, W12); §3.2/§3.3's
caps bound a hostile or corrupt root (§7 T4).

---

## 4. Catalogue suppression, per harness

Delivery (§3) makes World the skills authority. **Suppression** — whether the harness process
still injects its native global catalogue — is harness behaviour, partly outside this repo.
Every row: measured with file:line, or UNMEASURED with the probe that settles it.

### 4.1 claude

Measured (W04): headless argv carries `--tools ""`, `--disable-slash-commands`,
`--setting-sources ""`, `--settings claudeLaunchIsolation` (three builtin plugins + autoMemory
off), `--strict-mcp-config --mcp-config`, cwd the empty launch dir; interactive adds World's
own `--plugin-dir` only. HOME is the operator's (W07). **UNMEASURED:** whether
`~/.claude/skills` is still enumerated under `--setting-sources ""`. Probe **SK-CL1**
(attended): drop probe skill `zz-skill-probe` into `~/.claude/skills/`, run one headless
episode with the exact launch argv, ask the agent to enumerate skills, inspect `--debug`.
Candidate lever if injection persists: `CLAUDE_CONFIG_DIR=<launch>/claude` — the transcript
reader already honours that variable (`episode_launch_interactive.go:159`, W04). Follow-up row
gated on the probe, not S1.

### 4.2 codex

Measured (W04, W05, W21): headless `codex exec --json --ephemeral --ignore-user-config
--skip-git-repo-check -s read-only -C <launch>` with shell and file tools disabled (`shell_tool`,
`unified_exec`, and `plugins` among the `--disable` features, W21; `-s read-only` restricts
writes, not reads, so it is not cited as read confinement);
`CODEX_HOME` is overridden only in the interactive `codex-world` wrapper, pointing at the
SHARED hosts config (`hosts.go:67`). **UNMEASURED:** whether codex discovers user-level skills
under `--ignore-user-config`, and against which home. Probe **SK-CX1** (attended): same
probe-skill shape under `~/.codex/`, observe one headless run. Candidate lever: per-episode
`CODEX_HOME=<launch>/codex`. Follow-up row, not S1.

### 4.3 agy

Measured (W04, W06): settings deny `read_file(*)`, `write_file(*)`, `edit_file(*)`,
`command(*)`, `read_url(*)`, `execute_url(*)` verbatim (`agyLaunchSettings(For)`); the staged
plugin's PreToolUse gate has an exhaustive allowlist and default deny, in both copies (headless
`mcp_stdio.go:416-421`, interactive `hosts_awareness.go:244-249`). r0's dogfooding observed the
global `~/.agents/skills` catalogue injected into agy's prompt EVEN so — advertising survives
denial. No in-repo lever exists (W02). **UNMEASURED:** any agy flag/settings key disabling
global skill loading, or whether skills resolve against $HOME. Probe **SK-AG1** (attended):
inspect the installed agy's `--help`/docs for a skills switch; if none, run one episode under
`HOME=<fixture-home>` holding only the probe skill and observe.

### 4.4 What S1 guarantees (and does not)

Guaranteed (r2, astra's verbatim replacement): **World skill-read refuses an ineligible
SKILL.md. Harness-native loading of its body remains unmeasured.** To restore the broader
guarantee, a follow-up tests each supported launch mode with an excluded fixture whose body
contains a unique marker absent from its name and description, records whether the marker
reaches the initial context, with a positive control showing the observation captures loaded
bodies; any mode without that evidence stays marked unmeasured. Also measured: an
advertised-but-unadmitted skill cannot **spend** authority (its implied tools are denied; World calls ride session grants,
W09); cannot **mint** authority (grants INSERT-only at mint; Human.Approve stamps content-bound
packets, W11). The injected World context (W16) names World's MCP tools as the only access;
S1 adds one line naming `skill-list`/`skill-read` the skills authority.
Not claimed: removal of harness-native global-catalogue advertising where the lever is
unmeasured — exactly glm's point, answered with measurement and probes instead of assertion.
Where SK-CL1/SK-CX1/SK-AG1 find a lever, suppression lands as a small follow-up row.

---

## 5. Placement: why host Go, why package laws, why zero kernel

Per S3, each layer answers "why is this not a package?":

- **Byte mediation is host Go** (S2, effects at the boundary): opening
  `<skills-root>/<name>/SKILL.md` is filesystem I/O under a root the pure core cannot see. No
  new package — methods on the existing `AilangToolHandler`, configured through plumbing that
  mirrors `ExamplesDir` (W14). **The out-of-root in-process read is new** (r2, fable): row 228's
  Go-native reads (`workspace_search_list.go`) stay inside Root, and `examples-search` reaches
  its out-of-root corpus through `AILANG_EXAMPLES` on a child process (W13). Its sole
  confinement is `resolveSkillsDir` plus the `Lstat`/`O_NOFOLLOW`/`fstat`/`Nlink` checks (§3.2).
- **Decisions are package `.ail`** (S3): eligibility, name grammar, caps, the grants-claim
  exclusion — `skill_list.ail`/`skill_read.ail` with `requires`/`ensures`, keyed into
  `REQUIRED_VERIFIED`, drift-tested from Go, excluded from the world/ floor total like every
  se-tools module (W17).
- **Tool descriptors are package data**: two `transitions.json` rows, published by the
  existing attended `world-publish transitions --store --manifest` verb (W18).
- **Kernel (`world/`): zero lines** — no new effect name (§3.1), no new authority vocabulary,
  no preset schema change (W20), no self-mod surface. The only new operator surface is a serve
  flag + service carry-list entry (W14): configuration, not kernel.
- S2: the handler returns descriptions of bytes; nothing in `world/` or the `.ail` laws
  requests an effect.

---

## 6. Skill identity and pinning

astra's objection dissolves in Phase 1 because **grants never derive from skill text**:

1. No `world_grants` consumption exists. §3.3's `grantsClaimFree` treats the frontmatter key —
   any depth, any value — as an EXCLUSION marker, never a grant source. Skill text changes
   cannot change any grant: no code path turns skill text into authority.
2. Presets are untouched (W20: `launchPreset` = Schema/Name/Repo/Base/Remote/Agent/Model/
   Profile/Launch/TTLS/Grants/Daemon; no `skills` key added). Allowance pinning measured intact
   (W10: D5 exact preset bytes; D7 `slices.Equal` on grants — `ErrAllowanceGrantsMismatch`
   fails closed on any changed list).
3. Content identity is pinned retrospectively, per call: `skill_sha256` of the served bytes in
   every committed invocation output (§3.4). Editing a skill between reads is visible evidence,
   not silent authority drift.

A future design that derives authority from skill bytes must satisfy §11.1's pin contract.
None of it leaks into Phase 1.

---

## 7. Threat model

| # | Threat | Mechanism / disposition |
|---|---|---|
| T1 | Which roots are trusted | Exactly one: `--skills-dir`, opt-in with no default (r2), canonicalised at startup, refused inside the workspace root (§3.2). Repo/worktree skill dirs never admitted (W14's poison comment). Unset root → named refusal. |
| T2 | Symlinks / hardlinks / out-of-root files | Root `EvalSymlinks` at start; skill-dir entry and SKILL.md must `Lstat` non-symlink/regular; `O_NOFOLLOW` open then `fstat` recheck requiring a regular file with `Nlink == 1` (TOCTOU, hardlink to an outside-root file); sibling files never opened — single-file serve makes a symlinked `references/` or out-of-root target unreachable by construction (§3.2). |
| T3 | Secrets beside SKILL.md | Sibling files unreadable by design (T2). Residual: SKILL.md text may reference credential names/commands (onepassword-vault is documentation, not key material) — operator-authored content in a trusted root, ledgered with digest per read. Accepted, named. |
| T4 | Resource exhaustion via skill content | Caps: 256 KiB per SKILL.md, ≤256 per list, ≤1024 description bytes, ≤64 name bytes, `max_chars` law; each call charges one grant unit against a bounded budget (§3.4, W12). |
| T5 | Prompt injection through skill text | Skill text enters model context verbatim — same trust class as the operator's task file and staged World context (W16). Mitigations: trusted, agent-unwritable root (T1); grant-claiming skills excluded (§3.3); the daemon never executes or stages anything from skill bytes; per-read digest provenance (§3.4). Residual: a hostile operator-controlled root can shape models it already owns. Accepted, named. |
| T6 | Scope honesty | r2: `skill-*` declares `Ailang.Discover/skills`, a scope no existing grant carries (W22, W23), so existing presets and standing allowances reach nothing new; adding the grant changes preset bytes and forces re-approval (W10). |
| T7 | A skill claiming grants it should not get | Impossible in Phase 1: the claim string is an exclusion predicate, not a minting input (§6.1). Mutation M1 kills any regression. |
| T8 | Silent catalogue drift / truncation | Over-cap catalogues refuse (§3.2); excluded skills reported with reasons (§3.3); served digests make content drift observable across calls (§3.4). |

---

## 8. Acceptance: named tests and mutation table

Fixture-only gates (S6): no attended step, no live daemon, no real skill root — `t.TempDir()`
fixture roots, the row-228 fixture-daemon pattern, the existing gate-execution fixture (W16).

Named tests:

- `host/broker` — `go test ./host/broker/ -run 'TestSkill' -count=1`:
  `TestSkillListServesOnlyEligibleSkills` (clean / grant-claiming / malformed / oversize
  fixtures → exactly one served, three excluded with reasons);
  `TestSkillReadRefusesAGrantClaimingSkill`; `TestSkillReadRefusesSymlinkedSkillDir`;
  `TestSkillReadRefusesSymlinkedSkillMd`; `TestSkillReadRefusesTraversalNames` (`..`, `a/b`,
  absolute, 65-byte name); `TestSkillReadRefusesOversizedSkill`;
  `TestSkillListRefusesOversizedCatalogue` (257 fixtures);
  `TestSkillToolsRefuseWithoutConfiguredRoot` (named `NoSkillsCorpusRefusal` shape);
  `TestSkillReadRefusesHardlinkedSkillMd` (r2; `Nlink == 1` on the opened fd);
  `TestSkillListOrdersAndCapsTotalEntries` (r2; lexicographic order, 257 total entries incl.
  ineligible ones refuse by name, `excluded` never truncated);
  `TestSkillReadStampsServedDigest` (output digest == sha256 of fixture bytes);
  `TestSkillLawDrift` (parses both `.ail` modules; binds §3.3's predicate names, S3).
- `host/daemon` — `go test ./host/daemon/ -run 'TestSkill' -count=1`:
  `TestResolveSkillsDirRefusesInsideWorkspace`; `TestResolveSkillsDirRefusesSymlinkOut`;
  `TestSkillToolsEndToEnd` (fixture registry + root: `tools/list` shows both tools under an
  `Ailang.Discover/skills` session; one `skill-read` round trip returns content and digest);
  `TestSkillToolsAbsentUnderWorktreeDiscoverOnly` (r2; a session holding only
  `Ailang.Discover/worktree` sees neither tool in `tools/list` and is refused on direct invoke).
- `cmd/ailang-worldd` — `go test ./cmd/ailang-worldd/ -run 'TestAgyGatesAdmitSkillTools|TestEpisodeToolEffectsMatchTheManifest' -count=1`:
  `TestAgyGatesAdmitSkillTools` executes BOTH staged gate scripts against
  `skill-list`/`skill-read` payloads → allow, an unlisted name → deny (control);
  `TestEpisodeToolEffectsMatchTheManifest` (existing, W15) re-derives the claude
  `--allowedTools` mirror from the manifest and goes RED on any divergence.
- Whole-repo: `./scripts/verify_ail.sh` (Leg-1 membership + per-module REQUIRED keys for the
  two new modules, W17); `python3 scripts/floor/test_arms.py` (the frozen 8-tool floor arm's
  extension set gains exactly these two, W17; its current form refusing any unlisted served
  tool is the positive control).

Mutation table (each load-bearing refusal branch):

| # | Branch (§) | Mutation | Killing test row |
|---|---|---|---|
| M1 | grants-claim exclusion (§3.3/§6) | `grantsClaimFree` always true | `TestSkillReadRefusesAGrantClaimingSkill` + list exclusion assertion |
| M2 | symlink refusal (§3.2/T2) | `os.Stat` instead of `Lstat` | `TestSkillReadRefusesSymlinked{SkillDir,SkillMd}` |
| M3 | name grammar (§3.3) | `nameOk` always true | `TestSkillReadRefusesTraversalNames` |
| M4 | 256 KiB cap (§3.2) | cap branch removed | `TestSkillReadRefusesOversizedSkill` |
| M5 | catalogue cap (§3.2) | truncate instead of refuse | `TestSkillListRefusesOversizedCatalogue` |
| M6 | unset-root refusal (§3.2) | empty catalogue `ok:true` | `TestSkillToolsRefuseWithoutConfiguredRoot` |
| M7 | served digest (§3.4) | drop `skill_sha256` | `TestSkillReadStampsServedDigest` |
| M8 | effect gate (§3.1) | manifest access edited without mirror | `TestEpisodeToolEffectsMatchTheManifest` + `test_arms.py` extension set |
| M9 | agy gate admission (§4.3) | omit skill tools from a gate allowlist | `TestAgyGatesAdmitSkillTools` (both copies) |
| M10 | read rechecks eligibility (§3.2) | read trusts list's decision | `TestSkillReadRefusesAGrantClaimingSkill` (direct call, never listed) |
| M11 | outside-workspace root (§3.2/T1) | drop `CheckPolicyOutsideRoot` | `TestResolveSkillsDirRefusesInsideWorkspace` |
| M12 | drift binding (§3.3) | Go twin diverges from `.ail` names | `TestSkillLawDrift` + `verify_ail.sh` Leg-1 (W17) |
| M13 | scope gate (§3.1, r2) | scope check dropped (tools declared or mirrored as `Discover/worktree`) | `TestSkillToolsAbsentUnderWorktreeDiscoverOnly` + `TestEpisodeToolEffectsMatchTheManifest` |
| M14 | hardlink refusal (§3.2, r2) | `Nlink == 1` check or `O_NOFOLLOW` removed | `TestSkillReadRefusesHardlinkedSkillMd` |
| M15 | ordering and total-entry cap (§3.2, r2) | unsorted scan, or cap counted over eligible skills only, or `excluded` truncated | `TestSkillListOrdersAndCapsTotalEntries` |

---

## 9. Files and collision surface (S1)

Row 228's template costed 22 files / +1958 (W18). S1 is the same shape with lighter semantics
(flat single-file serve vs walk+RE2), estimated ≈500–650 changed lines including tests:

| File | Change |
|---|---|
| `packages/se-tools/transitions.json` | +2 descriptor rows (§3.1) — collides with any se-tools row |
| `packages/se-tools/se_tools/skill_list.ail`, `skill_read.ail` | new contracted laws (§3.3) |
| `host/broker/skills_read.go` (+`_test.go`, `skills_law_drift_test.go`) | new handler, fixtures, drift (§3.2, §8) |
| `host/broker/handlers_ailang.go` | `AilangToolConfig.SkillsDir` + validation; `fixedToolOps` +2 ops; dispatch +2 arms (~+30) |
| `host/daemon/daemon.go`, `workspace.go` (+`_test.go`) | `Config.SkillsDir`, `resolveSkillsDir`, wiring (W14 mirrors) |
| `cmd/ailang-worldd/main.go`, `service.go`, `doctor.go` | `--skills-dir` flag, carry-list entry, doctor parity (W14) |
| `cmd/ailang-worldd/episode.go` | `worldToolAccess` +2 rows with scope `skills` (drift-pinned, W15) |
| `cmd/ailang-worldd/mcp_stdio.go`, `hosts_awareness.go` | both agy gate allowlists +2 names; `worldToolMap` skills line (§4.4) |
| `cmd/ailang-worldd/episode_launch_text_test.go`, `episode_test.go`, `mcp_stdio_test.go`, `cliwalk_e2e_test.go` | expected allowedTools strings, gate execution, e2e census |
| `host/coordinator/setools_descriptor_test.go`, `setools_package_test.go` | descriptor census +2 |
| `cmd/world-publish/setools_manifest_test.go` | manifest census |
| `host/verifygate/module_manifest_gate_test.go` | pristine-control count +2 (row 228: 26→28) — high collision |
| `scripts/verify_ail.sh` | `LEG1_MODULES` +2, `REQUIRED_VERIFIED` +2 keyed rows (W17) — high collision |
| `scripts/floor/test_arms.py` | floor extension set +2 tools + effect tuples (W17) |
| `docs/QUICKSTART.md` | quickstart rows (S7; the tools' inputSchema descriptions self-describe per S7(a)) |

---

## 10. Sprint split

**S1 (one sprint, ≈500–650 changed lines, independently landable, fixture-only gates):**
§3 + §9. Ordered: (1) `.ail` laws + `transitions.json` rows + verify-gate manifests →
`./scripts/verify_ail.sh` green; (2) Go handler + daemon/CLI wiring + broker/daemon tests →
the §8 `go test -run` lines green; (3) harness mirrors (allowedTools table, both agy gates,
tool-map text), floor arms, verifygate marker, QUICKSTART → `go build ./... && go test ./...`
green. Post-merge land path (outside S1's gates, standard): the attended
`world-publish transitions --store … --manifest packages/se-tools/transitions.json` republish,
as row 228's (W18), plus daemon restart with `--skills-dir`. No attended step is required by
any S1 gate.

**Deferred:** Phase 2 and Phase 3, §11 — with reasons, not half-specification.

---

## 11. Deferred, separate design

### 11.1 Phase 2 — grant-bearing skills (`--skill` expansion), `metadata.world_grants`

**Why deferred.** It needs a preset schema change (r0's kernel-surface objection, avoided in
Phase 1), frontmatter trust semantics, and — decisive — r0's mid-session route is **measured
impossible**: Human.Approve cannot append a grant to a live session; grants are INSERT-only at
mint (W11). Phase 2's authority story is therefore "new session from an updated preset" —
its own design, not a tail-end section here.

**The pin contract a Phase 2 design must satisfy** (sketch only): expansion at preset
CREATION, not at mint. `preset create --skill <name>` reads the skill set and bakes
`skill_pins: [{name, skill_sha256}]` plus the expanded grant list into the preset BYTES, so
D5's exact-bytes digest covers the exact skill text the grants derived from (W10); start
re-verifies pins against the live root and refuses on drift (fail closed, D7's shape); the
attended approval prompt prints skill names + digests + expanded grants. The r0 failure mode —
edit frontmatter after approval, SHA unchanged — becomes a refusal, not a silent grant change.

### 11.2 Phase 3 — `Host.TailnetPreview`

**Why deferred.** Three unmeasured dependencies, each needing its own confinement analysis:
register.py's contract (W19: exists, 0600, 5400 bytes; verbs line readable; contract
UNAUDITED); long-lived host-process start/reap/supervise authority, unevidenced today (W15:
child runs wall-clock-bounded; no reaper exists); a NEW effect type with loopback-vs-`0.0.0.0`
bind semantics. Phase 1 ships zero new processes and zero new effects; this stays a separate
design doc.

---

## 12. Verification Log

Run in the assigned worktree at `90c7b40a`. Outputs trimmed to inspected signals; commands are
rerunnable verbatim. No git write, no build, no daemon, no harness launch. `F` =
`cmd/ailang-worldd`, `B` = `host/broker`, `D` = `host/daemon`. "Negative + control" marks the
rows whose load-bearing result is an EMPTY grep, discharged with a positive match in the same
command (S6).

- **W01 base.** Cmd: `git rev-parse HEAD && git log --oneline -3`; `git status --short`.
  Observed: `90c7b40ab11a94c0d0107c3224b23b8331d1cbf0`, top `90c7b40a Merge pull request #809`;
  status: only the unrelated `w-ui-profile-preset-onboarding.md` modified (left untouched).
- **W02 no skill handling in Go (negative + control).** Cmd: `grep -rln 'agents/skills\|\.claude/skills\|SKILL.md' --include='*.go' host cmd | grep -v _test`; then the same with `launchDir`.
  Observed: first prints nothing (`rc=1`); control prints `cmd/ailang-worldd/episode_preset.go`.
- **W03 launch dir invariants.** Cmd: `nl -ba F/episode_preset.go | sed -n '160,166p'`; `nl -ba
  F/episode_launch.go | sed -n '103,154p;489,500p'`.
  Observed: `:163 launchDir := …"launch", ep)`, `:164 validateLaunchDir(…)`; validator refuses symlink/non-dir `:141`, non-empty `:148`, workspace/worktree/sessions overlap `:111-118`; re-validated at launch `:400-401,:499`; chmod 0700 `:489-497`.
- **W04 per-harness argv.** Cmd: `nl -ba F/episode_launch_text.go | sed -n '115,175p'`; `nl -ba
  F/episode_launch_interactive.go | sed -n '93,127p;158,162p'`.
  Observed: `claudeLaunchIsolation` `:115`; claude `--tools ""`, `--strict-mcp-config`, `--setting-sources ""`, `--disable-slash-commands` `:142-144`; agy `--settings agyLaunchSettingsFor(dir)` `:154`, deny list verbatim `:117-133`; codex `exec --json --ephemeral --ignore-user-config` `:160`, `-s read-only -C dir` `:164`, features disabled `:165-167`, `mcp_servers.world.* required=true` `:168-170`; interactive adds `--allowedTools`+`--append-system-prompt` (claude) / `-c developer_instructions` (codex); transcript reader honours `CLAUDE_CONFIG_DIR` `episode_launch_interactive.go:159`.
- **W05 harness homes.** Cmd: `nl -ba F/hosts.go | sed -n '27,69p'`.
  Observed: out-dir default `~/.ailang-world/hosts` `:27`; codex launcher `env CODEX_HOME=<hosts>/codex codex` `:67` — the SHARED hosts config, NOT per-episode; claude `--settings … --strict-mcp-config` `:66`; agy `--settings` `:69`.
- **W06 agy staged plugin.** Cmd: `nl -ba F/mcp_stdio.go | sed -n '362,468p'`; `nl -ba
  F/episode_launch.go | sed -n '513,520p'`.
  Observed: `.agents/plugins/ailang-world/` (plugin.json, mcp_config.json→`mcp-stdio`, gate.sh, hooks.json, AGENTS.md) written into the launch dir; gate allowlist `:416`, default deny `:421`; `episode_launch.go:519` `defer os.RemoveAll(dir/".agents")` for agy.
- **W07 child environment.** Cmd: `cat host/childenv/childenv.go`.
  Observed: `RegistryVariables` `:32-36` = exactly AILANG_REGISTRY / _API / _API_KEY / _VALIDATOR; `Scrubbed` `:51-59` removes only those, never-nil; launch appends only `WORLD_SESSION`/ready-path `F/episode_launch.go:533-544`.
- **W08 published tool set.** Cmd: `python3` parse of `packages/se-tools/transitions.json`.
  Observed: 12 ids (`ailang-read/write/edit/delete/check/run`, `builtins-search`, `examples-search`, `ailang-cli`, `workspace-exec/search/list`); `ailang-read` shape `access {effect: Workspace.Read, scope: worktree, cost: 0}`, `declaredEffects [… cost 1]`, `transitionFnFile: packages/se-tools/se_tools/read.ail`; both discover tools ride `Ailang.Discover/worktree`.
- **W09 serving and dispatch.** Cmd: `nl -ba D/daemon.go | sed -n '1200,1205p'`; `cat
  host/projection/mcp.go`; `nl -ba host/projection/projection.go | sed -n '401,415p'`; `nl -ba
  host/coordinator/coordinator.go | sed -n '105,112p;290,335p'`.
  Observed: `daemon.go:1203` mounts `POST /mcp/`; `Tools`→`allowedDescriptors`→`Request.Allowed` (`projection.go:401-415`; empty list when no registry head `:409-411`); `Invoke`→`Dispatch(… SkillID: id …)`; episode lock for effectful calls `coordinator.go:298-305`, `seedGrants` `:325-329`, `Bind` `:331-334`. `Call.SkillID` (`:110`) is the TRANSITION id — a vocabulary collision with Agent Skills, kept in mind throughout this design.
- **W10 allowance pinning.** Cmd: `nl -ba host/approval/allowance.go | sed -n '54,70p;395,419p'`.
  Observed: `:59 …64 lowercase hex of exact preset bytes`; `:62 Grants … non-empty preset grants in order`; D5 `:403-404` name+digest equality → `ErrAllowancePresetMismatch`; D7 `:416-418` `slices.Equal(in.Grants, a.Grants)` → `ErrAllowanceGrantsMismatch`.
- **W11 Human.Approve cannot mint grants mid-session (negative + controls).** Cmd: `nl -ba
  B/approve.go | sed -n '609,633p'`; `nl -ba host/coordinator/effectful.go | sed -n '339,348p'`;
  `nl -ba host/coordinator/decisionpacket.go | sed -n '183,192p'`; `grep -rn 'UPDATE session_credentials' host/store --include='*.go' | grep -v _test | wc -l`.
  Observed: requests must be minted by effect `Human.Approve` (`:614` refuses otherwise); the authorized action is bound in the scope (publish `:629`); an allowed Human.Approve mints a DECISION PACKET in its own commit (`effectful.go:342-347`); `errPacketGrant` `decisionpacket.go:187`. Production UPDATE count `0`; controls: matched only in two TEST files (`operator_launch_test.go:160,162`, `operator_start_recovery_test.go:205`); INSERT path exists `host/store/credentials.go:543,547`.
- **W12 default grants carry Discover.** Cmd: `nl -ba F/session_new.go | sed -n '149,162p'`; `nl
  -ba F/preset.go | sed -n '560,576p'`.
  Observed: `sePresetGrants` incl. `AilangDiscover/worktree` `:151-162`; `preset create --se-tools` grants incl. `AilangDiscover/worktree Budget 5000` `:566-576`.
- **W13 dispatch, corpus precedent, Go-native reads.** Cmd: `nl -ba B/handlers_ailang.go | sed -n
  '140,146p;244,251p;300,302p;460,479p;543,546p;606,617p;630,638p'`; `grep -n 'os.ReadDir' B/workspace_search_list.go`.
  Observed: `fixedToolOps` `:140-146` (Discover: `builtins_list`, `examples_search`); policy reports `fs_sandbox == Root` `:300-302`; `ExamplesDir` = operator corpus OUTSIDE Root via `AILANG_EXAMPLES`, unset ⇒ refusal `:244-248`; `NoExamplesCorpusRefusal` text `:543-546`, used `:463`; ops `search`/`list` dispatch `:466-470`; read-cap law `:472-479`; tool child cwd = worktree `:637`, `HOME=<cacheDir>` `:608`; Go-native reads `os.ReadDir` `workspace_search_list.go:458,632` — inside Root; an in-process read OUTSIDE Root has no precedent (r2, §5).
- **W14 daemon plumbing to mirror.** Cmd: `grep -n` anchors over `D/daemon.go`, `D/workspace.go`,
  `F/main.go`, `F/service.go`, `F/doctor.go`.
  Observed: `Config.ExamplesDir` `daemon.go:256` (doc `:249-256`: outside-root, startup refusal, unset ⇒ named refusal); resolved per workspace `daemon.go:774`; `resolveExamplesDir` `workspace.go:467-486`, corpus-poison comment `:467-469`; wiring `workspace.go:782`; `main.go:580 --examples-dir` (default `~/.ailang/examples` when it exists); carry list `service.go:38`; doctor parity `doctor.go:158`.
- **W15 launch mirrors; bounded child runs.** Cmd: `nl -ba F/episode.go | sed -n '131,158p;615,633p'`;
  `grep -rn 're-derives the table\|func TestEpisodeToolEffectsMatchTheManifest\|agentrun.Run(' F/episode*.go`.
  Observed: `worldToolAccess` hand-mirror `:142-158`, drift-pinned by `TestEpisodeToolEffectsMatchTheManifest` (`episode.go:141`, `episode_test.go:400`); `allowedTools` `:619-633` answers `mcp__world__<tool>` per grant via `broker.Allows`; child runs wall-clock-bounded (`episode_launch.go:547` timeout ctx, `:554`/`:556`); no reaper/long-lived-supervision path observed.
- **W16 context text and both agy gates.** Cmd: `nl -ba F/hosts_awareness.go | sed -n
  '10,18p;60,70p;186,200p;240,250p'`; `grep -n 'func TestAgyHostInitLauncherGateAndStage' F/mcp_stdio_test.go`.
  Observed: `worldToolMap` `:10-14` lists tools verbatim; `worldBoundary` `:18`; codex AGENTS.md `:67` and agy plugin AGENTS.md `:191` embed it; interactive gate allowlist `:244`, default deny `:249` (same list as headless, W06); gate-execution fixture `mcp_stdio_test.go:193`.
- **W17 verify gates and floor arms.** Cmd: `sed -n '161,210p;330,335p;395,420p' scripts/verify_ail.sh`;
  `sed -n '60,80p' scripts/floor/test_arms.py`.
  Observed: se-tools a swept ROOT `:171`; membership pinned by `LEG1_MODULES` `:177-210`; contracts keyed in `REQUIRED_VERIFIED` `:402-419` (`SE_CORE` = `{noDotDotSegment, pathOk, argKeyAllowed, inputKeyAllowed}` `:332`), "excluded from the total …: gated by name" `:399`; `test_arms.py:72-76` asserts served-minus-frozen-eight == {workspace-exec, ailang-delete, workspace-search, workspace-list} + per-tool effect tuples.
- **W18 row-228 delivery template.** Cmd: `git show --stat f8fb3ac1`; `grep -n 'transitions --store'
  cmd/world-publish/main.go`; `grep -n 'published by this verb' cmd/world-publish/setools_manifest_test.go`.
  Observed: `f8fb3ac1` "row 228 native workspace-search and workspace-list tools (#650)", 22 files +1958/-57; serving lands via attended `world-publish transitions --store S --manifest M` (`main.go:201`; `setools_manifest_test.go:16` "published by this verb").
- **W19 register.py (UNMEASURED, deferred).** Cmd: `ls -la ~/.config/sunholo-platform/homepage/register.py`;
  `head -c 200 <same>`.
  Observed: `-rw-------@ … 5400 Nov 16 15:57`; first bytes (designer sandbox): docstring "Register a web app with the Studio start page so it gets a fixed tailnet URL." + a `register.py list` usage line. Full contract UNAUDITED → UNMEASURED; Phase 3 (§11.2) owns it.
- **W20 verb flag sets (Phase 1 adds none).** Cmd: `nl -ba F/episode.go | sed -n '206,235p'`;
  `grep -n 'fs.String\|fs.Bool\|fs.Var\|fs.Int64' F/run_cmd.go | head -20`; `nl -ba F/preset.go | sed -n '588,589p'`.
  Observed: `episode start` flagset `:211-235` (db … addr; incl. launch/headless/interactive/from-allowance/request/`--grant` ×n) — no skill flag; `run` flags `:160-171` (task, episode, interactive, headless, prompt, agent, model, branch, ttl, presets-dir, exec-profiles-dir, hosts-dir) — no skill flag; `launchPreset` fields `preset.go:588`: Schema/Name/Repo/Base/Remote/Agent/Model/Profile/Launch/TTLS/Grants/Daemon — no skills key; S1 adds none.

- **W21 codex disabled features (controller, r2).** Cmd: `sed -n '160,170p' F/episode_launch_text.go`.
  Observed verbatim: `:164 a = append(a, "-s", "read-only", "-C", dir)`; `:165 for _, feature := range []string{"plugins", "apps", "browser_use", "computer_use", "image_generation", "multi_agent", "shell_tool", "unified_exec"} {`; `:166 a = append(a, "--disable", feature)`. The lines disable the shell tools; they name no separate file-read tool, and no harness context loading is shown — hence P2/§4.4 mark that part UNMEASURED.
- **W22 scope discriminates (controller, r2).** Cmd: `sed -n '96,117p' B/decide.go`.
  Observed: `Allows` → `decideOver(snap.grants, EffectRequest{Effect, Scope, Cost, Now})`; `:111 func scopeMatches(c Capability, scope string) bool { return c.Scope == scope }`; `effectAllowed` requires `effectNameMatches && scopeMatches && capabilityLive && withinEffectBudget`.
- **W23 scope vocabulary is open (controller, r2; negative + control).** Cmd: `grep -rn 'validScope\|knownScope\|scopeOK\|ScopeAllowed' --include='*.go' host world cmd | grep -v _test`; `grep -o '"scope": *"[a-z-]*"' packages/se-tools/transitions.json | sort | uniq -c`; `sed -n '111p' F/preset.go`.
  Observed: first grep prints nothing; control: 26 `"scope": "worktree"` occurrences in `transitions.json`; `preset.go:111` only requires a non-empty `value.Scope`.

## 13. Quorum log

| Round | Doc | Author passed | Seats | Verdicts | Where the objections landed |
|---|---|---|---|---|---|
| r0 pick-time (2026-12-03T09:32:12Z) | r0, 73 lines | `gemini-4-carbon` (inferred from the agy filing episode) | claude-fable-5-2@claude-p, codex:gpt-6.2-astra, oc-glm-5-3 | reject ×3, controller reject; $0.021 | whole doc: unverified premises, open delivery direction, skill-name-only preset pin, catalogue suppression |
| r1 re-quorum (2026-12-03T09:50:28Z) | r1, 449 lines (designer `pi:ollama/kimi-k3:cloud`; the lane died on an Ollama session quota after writing the file) | `pi:ollama/kimi-k3:cloud` | claude-fable-5-2@claude-p, codex:gpt-6.2-astra, oc-glm-5-3 (**ABSENT, unreachable** — the same Ollama quota) | fable reject, astra reject, gemini-4-carbon (reserve) reject, controller pass; $0.062 | one surface: the gate's reach (default-on root + `Discover/worktree` widening existing allowances), §4.4's overclaim, hardlink and ordering details |

**r2 — narrow-refinement carve-out (ratified for World at iteration 11).** Every round-2 blocking
objection carried a concrete `proposed_fix`, and none disputed the direction (MCP read tools for
knowledge skills). The controller applied them verbatim: fable (a) distinct `skills` scope, made
conditional on a measurement the controller ran (W22, W23: scope discriminates, no new effect
needed); (b) re-approval through preset bytes plus `TestSkillToolsAbsentUnderWorktreeDiscoverOnly`
and M13; (c) opt-in `--skills-dir`, no default; (d) W21 quoted, codex reworded to "shell and file
tools disabled", the rest UNMEASURED; (e) the out-of-root in-process read stated as new. astra: the
§4.4 guarantee replaced with its exact sentence, P2's harness part marked UNMEASURED, the marker
probe recorded. gemini-4-carbon: (1) opt-in (same as fable c), (2) `O_NOFOLLOW` + `Nlink == 1` +
`TestSkillReadRefusesHardlinkedSkillMd`, (3) lexicographic order + total-entry cap with a named
refusal. No controller-invented resolution. GLM's seat is a named hole: "PROCEED at N-1,
`oc-glm-5-3` absent (unreachable)" for round 2.

---

*r0's filing provenance is kept in the header; every r0 section that asserted an unmeasured
premise has been measured (§1, §12), decided (§2), scoped to one landable sprint (§10), or
deferred with reasons (§11).*
