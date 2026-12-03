# World history for confined episodes

**Status** Planned, revision 2 · iteration 480 · 2026-12-03

**Charter** Row 273 S2 · [parent design r2](w-agent-world-context-and-messages.md) §§3, 6, 7, 10–11.2, 13 V17, 14

**Base** Detached `origin/dev` at `1c9a13a4`. S1 landed in PR #812 (V01). The r1 worktree is at r0 commit `808fda45` (V16).

**Delivery** One opt-in se-tools tool for agy, claude and codex.

## 1. Premises

The controller's first-pass premises were **VERIFIED BY CONTROLLER at origin/dev `1c9a13a4`**.
The r0 rechecks used that checkout and the local follow cache. The r1 rechecks use the same code at `808fda45` (§8).

| Premise | Designer recheck and design consequence |
|---|---|
| A. Repo mapping | Follow config loads 1–4 unique repo slugs and canonical directories, including directories configured through symlinks. The legacy `--surface-index` flag supplies only a file (V02, V20). Resolve authority from the authenticated caller's own start record and compare its strictly resolved repo path with those configured directories (V16, V19–V20). |
| B. Decision text and free text | The offline `surface-index --rig` builder calls `AttachRig`. Its three decision text forms interpolate integers. Decision validation checks step, actor, kind and time while leaving text unconstrained. Follow builds the graph and landed file lists independently. The cache has zero decisions, titles on 200 of 200 World steps, and charter-derived brane text (V03–V04). Return marked titles and branch labels. Exclude decisions and charter prose. |
| C. Read cost | `Publisher.Snapshot` is one atomic load of an immutable publication. The controller's scaled scan took about 57 µs for path and 13 µs for row/PR, both allocation-free. The designer's 5,000-state scan with realistic retained path evidence took 25.9 µs and 5.6 µs respectively, with zero allocations (V05). These measurements cover the scan. Resolve authority with one bounded read of the caller's own start record and a local symlink evaluation, then project from one snapshot. The handler makes no Git calls, network calls or credentials writes. |
| D. Path coverage | The collector spends a shared 128 KiB path budget newest merge first. Per-merge caps and collection or manifest failure can also remove evidence. The World cache had 154 null lists and 156 truncated merges out of 200. Ailang-parse had 69 null lists out of 112 (V04, V06). The designer found a real path absent from all retained lists despite a first-parent change in PR #761 (V07). Count missing and partial evidence separately and make uncertain absence explicit. |

Two further findings shape the interface.

- **Raw Git visibility.** A recorded World exec profile denies reads of both the resolved worktree Git directory and its common Git directory, with no allow-root exception for either. Raw Git in that worktree reads the #812 title. A listener-free probe using the installed SRT macOS wrapper failed at nested sandbox initialization in this slot, before Git ran (V08). The settings imply the ordinary exec profile cannot retrieve the title. An operator could deliberately add narrow read roots and a Git command. Treat these titles as newly exposed to the ordinary confined agent.
- **Merged facts and aliases.** The collector gets first-parent merges of the configured branch. Each contributes a step carrying PR metadata and a shared merge state whose SHA keys landed files. `BraneOf` renders a positive decimal row without zero padding. The overlay can link a qualified episode alias to a same-partition step through finish commit or PR plus branch. Retention and read bounds make alias coverage partial even on a healthy publication (V03, V06, V09). An unresolved alias is inconclusive.

## 2. Mechanism

### 2.1 Tool and wire contract

Publish `world-history` with access `Workspace.Read/history` at cost 0 and exactly one declared effect under that scope at cost 1. Use the existing convention-v2 plan capsule and S1 handler wire shape (V10). The plan emits one `world/effect-plan/v1` effect, id `e1`, with payload `{"op":"world_history","row":"row-273"}` for the row example. The capsule supplies `op`. The agent supplies one selector. Skill grants, wildcard scope and another `Workspace.Read` scope cannot grant history. An operator can add the scope to an attended launch preset and start an episode from it. A CLI mint that accepts `--grant Workspace.Read=history:20` supplies the capability only. The history handler also requires the episode's start record (V19). The published census goes from 16 to 17. The default se-tools census stays at twelve for the profiled path. The no-exec case keeps its existing behavior (V10–V11).

Input is a closed JSON object with exactly one property. Set `minProperties: 1`, `maxProperties: 1` and `additionalProperties: false` on the descriptor. Enforce cardinality and type in both the capsule and handler. A present null counts as a property and fails its type check.

| Selector | Accepted value |
|---|---|
| `path` | One literal, repository-relative slash path, 1–512 Unicode scalar values. Valid UTF-8 and printable characters only. Reject leading slash or dash, colon, backslash, trailing or repeated slash, and whole `.` and `..` segments. Compare the original string exactly. A glob character has its literal meaning. A deleted path is valid. |
| `row` | `^row-[1-9][0-9]{0,9}$`, case sensitive. `NNN` denotes a positive canonical decimal identifier, so `row-9` and `row-1000` are valid. |
| `pr` | JSON integer in 1…2147483647. Accept an integer token in both decoders. Refuse floats, exponent notation, strings, and out-of-range values. |
| `episode` | Local id matching `^[a-z0-9][a-z0-9-]{0,63}$` (V09). Used solely as a possible alias into already landed work. |

Reject caller-supplied `repo`, `base`, `op`, qualified ids and arbitrary keys. Refuse a duplicate key where the raw object is available. The host decoder expects exact key spellings and one JSON object. The first routing check is the effect and scope. The next is decoding `op` as a string and comparing to the single allowed op `world_history`. Another permitted S1 op is still an invalid history op.

### 2.2 Caller identity and snapshot

Bind the daemon handler alongside S1 to the authenticated `(episodeID, epRoot)` from the workspace registry. The episode id identifies the caller. The worktree root participates in registry binding. Route `worktree` to the existing AILANG handler, `episode` to the S1 handler, `history` to the new handler, and any other scope to the router's typed refusal. S1 already has the first two arms (V10, V17).

Resolve authority **per history call** after wire validation and the follow-config check. Use S1's `readEpisodeStart` to read only the authenticated caller's start record. Give the open, schema inspection and lookup a **2 s sub-budget** of the **3 s history handler budget**, both inside the coordinator's invocation deadline. The current opener's schema queries have no caller context, and SQLite's busy retry can outlast cancellation. For the history read, thread the sub-context through the read-only open and schema queries and set `busy_timeout(0)` in place of any busy-timeout pragmas in the credentials DSN, following the operator read pattern. The history start read makes exactly one attempt with no lock retry. The credentials store uses a rollback journal, not WAL (V25), so a mint committing at the same instant yields `HistoryStartReadRefusal`; the agent may call again. Do the read synchronously, check the sub-context when it returns and prefer the deadline refusal over any late result (V16, V21).

Use the returned `Repo` as an absolute path. Run symlink resolution through an injectable resolver seam, executed under the 2 s authority sub-context via a single-flight worker keyed by path, with at most one in-flight resolution per distinct start path. If the sub-context expires before the worker returns, refuse `HistoryDeadlineRefusal`, discard the late result and do not load a snapshot. Record the resolved directory's slug together with the config-load canonical directory. Every later comparison in the call uses that one resolved value. A nonabsolute path or resolution error is `HistoryRepoCanonicalizationRefusal`. Compare the resolved path exactly with the canonical directories already held in the daemon's follow config, which was normalized at load time. A successful resolution with no configured match is `HistoryRepoNotFollowed` (V20). This check has no cleaned-path fallback.

After resolving the slug, call the daemon's existing `followSnapshot()` once to capture **one** `Publisher.Snapshot()` pointer. Select the accepted partition for that slug and keep that pointer through alias resolution, scan, coverage, freshness and rendering. Refuse `HistoryPartitionUnavailable` if the caller's accepted partition is absent. A newly started or recovered caller can query its already accepted partition immediately, including a stale recovered partition. The episode selector searches only the landed aliases available in that publication (V17–V19).

`contextFor` constructs a handler when the invocation binder builds a fresh registry, including on the first invocation after restart. A preset-backed mint commits the caller's start and credential together before exposing the token. Plain `session new` for a new episode produces a credential without a start record. Thus bind-time reading would still be per invocation on today's path, with no handler context in the constructor, and would put the read ahead of history wire validation and in the path used by other tools. Reading inside the history handler confines the cost to admitted history calls and works from the durable record on restart (V16–V19).

**Conflict surface.** `Open.Episodes` and `Open.Aliases` represent retained display entries subject to retention, capped reads and the 15 s reconcile cadence. The r0 identity map would also wait for that reconcile and could permanently omit a caller beyond the first 10,000 lexicographically ordered starts. For example, an accepted graph can be ready on restart before the first episode reconcile, and steady-state publication can trail a new mint by a polling interval plus reconcile work. S1's direct read uses the episode key, bypasses overlay pagination, and sees the committed record on the first call. The publisher, overlay, cache schema and rollback path need no changes (V16, V18–V19).

### 2.3 Selectors and disclosure

- Scan `KindStep` only. For `row` match `State.Brane` exactly and for `pr` match `State.PR` exactly.
- For `path`, read `partition.Index.LandedFiles[step.Merge]`. Compare exact path strings even in partial lists. A matching path is positive evidence. Use the actual first-parent change, including deletions, and make no rename or directory-prefix inference.
- For `episode`, form the qualified id from the caller partition and the requested local id. Use only a matching `Open.Aliases` entry. Require a commit target qualified to the same partition that resolves to a retained step. A missing, foreign, malformed or unresolved alias yields the same inconclusive result. Never look up or render `Open.Episodes`, `Running`, task text, model, agent, session state, finish details or the target episode's store records. Use the same landed-only rule for the caller's own id. Its own unmerged context remains available under `episode-status` with the separate S1 grant.
- This grant crosses the caller's checkout boundary, as the parent quorum flagged. It exposes other episodes' **merged** work in the caller's repository, including the public-to-that-repository link from a retained episode alias to one merged step. It provides no evidence of whether a missing episode exists, is active, is unmerged or belongs to another repo.

Choose **snapshot-only path lookup with explicit coverage**. V07 establishes a false negative if the tool reports an unqualified empty result. A per-call Git backfill would add subprocess cost and independent Git configuration, ref and timeout behavior to the projection. It would also require reconciling its answers with the pinned snapshot's exact merge semantics. This sprint returns only verified hits from retained evidence, with a machine-readable indeterminate status and mandatory explanation for an incomplete empty lookup. Authority uses one bounded read of the caller's own start record and local symlink resolution. The handler makes no Git calls, network calls or credentials writes.

### 2.4 Success response

| Field | Contract |
|---|---|
| `ok`, `lookup` | `true`, plus `path`, `row`, `pr` or `episode`. |
| `states` | Array of 0–20 steps. Sort by merge timestamp descending, breaking ties by descending position in the partition's state slice. Use parsed Unix seconds rather than RFC 3339 string comparison. Count all indexed hits before cutting the results. |
| Each state | `pr` positive integer or null if absent, `branch` and `title` each wrapped as `{"untrusted_text":"..."}`, `merged_at` UTC RFC 3339, `merge_commit` full hash, `brane_key` canonical row string or null. For a path lookup only, include `matching_landed_paths`, an array containing the one exact matching path as `{"untrusted_text":"..."}`. |
| `total_indexed_matches`, `truncated` | Count of positive indexed matches before the 20 cap, and whether that cap hid any matches. |
| `source` | Caller repo slug and accepted head, `built_at`, `checked_at` and that repo's freshness state (`fresh`, `stale`, `updating`). Use only the captured snapshot. Expose no global generation, cross-repo counts, raw error text or repo filesystem paths. |
| `coverage` | `merge_count`, `oldest_merged_at`, `newest_merged_at` (null times for an empty window), and configured `limit`. The source window is retained first-parent merges at the accepted head. For path only add `file_lists_complete`, `file_lists_partial`, `file_lists_missing` and `file_coverage_complete`. |
| `match_status`, `note` | `matched` for ≥1 indexed hit. Use `indeterminate` for any episode alias miss, any zero-hit path lookup with incomplete file coverage, or any zero-hit lookup on a non-fresh partition. Otherwise use `no_indexed_match` for a miss within the retained window. `note` is `string\|null` (null when `match_status` is `matched` with complete coverage, or `no_indexed_match`). Always include the key. Use null for matched non-path lookups, which have no file coverage field. |

Use the first applicable note in this order. The freshness value stays visible in `source` when an earlier note applies.

| Case | Exact `note` string |
|---|---|
| Episode alias miss | No landed episode alias was resolved in this snapshot. |
| Zero-hit path lookup with incomplete file coverage | File evidence is incomplete. This path may have changed in the retained window. |
| Matched path with incomplete file coverage | File evidence is incomplete. More changes to this path may exist in the retained window. |
| Zero-hit lookup on a stale or updating partition | The accepted index is stale or updating. This lookup may miss changes beyond the accepted head. |

Count file coverage across **all** retained merges whether or not a match is found. A present entry with `truncated == 0` is complete, including a genuinely empty merge with null changes. A present entry with `truncated > 0` is partial even when its changes are null. A missing key is missing evidence for that merge. The counts sum to `merge_count`. Completeness means every retained merge has a complete list. If 156 of 200 are partial and no match is retained, return `states: []`, `match_status: "indeterminate"` and the zero-hit incomplete coverage note. A scoped miss describes only the retained window.

Cap sanitized titles at 200 scalars and branches at 128. Apply the single-line control and nonprintable stripping and token/URL/path redaction of `surface.SanitizeOpenText` (V09). Emit Unicode printable path strings only, within the validated length, in the untrusted wrapper. Keep exact path bytes for matching. Use typed JSON structures with no author-controlled keys, no Markdown interpolation and no whole-state marshal. Mark the wrapper as repository data in the tool description. The cap and allowlist bound the handler JSON below 128 KiB including JSON escaping. Branch and title carry empty wrapped strings when absent. Use a 1 s projection sub-context of the history handler budget for snapshot selection, scan and rendering. Check context at entry, after the authority operations, while scanning and before returning. The local symlink syscall has no context parameter. An expired context yields a refusal without a partial result.

### 2.5 Refusals

At the host boundary use `AilangToolRefusalError{Effect, Op, Why}` in the same `HandlerFailure` envelope as S1 (`episode-context-refusal`, V10). Use stable, path-free `Why` values. At the capsule boundary an invalid call returns the same argument refusal reason in a zero-effect plan. Broker access denials occur before handler execution. Invalid or absent `op` may leave `Op` empty. An unknown op can appear in the typed error only as a fixed rejected-op label. Never echo arbitrary payloads as diagnostics.

| Why | Condition |
|---|---|
| `HistoryScopeRefusal` | Direct invocation of the history handler under the wrong effect or scope. Unknown scopes at the router retain its fixed refusal. |
| `HistoryPayloadRefusal` | Invalid effect object, duplicate key, trailing data, malformed or absent op. |
| `HistoryOpRefusal` | String op outside the history allowlist. |
| `HistoryArgumentsRefusal` | Bad selector cardinality, name, type, syntax or bound. |
| `NoHistoryIndexRefusal` | No follow configuration, including legacy-index-only mode. |
| `HistoryStartReadRefusal` | The read-only open or caller start lookup fails while its context is still live. |
| `HistoryIdentityUnavailable` | The caller's start record is absent, as with a fresh plain `session new` episode. Reconcile does not create a start record. |
| `HistoryRepoCanonicalizationRefusal` | The start repo path is nonabsolute or `filepath.EvalSymlinks` fails. |
| `HistoryRepoNotFollowed` | The caller's repo resolved to a path outside the configured repo set. |
| `HistoryPartitionUnavailable` | Caller repo is followed but its partition has no accepted graph. |
| `HistoryDeadlineRefusal` | The parent context was canceled, or the handler's active deadline (including the store or projection sub-budget) expired. |

## 3. Pure laws and package placement

Put the convention-v2 capsule and the pure laws in `packages/se-tools/se_tools/world_history.ail`. Add one `world-history` row to `packages/se-tools/transitions.json`, with the schemas in §2 and the same output `world` envelope requirement as S1 (V10). The Go code owns snapshot access, decoding, time parsing and response encoding. It implements the pure laws from the package under a drift test that **parses** the actual inline vectors, runs Go against them, and checks named, nonempty counts in both directions. Import no package-local helper into the capsule. Add tests for each input refusal in `main` and for the exact valid plan payload for each selector.

The following module is the checked pure core (V13, V23). The JSON boundary supplies the four 0/1 presence bits, printable Unicode fact and episode alphabet/full-match fact. Use the same episode grammar in both implementations. The Go twin for `rowOk` may use the equivalent anchored regex. Use integer JSON decode, not float conversion, for the PR. The history cap and order apply to the filtered result, and the repo law applies both to partition selection and to alias qualification. `sourceRefusal` orders the source outcomes for a live context. Each stage can stop before performing the next stage's I/O. The handler checks the active context before using an I/O result.

```ailang
module se_tools/world_history

import std/string (length as strLength, startsWith, endsWith, contains, substring)

export func exactlyOne(path: int, row: int, pr: int, ep: int) -> bool ! {}
requires { path >= 0, path <= 1, row >= 0, row <= 1, pr >= 0, pr <= 1, ep >= 0, ep <= 1 }
ensures { result == (path + row + pr + ep == 1) }
tests [((1, 0, 0, 0), true), ((0, 0, 0, 0), false), ((0, 1, 1, 0), false)]
{ path + row + pr + ep == 1 }

export func digitOrEnd(s: string, i: int) -> bool ! {}
requires { i >= 5, i <= 13 }
ensures { result == (strLength(s) <= i || contains("0123456789", substring(s, i, i+1))) }
{
  if strLength(s) <= i then true
  else contains("0123456789", substring(s, i, i+1))
}

export func rowOk(s: string) -> bool ! {}
ensures { result == (startsWith(s, "row-") && strLength(s) >= 5 && strLength(s) <= 14
  && contains("123456789", substring(s, 4, 5))
  && digitOrEnd(s, 5) && digitOrEnd(s, 6) && digitOrEnd(s, 7)
  && digitOrEnd(s, 8) && digitOrEnd(s, 9) && digitOrEnd(s, 10)
  && digitOrEnd(s, 11) && digitOrEnd(s, 12) && digitOrEnd(s, 13)) }
tests [("row-273", true), ("row-9", true), ("row-1000", true), ("row-0273", false),
  ("row-0", false), ("row-2a3", false), ("row-12345678901", false), ("ROW-273", false),
  ("row-1234567890", true), ("row-٢٧٣", false), ("row-", false)]
{
  startsWith(s, "row-") && strLength(s) >= 5 && strLength(s) <= 14
  && contains("123456789", substring(s, 4, 5))
  && digitOrEnd(s, 5) && digitOrEnd(s, 6) && digitOrEnd(s, 7)
  && digitOrEnd(s, 8) && digitOrEnd(s, 9) && digitOrEnd(s, 10)
  && digitOrEnd(s, 11) && digitOrEnd(s, 12) && digitOrEnd(s, 13)
}

export func prOk(n: int) -> bool ! {}
ensures { result == (n > 0 && n <= 2147483647) }
tests [(1, true), (2147483647, true), (0, false), (-1, false), (2147483648, false)]
{ n > 0 && n <= 2147483647 }

export func pathOk(p: string, printable: bool) -> bool ! {}
ensures { result == (printable && strLength(p) >= 1 && strLength(p) <= 512
  && not startsWith(p, "/") && not startsWith(p, "-") && not contains(p, ":")
  && not contains(p, "\\") && not endsWith(p, "/") && not contains(p, "//")
  && p != "." && not startsWith(p, "./") && not endsWith(p, "/.") && not contains(p, "/./")
  && p != ".." && not startsWith(p, "../") && not endsWith(p, "/..") && not contains(p, "/../")) }
tests [(("src/x.ail", true), true), (("a/..b", true), true), (("a/../b", true), false),
  (("a/./b", true), false), (("a//b", true), false), (("/x", true), false),
  (("a:b", true), false), (("a\\b", true), false), (("x", false), false)]
{
  printable && strLength(p) >= 1 && strLength(p) <= 512
  && not startsWith(p, "/") && not startsWith(p, "-") && not contains(p, ":")
  && not contains(p, "\\") && not endsWith(p, "/") && not contains(p, "//")
  && p != "." && not startsWith(p, "./") && not endsWith(p, "/.") && not contains(p, "/./")
  && p != ".." && not startsWith(p, "../") && not endsWith(p, "/..") && not contains(p, "/../")
}

export func sameRepo(caller: string, candidate: string) -> bool ! {}
ensures { result == (caller != "" && caller == candidate) }
tests [(("world", "world"), true), (("world", "other"), false), (("", ""), false)]
{ caller != "" && caller == candidate }

export func resultCount(hits: int) -> int ! {}
requires { hits >= 0 }
ensures { result >= 0 && result <= 20 && result <= hits && (result == 20 || result == hits) }
tests [(0, 0), (19, 19), (20, 20), (21, 20), (2500, 20)]
{ if hits > 20 then 20 else hits }

export func before(at: int, ordinal: int, otherAt: int, otherOrdinal: int) -> bool ! {}
ensures { result == (at > otherAt || (at == otherAt && ordinal > otherOrdinal)) }
tests [((11, 0, 10, 4), true), ((10, 0, 11, 4), false),
  ((10, 4, 10, 3), true), ((10, 3, 10, 4), false), ((10, 4, 10, 4), false)]
{ at > otherAt || (at == otherAt && ordinal > otherOrdinal) }

export func argKeyAllowed(k: string) -> bool ! {}
ensures { result == (k == "path" || k == "row" || k == "pr" || k == "episode") }
tests [("path", true), ("row", true), ("pr", true), ("episode", true), ("repo", false),
  ("base", false), ("Episode", false), ("op", false)]
{ k == "path" || k == "row" || k == "pr" || k == "episode" }

export func opAllowed(op: string) -> bool ! {}
ensures { result == (op == "world_history") }
tests [("world_history", true), ("episode_status", false), ("", false)]
{ op == "world_history" }

export func episodeOk(s: string, asciiGrammar: bool) -> bool ! {}
ensures { result == (asciiGrammar && strLength(s) >= 1 && strLength(s) <= 64) }
tests [(("ep-1", true), true), (("world:episode:x", false), false), (("", false), false)]
{ asciiGrammar && strLength(s) >= 1 && strLength(s) <= 64 }

export func completeFileList(present: bool, omitted: int) -> bool ! {}
ensures { result == (present && omitted == 0) }
tests [((true, 0), true), ((true, 1), false), ((false, 0), false)]
{ present && omitted == 0 }

export func sourceRefusal(follow: bool, readFailed: bool, hasStart: bool, canonical: bool, repo: string, accepted: bool) -> string ! {}
ensures { (result == "NoHistoryIndexRefusal") == (not follow)
  && (result == "HistoryStartReadRefusal") == (follow && readFailed)
  && (result == "HistoryIdentityUnavailable") == (follow && not readFailed && not hasStart)
  && (result == "HistoryRepoCanonicalizationRefusal") == (follow && not readFailed && hasStart && not canonical)
  && (result == "HistoryRepoNotFollowed") == (follow && not readFailed && hasStart && canonical && repo == "")
  && (result == "HistoryPartitionUnavailable") == (follow && not readFailed && hasStart && canonical && repo != "" && not accepted)
  && (result == "") == (follow && not readFailed && hasStart && canonical && repo != "" && accepted) }
tests [((false, false, false, false, "", false), "NoHistoryIndexRefusal"),
  ((false, true, true, true, "world", true), "NoHistoryIndexRefusal"),
  ((true, true, false, false, "", false), "HistoryStartReadRefusal"),
  ((true, false, false, false, "", false), "HistoryIdentityUnavailable"),
  ((true, false, true, false, "world", true), "HistoryRepoCanonicalizationRefusal"),
  ((true, false, true, true, "", false), "HistoryRepoNotFollowed"),
  ((true, false, true, true, "world", false), "HistoryPartitionUnavailable"),
  ((true, false, true, true, "world", true), "")]
{
  if not follow then "NoHistoryIndexRefusal"
  else if readFailed then "HistoryStartReadRefusal"
  else if not hasStart then "HistoryIdentityUnavailable"
  else if not canonical then "HistoryRepoCanonicalizationRefusal"
  else if repo == "" then "HistoryRepoNotFollowed"
  else if not accepted then "HistoryPartitionUnavailable" else ""
}

export func matchStatus(hit: bool, alias: bool, pathIncomplete: bool, fresh: bool) -> string ! {}
ensures { (result == "matched") == hit
  && (result == "indeterminate") == (not hit && (alias || pathIncomplete || not fresh))
  && (result == "no_indexed_match") == (not hit && not alias && not pathIncomplete && fresh) }
tests [((true, false, true, false), "matched"), ((false, true, false, true), "indeterminate"),
  ((false, false, true, true), "indeterminate"), ((false, false, false, false), "indeterminate"),
  ((false, false, false, true), "no_indexed_match")]
{ if hit then "matched" else if alias || pathIncomplete || not fresh then "indeterminate" else "no_indexed_match" }
```

Register the module in `scripts/verify_ail.sh` under `LEG1_MODULES`, `REQUIRED_VERIFIED` (all
fourteen names above), `SE_TEST_MODULES` and `SE_TESTS`. Add the exact named inline-test census
including the 71 law vectors and `main_test_*` to the se-tools total. Update the independent module-allowlist marker in
`host/verifygate/module_manifest_gate_test.go`. The current se-tools test total is 783, and the
16-contract world-kernel check is separately scoped (V14). Keep the kernel at zero changed lines.
The package defines the tool and decision rules. Only the daemon can safely access the authenticated
caller binding and the publisher's immutable snapshot, which is why the reader is host code.

## 4. Threat model

| Risk | Exposure and control |
|---|---|
| Cross-repo leak | Multiple partitions may reuse a PR, row, file path, commit hash or local alias id. Read the bound caller's own start record and strictly resolve its repo against configured directories before selecting a partition. Check the alias target partition again. Return only the caller's source details. A symlink component of the start path that is retargeted after mint to another followed repo changes the caller's partition. Start paths are operator-controlled (preset `repo`, V19–V20) and are not writable from the confined exec profile (V08 deny roots). |
| Other-episode leak | Same-repo landed aliases expose merged work by design. Unmerged targets, unknown ids and foreign targets are observationally identical alias misses. Never use task, model, agent, branch from an open episode, or any session or finish fields. |
| Prompt injection via titles and goals | Titles and landed branch labels are author-controlled. Strip controls and formatting characters, cap, redact familiar secret shapes, and wrap as explicitly untrusted text with a fixed schema. Omit goals and all other charter prose. Treat otherwise valid printable instructions in titles as data. |
| Path traversal and pathspec magic | Reject absolute paths, parent/dot segments, drive prefixes and pathspec magic prefixes. Compare the validated selector literally against retained paths. Only the authenticated start record supplies a path for filesystem resolution. |
| Cost or DoS | Broker budget charges a read. One caller start read gets a 2 s sub-budget, only one partition is scanned, follow bounds apply, and at most twenty fixed-shape rows are encoded. Bound rejected keys and diagnostics. |
| Stale or changing snapshot | Capture once. Expose the caller's accepted head and freshness. A miss on a stale or updating partition is inconclusive. Overlay freshness affects available alias evidence. Caller identity comes from the start record. |
| Absent index or partition | Explicit typed refusal before projection. A legacy index path confers no repo authority. |
| Incomplete landed-file lists | Count partial and missing entries, even if an individual list is null. A positive hit survives partial coverage. A miss is indeterminate when evidence is unavailable. |

## 5. Acceptance

Use a temporary credentials store with real start records and validated follow envelopes. Include a second repo
with colliding PR, row, path and local episode id, a foreign-only sentinel, a same-repo open episode
and a landed alias. Supply one intentionally invalid cross-repo alias through a daemon handler fixture.
No acceptance gate requires a live service, operator repository or attended action.

```sh
go test ./host/daemon -run 'TestWorldHistory|TestWorkspaceReadRouterDispatchesByScope' -count=1
go test -race ./host/daemon -run 'TestWorldHistory(SingleSnapshot|StartBeforeReconcile)' -count=1
go test ./host/store -run 'TestCredentialsReadOnlyContext|TestOpenCredentialsReadOnlyNeverCreates|TestEpisodeStartsUpgradeV2AndAtomicMint' -count=1
go test ./host/coordinator -run 'TestSeTools(PlansAdmittedByPlanLaw|DescriptorCompaction|DescriptorSourceEquality)' -count=1
go test ./cmd/ailang-worldd -run 'TestAgyGatesAdmitWorldHistory|TestEpisodeToolEffectsMatchTheManifest|TestEpisodeStartDefaultGrantsAndAllowedTools|TestSessionNewPresetEqualsDeclaredEffects' -count=1
go test ./cmd/world-publish -run TestSeToolsManifestPublishes -count=1
```

| Test | Fixture and assertion |
|---|---|
| `TestWorldHistoryBoundRepo` | Use `LoadConfig` on a symlinked repo spelling. In separate cases give the caller a canonical path and a symlinked start path and require the same accepted partition. Swap caller A for B with the same request and get only that caller's data. Across all four selectors assert absence of the foreign sentinel, absolute paths and cross-repo status. For an alias lookup use a different local id and assert the reader receives only the bound caller's key. |
| `TestWorldHistoryStartBeforeReconcile` | Publish an accepted partition with no episode overlay, then mint the caller with a real start record. Its first row call succeeds with the expected step before any episode reconcile. Reopen the same credentials store and use the accepted graph recovered from the cache before a reconcile. Require the same row hit and the recovered source freshness. |
| `TestWorldHistoryEpisodePrivacy` | Same-repo landed alias resolves. Open, missing, foreign, qualified and cross-target ids give refusal or the fixed miss appropriate to §2. Assert byte-identical open/unknown/foreign local-id misses on the same snapshot and the exact alias miss note, including on a stale partition. Check the caller's own open id too. |
| `TestWorldHistoryPathCoverage` | Complete empty list, partial list with a hit, null truncated list and missing entry. Withhold a known change and require an indeterminate zero-hit response with the exact incomplete-coverage note, including on a stale partition. Assert the exact matched-incomplete note on a retained hit. Whole map missing is indeterminate for a nonempty merge window. A fresh complete window produces a scoped miss, and complete matches and scoped misses carry an explicit JSON null note. Literal metacharacters, a deleted path and wrong-case query exercise equality. |
| `TestWorldHistoryOrderCap` | At least 21 same-row hits, mixed step/shared states, timestamp skew and a tie. Assert exact ordered merge ids, total indexed hits and cap flag. |
| `TestWorldHistoryText` | Control characters, bidi override, quotes, a URL/token-shaped sentinel, long multibyte title, branch, and hostile brane/open/decision text. Verify exact allowlisted JSON keys, wrappers and caps. |
| `TestWorldHistoryRefusals` | Named subtests below. Use the plain `session new` mint path (`authority.MintBound` with a fresh id) for `no-start` while a healthy followed partition is available. For `repo-symlink-error`, load config and record a canonical repo path, then remove that test directory while retaining the accepted partition. The cleaned spelling still equals the configured path. For `start-read-deadline`, a reader waits for the supplied child context to expire while the parent remains live, then returns an otherwise valid record. Assert the child deadline is ≤2 s and test an earlier parent deadline in a separate arm. Assert one read of the bound id, the exact typed refusal and no snapshot load in these cases. Also cover a live-context open or query error. A valid request on the same fixture is the positive control. |
| `TestCredentialsReadOnlyContext` | On a temporary DB, exercise the history opener against a SQLite lock with the parent live and expect prompt read failure, including when a configured DSN would otherwise enable a busy wait. Cover context cancellation during schema inspection and successful read-only open and query with a live context. Add an arm with a concurrent mint holding the write lock (rollback journal, V25) and assert the documented outcome: exactly one attempt, then `HistoryStartReadRefusal`. |
| `TestWorldHistoryRefusals/repo-resolve-deadline` | The resolver blocks until the child context expires with the parent live. Assert the exact deadline refusal, a child deadline of at most 2 s, no snapshot load and no more than one in-flight worker across N concurrent calls. |
| `TestWorldHistoryBoundRepo/symlink-retarget` | Retarget a symlink component of the start path to another followed repo's directory after mint and pin the documented behaviour (§4): the caller's partition follows the resolved directory. |
| `TestWorldHistorySingleSnapshot` | Swap from A to B after the handler obtains A, with different aliases, coverage, head and freshness. Observe the capture at the daemon handler and assert exactly one load and a consistent A response. Prove a stale or updating miss is indeterminate with the exact freshness note and a stale retained hit carries its freshness and a null note if coverage is complete. |
| `TestWorldHistoryLawDrift` | Parse inline cases from the checked source and run the actual Go predicates. Assert expected vectors for each named law. A Z3 pass alone cannot test the caller binding or accumulator. |
| `TestWorldHistoryMCP` | Fixture publish and tool discovery with default, episode-only, wildcard and history grants. History-only lists this tool only and a valid call costs one unit. Default and unrelated scopes get neither discovery nor a successful direct call. Run the QUICKSTART payload verbatim using a history-only fixture credential minted with a start record. On a plain history-only credential for a fresh episode, assert the missing-start reason traverses the MCP error envelope. Assert the one-unit budget cannot be overspent. |
| `TestAgyGatesAdmitWorldHistory` | Execute both staged gate copies with the new tool name and an unlisted control. The manifest mirror test covers claude. Trial shared vectors and a real fixture `tools/list` cover Codex. |

Mutate one branch at a time against the named test and run a pristine control. A red build or a fixture
setup failure does not kill a mutant. For grouped input faults, apply each listed bypass independently.

| Mutation | Test and assertion that must turn red |
|---|---|
| Send `history` to S1, or fall through for an unknown scope | `TestWorkspaceReadRouterDispatchesByScope` exact handler marker or typed router refusal |
| Skip direct handler effect check, or skip its scope check | `TestWorldHistoryRefusals/scope-effect`, `/scope-scope` |
| Accept non-object, duplicate, trailing data, missing op, or non-string op | `TestWorldHistoryRefusals/payload-object`, `/payload-duplicate`, `/payload-trailing`, `/payload-op-missing`, `/payload-op-type` respectively |
| Accept S1 op or empty op string | `TestWorldHistoryRefusals/op` |
| Admit zero selectors, or two selectors | `TestWorldHistoryRefusals/args-none`, `/args-multiple` |
| Admit unknown/reserved key, null, or a wrong JSON type | `TestWorldHistoryRefusals/args-key`, `/args-null`, `/args-type` |
| Relax row decimal syntax, episode grammar, or PR integer decoding | `TestWorldHistoryRefusals/args-row`, `/args-episode`, `/args-pr-integer` |
| Relax the lower or upper PR bound | `TestWorldHistoryRefusals/args-pr-zero`, `/args-pr-over-max` |
| Drop each path-locality check in turn | `TestWorldHistoryRefusals/args-path` with a distinct vector per check, including Windows roots, pathspec magic, controls and 513 scalars |
| Fall back to an offline index or turn absent follow config into an empty success | `TestWorldHistoryRefusals/offline`, `/no-index` |
| Guess authority from the worktree or the only available partition when a plain mint has no start | `TestWorldHistoryRefusals/no-start` exact missing-start refusal before snapshot |
| Fold a live-context store error into missing identity | `TestWorldHistoryRefusals/start-read-error` exact store refusal before snapshot |
| Accept `filepath.Clean` when `EvalSymlinks` fails | `TestWorldHistoryRefusals/repo-symlink-error` exact canonicalization refusal before snapshot |
| Call `EvalSymlinks` inline without the sub-context | `TestWorldHistoryRefusals/repo-resolve-deadline` exact deadline refusal, no snapshot load, single in-flight worker |
| Retry the start read on a lock, or wait without bound | `TestCredentialsReadOnlyContext` concurrent-mint arm: exactly one attempt and `HistoryStartReadRefusal` |
| Compare the unresolved start spelling or raw configured spelling | `TestWorldHistoryBoundRepo` exact partition and row hit for the start and config symlink cases |
| Gate authority on a follow reconcile or on a caller entry in the overlay | `TestWorldHistoryStartBeforeReconcile` exact row hit with no overlay, before the first reconcile and after recovery |
| Pass only the parent context to the start reader, or use a late result after the store deadline | `TestWorldHistoryRefusals/start-read-deadline` child deadline bound and exact deadline refusal before snapshot |
| Use the legacy schema queries or restore SQLite busy waits in the history opener | `TestCredentialsReadOnlyContext` cancellation during schema inspection and prompt SQLite lock failure |
| Substitute a configured repo for the successfully resolved but unconfigured start path | `TestWorldHistoryRefusals/repo-not-followed` |
| Substitute a neighbor when the caller's partition is unavailable | `TestWorldHistoryRefusals/partition-unavailable` |
| Return partial or empty success on cancellation | `TestWorldHistoryRefusals/deadline` with an expired context and an in-scan cancellation |
| Search an extra partition, let input select a partition, or read the requested alias's start | `TestWorldHistoryBoundRepo` exact per-caller rows, foreign sentinel check and recorded start lookup key |
| Skip alias target repo check, or return an open episode | `TestWorldHistoryEpisodePrivacy` cross-target miss and open/unknown equality |
| Treat a partial or missing file list as complete | `TestWorldHistoryPathCoverage` exact counts and indeterminate miss |
| Drop positive hits from partial lists, or implement glob/prefix matching | `TestWorldHistoryPathCoverage` exact literal hits |
| Reverse chronology, drop the tie-break or use index position as primary order | `TestWorldHistoryOrderCap` ordered merge ids |
| Remove cap, omit total, or suppress the cap flag | `TestWorldHistoryOrderCap` cardinality, total and flag |
| Skip sanitization, wrapper or text cap, or marshal the raw state | `TestWorldHistoryText` controls, wrappers, lengths and field allowlist |
| Reload snapshot, report fresh on stale data, or describe a stale miss as complete | `TestWorldHistorySingleSnapshot` load count and source/miss assertions |
| Omit `note`, encode an empty string in place of null, swap note precedence, or substitute each fixed string in turn | `TestWorldHistoryEpisodePrivacy`, `TestWorldHistoryPathCoverage` and `TestWorldHistorySingleSnapshot` exact JSON notes in the alias, incomplete hit, incomplete miss, freshness miss and explicit-null cases |
| Change access or declared scope to `worktree` or `episode`, change cost, or add default grant | `TestWorldHistoryMCP` exact scope census, spent-unit and access assertions |
| Delete one agy gate entry or mis-scope the claude mirror | `TestAgyGatesAdmitWorldHistory` and `TestEpisodeToolEffectsMatchTheManifest` respectively |
| Delete one vector or change a vector without changing Go | `TestWorldHistoryLawDrift` identity or expected-value assertion |
| Remove a required contract or inline test with its implementation intact | Pinned gate must reject the missing named contract or test. Inject a missing-manifest module mutation as a separate membership test. |

## 6. Files, collision surface and sprint

| Files | Change and collision surface |
|---|---|
| `packages/se-tools/{transitions.json,se_tools/world_history.ail}` | One descriptor and capsule. Shared manifest is a collision point for se-tools additions. |
| `host/daemon/{world_history.go,world_history_test.go,world_history_law_drift_test.go,episode_context.go,episode_start.go,workspace.go,daemon.go}` | Companion handler and tests, scope arm in the S1 router, binding in workspace/daemon and a bounded read-only open option in the shared start accessor. Registry wiring is shared by every workspace tool. |
| `host/store/{credentials.go,credentials_test.go}` | Context-aware read-only open and schema inspection for history, using the existing read-only DSN and shared schema validation. Preserve the existing opener's behavior for other callers. |
| `cmd/ailang-worldd/{episode.go,mcp_stdio.go,hosts_awareness.go}` | Add scoped `worldToolAccess` row for claude, both agy allowlists, and a shared World tool-map line for Codex/agy. Discovery remains broker-filtered. |
| `cmd/ailang-worldd/{episode_test.go,mcp_stdio_test.go,cliwalk_e2e_test.go,session_new_test.go}` | Mirror pins, full/default census, grants and gate execution. Update the full list and add a history-only arm. Keep the existing default, skills-only and episode-only assertions. |
| `cmd/world-publish/setools_manifest_test.go`, `host/daemon/setools_{descriptor,e2e}_test.go`, `host/coordinator/setools_{descriptor,package}_test.go` | Full manifests/censuses, per-tool schema and plan cases. The new path predicate has a deliberately tighter contract. Update the shared-core fixture's applicability explicitly. |
| `scripts/verify_ail.sh`, `host/verifygate/module_manifest_gate_test.go` | Module membership and named contracts/tests. Shared gate manifests are a high collision point. |
| `.github/workflows/ci.yml` | Require an executed real-binary `TestWorldHistoryMCP` beside the S1 tests (V14). |
| `scripts/floor/test_arms.py`, `scripts/trial/{trial.py,test_trial.py,testdata/launch_vectors.json}` | Floor extension set and exact scope/cost assertion. Sync shared launch vectors and the Python tool map. Keep 401 semantics: no episode identity line or id. Keep the floor's eight-tool arm. |
| `docs/QUICKSTART.md` | One tool-map line and a runnable preset-backed episode start and MCP call using a followed fixture repo with an accepted partition. Show an incomplete path result and how to interpret it. |

S1 census pins observed in V11 and V14 include `TestSeToolsManifestPublishes`,
`TestSeToolsDescriptorCompaction`, `TestSeToolsDescriptorLiveExactEight` (stale name, full
published list), `TestSeToolsMCPEndToEnd`, `TestCLIAgainstSeToolsDaemon`,
`TestEpisodeStartDefaultGrantsAndAllowedTools`, `TestSessionNewPresetEqualsDeclaredEffects` and
the floor extension-set test. Move the published assertions to 17 and keep default assertions at 12.
Keep the episode-only two-tool and skills-only two-tool censuses. Give the fixture for a full
17-tool listing a history grant without adding one to the default preset.

One sprint, three milestones:

1. Package laws, descriptor row and gate manifests. Run the pinned verify gate and the coordinator
   plan/schema tests with a fixture effect binder.
2. Bounded caller start read, strict repo resolution, handler and scope router. Run host tests,
   refusal and projection mutants, and race checks. Exercise fresh starts before reconcile,
   recovered publications, two repos and partial evidence.
3. Harness mirrors, publication/default censuses and QUICKSTART. Run all gates below, including
   both Python suites. In a fixture, execute the documented MCP request body with a credential
   minted with an explicit history grant and its start record. Show scope, effect cost and response.

```sh
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang"
export WORLD_PKG_AILANG_BIN="$AILANG_BIN"
./scripts/verify_ail.sh
go build ./... && go test ./...
python3 -m unittest discover -s scripts/floor -p 'test_*.py'
python3 -m unittest discover -s scripts/trial -p 'test_*.py'
```

Follow the S1 QUICKSTART pattern (V19). Use a launch preset whose repo has an accepted follow
partition and add this entry to its `grants` array. A changed standing allowance preset requires
attended re-approval.

```json
{"effect":"Workspace.Read","scope":"history","budget":20}
```

Run `ailang-worldd episode start --preset "$HISTORY_PRESET" "$HISTORY_EPISODE"` with a fresh
episode id. Set `HISTORY_SESSION` to the token file printed by the command and `WORLD_ADDR` to
that daemon's HTTP address. The fixture must include `row-273` in the accepted partition.
The call can run as soon as the token is available. For automated verification, mint the
fixture credential with `MintStarted` and the followed repo in its start record.

```sh
curl -sS "$WORLD_ADDR/mcp/" -H "Authorization: Bearer $(cat "$HISTORY_SESSION")" \
  -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' \
  --data '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"world-history","arguments":{"row":"row-273"}}}'
```

The Python suites are CI steps (V14). The attended land path after merge is to republish
`world-publish transitions --store … --manifest packages/se-tools/transitions.json` against
the live registry and restart the daemon with the verified binary. Follow the operator workflow
for confirmation and verify a single opt-in history call afterward. That deployment is outside
the sprint's gates (V15).

## 7. Deferred

- Phase 3 messages remains parked on D-WORLD-142 (V01).
- Decisions, approval trails and rig facts are deferred. The measured follow snapshots have
  no decisions and the offline decision validator leaves text unconstrained (V03–V04).
- No full-history/path backfill, pagination, raw Git, other-repo selector, open-episode sharing,
  or change to default grants in S2.

## 8. Verification Log

Commands ran from the detached checkout unless noted. Selected output lines are recorded below.
The r0 temporary files in V05, V08 and V13 were created under `/tmp/world-history.w4M9Mw`.
V16 onward records the r1 rechecks at `808fda45`. The implementation and acceptance gates in
§§5–6 are future sprint work.

### V01–V04 — Base, mapping and index content

| ID | Exact command | Observed output |
|---|---|---|
| V01 | `git symbolic-ref --quiet --short HEAD` then `git rev-parse --short HEAD` and `git rev-parse --short origin/dev` | Symbolic ref exits 1 with no branch; both revision commands print `1c9a13a4`. |
| V01 | `git show --stat --oneline 51b5e804` and `rg -n 'D-WORLD-142\|ROW 273.*S1 LANDED' design_docs/world-mission.md` | Merge pull request #812, 39 changed files. Charter line 1109 marks D-WORLD-142 OPEN. The iteration 479 status records S1 landed and S2 next. |
| V02 | `rg -n 'canonicalRepo\|byPath\|RepoID: byPath' host/daemon/surface_follow_episodes.go` and `sed -n '42,50p' host/daemon/surface_follow_episodes.go` | Lines 44, 99–122 resolve start paths with `filepath.EvalSymlinks` (clean fallback) and set `RepoID: byPath[canon]`. |
| V02 | `sed -n '148,190p' host/surfacefollow/config.go`, `rg -n 'repoSlug\|len\(ix.Repos\)\|total > MaxStates' host/surface/follow.go` and `rg -n 'ReasonNoRepo\|start.RepoID == ""' host/surface/follow_open.go host/surfacefollow/overlay.go` | Config requires unique canonical directories through symlinks and unique ids. `^[a-z][a-z0-9-]{0,31}$`, 1–4 partitions, summed states bounded. Empty RepoID branch increments `Unconfigured` and a live one gets `ReasonNoRepo = "repo not configured"`. |
| V02 | `rg -n 'surfaceIndex :=\|surfaceFollow :=\|mutually exclusive\|SurfaceIndex:' cmd/ailang-worldd/main.go` | Lines 586–587 bind a generated file or follow config, 668 rejects both together, 693 passes distinct config fields. |
| V03 | `rg -n 'AttachRig\(' cmd host --glob '!**/*_test.go'` and `rg -n 'AttachRig\|surface.Build\|withLandedFiles' host/surfacefollow/collect.go cmd/ailang-worldd/surface_index.go` | Only non-test call is `surface_index.go:268` in the offline rig branch. Definition at `episodes.go:379`. Positive follow controls are `surface.Build` at collector line 243 and `withLandedFiles` at 192 and 254. |
| V03 | `rg -n 'func decisionsOf\|Text: fmt.Sprintf' host/surface/episodes.go` and `sed -n '193,207p' host/surface/validate.go` | Lines 597, 605, 616 use “round %d: %d/%d graders”, “%d plan + %d handler refusals” and “merged #%d”. The complete validation loop checks Step, Actor, Kind and parses At. It contains no Text validation. |
| V03 | `sed -n '77,105p;139,158p;180,213p;267,313p' host/surface/surface.go` | `Brane{Key,Row,Title,Name,Goal}` and `State{Title,At,PR,Brane,Merge,Branch}`. The first nonblank line of merge body becomes `capHuman(..., 200)` for a recognized PR. `BraneOf` uses positive `Atoi` and `"row-" + strconv.Itoa(row)`. Build emits a PR step followed by the shared merge, with shared At. |

V04 cache census. The decision count has positive controls in the same read.

```sh
python3 - <<'PY'
import glob,json,os
for f in glob.glob(os.path.expanduser('~/.ailang/world/surface-follow/index-*.json')):
  d=json.load(open(f))
  print(os.path.basename(f),os.path.getsize(f),d['schema'])
  for p in d['repos']:
    i=p['index']; s=[s for s in i['states'] if s['kind']=='step']; fs=i.get('landed_files',{})
    print(p['id'], 'states', len(i['states']), 'step_titles',sum(bool(x.get('title')) for x in s), '/',len(s),
          'brane_text',sum(bool(b.get('title') or b.get('name') or b.get('goal')) for b in i['branes']),
          'decisions',len(i.get('decisions',[])), 'files_entries',len(fs),
          'null',sum(x['changes'] is None for x in fs.values()),
          'partial_nonnull',sum(x['changes'] is not None and x.get('truncated',0)>0 for x in fs.values()),
          'omitted_merges',len(s)-len(fs),
          'truncated_merges',sum(x.get('truncated',0)>0 for x in fs.values()),
          'complete_merges',sum(x.get('truncated',0)==0 for x in fs.values()),
          'retained_paths',sum(len(x['changes'] or []) for x in fs.values()))
  o=d.get('open') or {}; print('open',o.get('status'),'aliases',len(o.get('aliases',[])))
PY
```

```text
index-8ee8fbc356295d30.json 286604 world/surface-follow-index/v1
world states 400 step_titles 200 / 200 brane_text 11 decisions 0 files_entries 200 null 154 partial_nonnull 2 omitted_merges 0 truncated_merges 156 complete_merges 44 retained_paths 501
ailang-parse states 224 step_titles 110 / 112 brane_text 0 decisions 0 files_entries 112 null 69 partial_nonnull 0 omitted_merges 0 truncated_merges 69 complete_merges 43 retained_paths 540
open complete aliases 3
```

### V05–V08 — Cost, missing-path witness and exec visibility

V05 source command
`rg -n 'atomic.Pointer\|Readers capture\|func .*Snapshot\|current.Store' host/surfacefollow/publish.go`
and `sed -n '45,69p;251,312p' host/surfacefollow/publish.go` and
`sed -n '19,47p' host/daemon/surface_follow_model.go`.
Observed immutable comment at 55–56, `current atomic.Pointer[Snapshot]` at 98, `Snapshot()`
at 207 returning `current.Load()`, swaps at 149 and 420, and the model's injected-or-publisher read.
Publisher status sets `stale` on a retained partition's failure, `updating` when accepted head
differs from the observed head, and `fresh` otherwise.

V05 benchmark command uses a standalone stdlib-only harness. Decode the cached World partition,
keep its 200 file entries and 501 paths, then extend its step/shared pattern to 5,000 states with
new unindexed merge ids. The hot loops compare exact paths and count incomplete maps, or compare the
row and PR. Capture the count in a sink; exclude fixture setup, sorting, rendering and broker cost.

```sh
HISTORY_CACHE=$(find "$HOME/.ailang/world/surface-follow" -name 'index-*.json' -print | head -1) GOCACHE="$HOME/.cache/ailang-mission-go" go test -run '^$' -bench BenchmarkScan -benchmem -benchtime=250ms -v /tmp/world-history.w4M9Mw/scan_test.go
```

Observed `states=5000 indexed_merge_entries=200` on darwin/arm64 Apple M4 Max.
`BenchmarkScan/path-16 25942 ns/op 0 B/op 0 allocs/op`.
`BenchmarkScan/row-pr-16 5592 ns/op 0 B/op 0 allocs/op`. PASS.

V06 commands:
`rg -n 'MaxStates\|LandedFiles' host/surface/surface.go`,
`rg -n 'LandedFiles\|surface.Build\|--first-parent' host/surfacefollow/collect.go host/surfacefollow/publish.go`,
`sed -n '16,118p' host/surfacefollow/landed_files.go` and
`sed -n '340,384p' host/surfacefollow/publish.go`.
Observed `MaxStates = 5000`. Collector uses `log --first-parent --merges`. Landed files walk
states in descending index order, select `KindShared`, invoke bounded `show --diff-merges=first-parent`
with external diff and textconv off, then decrement the shared `128 << 10` budget. Rejected paths
increment `Truncated`. Publisher can drop the entire landed map before rejecting an oversized graph.

V07 compare the cache's misses against the actual first-parent change. This command prints a
positive Git witness for a merge whose changed file is absent from every retained path list.

```sh
python3 - <<'PY'
import glob,json,os,subprocess
f=glob.glob(os.path.expanduser('~/.ailang/world/surface-follow/index-*.json'))[0]
p=next(p for p in json.load(open(f))['repos'] if p['id']=='world')
files=p['index']['landed_files']
retained={c['path'] for f in files.values() for c in f['changes'] or []}
for m in reversed(p['index']['states']):
    if m['kind']!='shared' or not files[m['id']].get('truncated'): continue
    raw=subprocess.check_output(['git','diff','--no-ext-diff','--no-textconv','--no-renames','--name-only','-z',m['id']+'^1',m['id'],'--'])
    missing=[p for p in raw.decode().strip('\0').split('\0') if p and p not in retained]
    if missing:
        print(m['id'], 'PR', m.get('pr'), 'path', repr(missing[0]), 'retained_hits',0,'merge_truncated',files[m['id']]['truncated'])
        break
PY
```

Observed `452705eab278898d493e02e70afedd7bb88fb92a PR 761 path 'design_docs/planned/w-app-ai-actions.md' retained_hits 0 merge_truncated 2`.

V08 source commands `sed -n '58,153p' host/broker/exec_settings.go`,
`sed -n '677,719p' host/broker/exec_startup.go`, `sed -n '440,454p' host/broker/handlers_exec.go`,
and `rg -n 'literal-pathspecs\|no-ext-diff\|no-textconv' host/broker/worktree_diff.go`.
Observed read denies for operator home, state and workspace root, with worktree/cache/profile roots
as read exceptions. Network domains list is empty. The startup read-root gate checks ancestors and
paths inside state/workspace. The host command goes through SRT. The S1 patch runner passes
`--literal-pathspecs`, `--no-ext-diff` and `--no-textconv`.

```sh
PIN_SRT=$(find "$HOME/.ailang/world/archive/exec-sandbox" -path '*/sandbox-runtime/dist/cli.js' -print | head -1)
node -p 'require(process.argv[1]).version' "$(dirname "$(dirname "$PIN_SRT")")/package.json"
SRT_MAC="$(dirname "$PIN_SRT")/sandbox/macos-sandbox-utils.js" EP_SETTINGS="$HOME/.ailang/world/exec/world-agy-interactive-2611261006.ailang-world.srt.json" node /tmp/world-history.w4M9Mw/exec_probe.mjs
```

The probe resolves `.git` and its `commondir` against the recorded deny/allow roots. It passes
the recorded read lists into SRT's macOS wrapper generator directly, without its CLI/proxy.
It compares an unsandboxed `/usr/bin/git show -s --format=%b 51b5e804` with that command and
`/bin/test -r .git` under the generated sandbox. Output:

```text
0.0.78
gitdir_under_denied_root true gitdir_allow_exception false
commondir_under_denied_root true commondir_allow_exception false
read_allow_count 5 worktree_has_git_pointer true
raw rc=0 row 273 S1: episode-status / workspace-diff read tools under Workspace.Read/episode
sandbox worktree file rc=71 sandbox-exec: sandbox_apply: Operation not permitted
sandbox git rc=71 sandbox-exec: sandbox_apply: Operation not permitted
```

The nested sandbox result measures a slot restriction. The conclusion about the episode's Git
read is an inference from its measured settings. A live confined Git result remains unverified.

### V09–V12 — Aliases, S1 contract, census and reconciliation

| ID | Exact command | Observed output |
|---|---|---|
| V09 | `sed -n '112,128p;232,272p' host/surfacefollow/overlay.go`, `rg -n 'EpisodeGrammar\|trepo != repo\|SanitizeOpenText\|IsControl\|IsPrint' host/surface/follow_open.go` | `matchesStep` accepts step commit or PR plus branch. Retention gate precedes alias creation. Alias target uses start RepoID, and validator requires equal target repo and landed step. Episode regex at 54; sanitizer at 141 strips or collapses controls and nonprintable text, then redacts and caps. |
| V10 | `cat host/daemon/episode_context.go`, `rg -n 'contextFor\|workspaceReadRouter' host/daemon/workspace.go host/daemon/daemon.go` and `sed -n '21,32p' host/broker/decide.go` | Constructor captures `d, episodeID, epRoot`. Router dispatches worktree and episode and refuses default. Handler requires an object/string op and switches over `episode_status` and `workspace_diff` only. Typed broker refusal wraps as `FailEpisodeContext`. 10 s store and 30 s diff budgets. EffectRequest carries Effect, Scope, Cost, Now. |
| V10 | `rg -n 'scopeMatches\|world_grants' host/broker/{decide,skills_read}.go`, `rg -n 'FailEpisodeContext' host/broker/failure.go`, `sed -n '1087,1185p' packages/se-tools/transitions.json`, and `rg -n '"op"\|world/effect-plan/v1' packages/se-tools/se_tools/{episode_status,workspace_diff}.ail` | Exact scope equality; skill frontmatter refusal for `world_grants`. `FailEpisodeContext = "episode-context-refusal"`. Both manifest rows use cost 0 for access and 1 for the episode effect, with output requiring `world`. Capsules emit the plan tag and payload `op`. |
| V11 | `git show 64fdd314:packages/se-tools/transitions.json \| python3 -c 'import json,sys; print(len(json.load(sys.stdin)))'` and same command with `51b5e804`; `python3 -c 'import json,collections; print(collections.Counter(x["access"]["scope"] for x in json.load(open("packages/se-tools/transitions.json"))))'` | 14 before S1, 16 after. Current `worktree: 12, skills: 2, episode: 2`. |
| V11 | `rg -n 'episode-status' cmd/ailang-worldd host scripts docs/QUICKSTART.md`, `sed -n '149,164p' cmd/ailang-worldd/session_new.go`, `sed -n '377,419p' cmd/ailang-worldd/episode_test.go`, `sed -n '18,55p' host/daemon/setools_descriptor_test.go` | Both agy gates and Go/Python context text match S1 names. `worldToolAccess`, launch vectors and QUICKSTART carry S1. `sePresetGrants` has 10 worktree grants. Episode test compares default, plus skills, published, and episode-only lists. Daemon descriptor test builds fully granted `tools/list` and compares `seToolNames`. |
| V12 | `sed -n '67,137p' host/daemon/surface_follow_episodes.go`, `rg -n 'MaxOverlayStarts\|OverlayTimeout' host/surfacefollow/overlay.go`, `sed -n '163,185p' host/surfacefollow/follower.go` and `sed -n '145,151p;223,234p;385,422p' host/surfacefollow/publish.go` | Read-only credentials, paged start facts with resolved RepoID, start cap 10,000 and reconcile 10 s. Publisher initializes from recovered partitions, retains success facts on episode read failure with a failed marker, and on publication failure rolls back to accepted partitions and old overlay. |

### V13–V15 — Language check, gates and attended land

V13. Before authoring the sketch, read the output of the pinned `ailang prompt` (3,052 lines,
including stdlib string functions, exact JSON integer constructors, contracts and test syntax).

```sh
SKETCH_DIR=/tmp/world-history.w4M9Mw
export AILANG_STATE_DIR="$SKETCH_DIR/state" AILANG_CACHE_DIR="$SKETCH_DIR/cache"
"$HOME/.pinned-ailang/v0.64.1/ailang" prompt > "$SKETCH_DIR/prompt.txt"
"$HOME/.pinned-ailang/v0.64.1/ailang" version
"$HOME/.pinned-ailang/v0.64.1/ailang" check "$SKETCH_DIR/world_history.ail"
"$HOME/.pinned-ailang/v0.64.1/ailang" verify --strict "$SKETCH_DIR/world_history.ail"
"$HOME/.pinned-ailang/v0.64.1/ailang" test --format json "$SKETCH_DIR/world_history.ail" > "$SKETCH_DIR/inline.json"
python3 -c 'import json,sys,collections; d=json.load(open(sys.argv[1])); print(dict(collections.Counter(t["status"] for t in d["tests"])),d["failed_tests"],d["skipped_tests"],d["vacuous_skips"])' "$SKETCH_DIR/inline.json"
```

Observed v0.64.1 (`f43d12e`), check “No errors found!” and expected relaxed `MOD010` for the
temporary path. Z3 4.16.0 verified all 14 exported laws. Named inline results
`{'pass': 68} 0 13 0`. The 13 skips are generated contract properties, separate from the
68 named cases. V23 checks the revised sketch.

| ID | Exact command | Observed output |
|---|---|---|
| V14 | `rg -n 'LEG1_MODULES\|REQUIRED_VERIFIED\|SE_TEST_MODULES\|EXACT_(SE_TESTS\|TOTAL_VERIFIED)\|episode_status' scripts/verify_ail.sh host/verifygate/module_manifest_gate_test.go` and `sed -n '440,477p;834,878p' scripts/verify_ail.sh` | Module membership and independent marker include S1. Contract check demands named verified results. Per-module named-test manifest includes S1, total 783. World-only aggregation expects 16 verified identities. |
| V14 | `rg -n 'unittest discover -s scripts/(floor\|trial)\|EpisodeContext' .github/workflows/ci.yml` and `rg -n 'def test_the_served_tools\|def test_launch_shared_vectors\|assertNotIn' scripts/floor/test_arms.py scripts/trial/test_trial.py` | CI runs both Python suites at 455 and 459 and named S1 E2E cases at 601–603. Floor extension census at 66, trial shared vectors at 254 and 401 episode id assertion at 323. |
| V14 | `rg -n 'func Test\|cli(Default)?SeToolNames\|seToolNames\|descriptorAddedIDs' cmd/world-publish/setools_manifest_test.go cmd/ailang-worldd/{cliwalk_e2e_test,episode_test,session_new_test}.go host/{daemon/setools_descriptor_test,daemon/setools_e2e_test,coordinator/setools_descriptor_test,coordinator/setools_package_test}.go` | Publication test compares expected ids/effects. CLI checks full list at 204 and default at 232. Daemon E2E compares published ids at 241. Live descriptor test uses the same full census; coordinator has a separate `descriptorAddedIDs` list plus exact schema/plan expectations. |
| V15 | `rg -n 'world-publish transitions.*manifest\|episode-status\|workspace-diff' docs/QUICKSTART.md` and `rg -n 'ROW 273.*S1 LANDED' design_docs/world-mission.md \| cut -c1-174` | QUICKSTART uses `transitions --store … --manifest` and has S1 MCP payloads at 996 and 999. The iteration 479 charter entry records attended republish and daemon restart. |

### V16–V21 — r1 authority, mint paths and deadline

| ID | Exact command | Observed output |
|---|---|---|
| V16 | `git rev-parse --short HEAD` and `git diff --name-only 1c9a13a4 808fda45` | `808fda45`. Only `design_docs/planned/w-agent-world-history.md` differs between the two commits. |
| V16 | `rg -n 'episodeStoreBudget\|readEpisodeStart\|start == nil\|WithTimeout' host/daemon/episode_context.go`, `nl -ba host/daemon/episode_start.go` and `nl -ba host/store/episode_starts.go \| sed -n '15,27p;80,100p'` | S1 status has the 10 s store context at 139 and reads `h.episode` at 145. Diff reads `h.episode` at 229 under its diff budget and refuses an absent start at 234. Accessor lines 13–26 open read-only, return `nil, nil` for no credentials path or file, and call `EpisodeStart(ctx, episode)`. Store line 25 has `Repo string` with JSON key `repo`. Line 89 is the keyed context-aware query. No row returns `nil, nil`. |
| V17 | `nl -ba host/projection/mcp.go \| sed -n '37,44p;123,132p'`, `nl -ba host/coordinator/coordinator.go \| sed -n '325,336p'`, `nl -ba host/daemon/daemon.go \| sed -n '868,872p;909,916p;988,997p'` and `nl -ba host/daemon/workspace.go \| sed -n '601,614p;628,633p;694,712p'` | MCP resolves Authorization and dispatches with `binding.EpisodeID`. The coordinator builds the binder for this invocation at 332. The daemon builds a fresh registry at 993. Registry resolves the actual episode directory and invokes the constructor at 629. The constructor at 870–872 captures episode id and root and takes no context. It runs on invocation binding, including after daemon restart. |
| V17 | `sed -n '37,73p' host/daemon/surface_follow.go`, `sed -n '22,28p' host/daemon/surface_follow_model.go` and `nl -ba host/surfacefollow/publish.go \| sed -n '141,150p;183,197p;205,207p;292,305p'` | Boot loads canonical config and constructs a publisher. Publisher recovers validated partitions matching configured id and branch, marks them with the restart failure and stores a snapshot with `Open == nil`. Recovery establishes accepted partitions before the follower runs. `followSnapshot()` uses the daemon fixture seam if configured. Its production path calls `Snapshot()`, a single atomic load. |
| V18 | `rg -n 'PollInterval\|startReconcile\(' host/surfacefollow/{collect,follower}.go`, `sed -n '169,193p;235,262p' host/surfacefollow/follower.go` and `rg -n 'MaxOverlay(Page\|Starts)\|ORDER BY episode' host/store/surface_follow_reads.go host/daemon/surface_follow_episodes.go host/surfacefollow/overlay.go` | Reconcile starts at follower boot and at each 15 s timer tick, with one queued repeat if a reconcile is already running. A separate 10 s sub-context bounds each reconcile. Starts are lexicographic via `ORDER BY episode`, page size 500, with the read stopping at 10,000 starts. The SQL witness below shows an immediately readable start that the overlay omits. |
| V18 | `sed -n '19,29p;228,282p;355,368p' host/surfacefollow/overlay.go` and `sed -n '221,234p;392,421p' host/surfacefollow/publish.go` | Overlay admission applies retention before it constructs either a landed alias or a qualified open episode. Ended retention is seven days, with live, blocked and PR-window exceptions. `SinkEpisodes` keeps the prior facts on a failed read and sets the failure marker. On candidate failure the publisher rebuilds with the old accepted partitions and `old.Envelope.Open`. The r0 map-clear path was proposed only. r1 removes it. |
| V19 | `nl -ba cmd/ailang-worldd/session_new.go \| sed -n '217,226p;540,581p;673,687p'`, `nl -ba cmd/ailang-worldd/episode.go \| sed -n '303,306p;402,417p'` and `nl -ba cmd/ailang-worldd/episode_preset.go \| sed -n '259,262p;299,304p;323,331p;393,404p'` | Plain `session new` prepares and provisions without a start and takes the `sessionMint` arm. The non-launch-preset episode start also provisions without setting a start. The named launch-preset route sets a start containing the preset repo, takes preset grants and provisions before printing the session file. It refuses separate `--grant` overrides. |
| V19 | `rg -n 'sessionMint = ' cmd/ailang-worldd/session_new.go`, `nl -ba host/authority/mint.go \| sed -n '43,52p;169,184p'`, `nl -ba host/store/credentials.go \| sed -n '477,521p'` and `nl -ba docs/QUICKSTART.md \| sed -n '980,1005p'` | `sessionMint` is `MintBound`, which passes a nil start. `MintSessionWithStart` commits the credential and optional start in one transaction before the token is returned. S1 QUICKSTART adds the grant to the preset, starts a fresh episode, and uses the printed token file for MCP. |
| V19 | `sed -n '415,437p' cmd/ailang-worldd/preset.go`, `sed -n '727,746p' cmd/ailang-worldd/session_new.go` and `sed -n '510,535p' cmd/ailang-worldd/session.go` | Explicit preset grants are parsed through `sessionNewGrants`. `parseGrant` accepts a nonempty effect and scope with a nonnegative budget, so `Workspace.Read=history:20` needs no parser change. |
| V20 | `nl -ba host/daemon/surface_follow_episodes.go \| sed -n '42,50p'`, `nl -ba host/surfacefollow/config.go \| sed -n '156,181p'` and `nl -ba cmd/ailang-worldd/preset.go \| sed -n '136,149p;454,457p'` | Existing display helper returns `filepath.Clean(p)` when symlink evaluation fails. Config requires an absolute path, successful symlink evaluation and a unique canonical directory, then assigns that directory to `r.Repo`. Preset repo path expansion ends in `filepath.Abs`. |
| V21 | `rg -n 'invokeDeadline =' host/daemon/daemon.go`, `nl -ba host/projection/mcp.go \| sed -n '27,32p;85,93p;123,131p'` and `sed -n '263,269p' host/broker/broker.go` | The default MCP invocation context is 20 s and is passed to the coordinator. The broker executes the handler with its dispatch context. The 3 s, 2 s and 1 s history budgets are proposed children of that deadline. |
| V21 | `nl -ba host/store/credentials.go \| sed -n '274,286p;314,350p;451,467p'`, `nl -ba host/store/writer_lock.go \| sed -n '175,187p;194,216p;265,273p'` and `sed -n '126,150p' host/store/operator_runner.go` | Current credentials open uses `mode=ro` and schema `QueryRow` and `Query` without the request context. The default 2,000 ms SQLite busy wait can outlast cancellation, and explicit DSN busy pragmas can override the default. The operator reader demonstrates a read-only DSN with `busy_timeout(0)` and `QueryRowContext` for the version probe. History needs the full schema checks under its sub-context. |

V18 SQL witness. Run from the worktree to exercise the exact pagination query with a caller
that sorts after the overlay cap. This fixture uses in-memory SQLite.

```sh
python3 - <<'PY'
import re, sqlite3
from pathlib import Path
src = Path("host/store/surface_follow_reads.go").read_text()
query = re.search(r"`(SELECT episode,.*?FROM episode_starts WHERE episode > \? ORDER BY episode LIMIT \?;)`", src, re.S)[1]
page_size = int(re.search(r"MaxOverlayPage = (\d+)", src)[1])
cap = int(re.search(r"MaxOverlayStarts\s*= (\d+)", Path("host/surfacefollow/overlay.go").read_text())[1])
db = sqlite3.connect(":memory:")
db.execute("CREATE TABLE episode_starts (episode TEXT PRIMARY KEY, start_json TEXT NOT NULL)")
db.executemany("INSERT INTO episode_starts VALUES (?, ?)", [(f"old-{i:05d}", "{}") for i in range(cap)])
db.execute("INSERT INTO episode_starts VALUES ('zz-fresh', '{\"repo\":\"/repo\"}')")
after, seen = "", []
while True:
    page = db.execute(query, (after, page_size)).fetchall()
    seen.extend(row[0] for row in page)
    if len(page) < page_size or len(seen) >= cap:
        break
    after = page[-1][0]
point = db.execute("SELECT start_json FROM episode_starts WHERE episode = ?", ("zz-fresh",)).fetchone()
print(f"page={page_size} starts={len(seen)} last={seen[-1]} late_in_overlay={'zz-fresh' in seen} direct_read={point[0]}")
PY
```

Observed `page=500 starts=10000 last=old-09999 late_in_overlay=False direct_read={"repo":"/repo"}`.

### V22–V24 — r1 fixture and language checks

V22. The listener-free Go probe uses real `LoadConfig` on a symlink spelling, then removes the
target directory and compares strict symlink evaluation with the cleaned path. In a separate
temporary credentials store it calls `MintBound` and `MintStarted` on fresh ids and opens a
read-only handle for each immediate credential and start lookup. Existing package tests also
exercise atomic mint, read-only open, follow config, overlay caps and publisher rollback.

```sh
R1_DIR=/tmp/world-history-r1.LeU7Nh
GOCACHE="$HOME/.cache/ailang-mission-go" go run "$R1_DIR/identity_probe.go" "$(mktemp -d /tmp/world-history-probe.XXXXXX)"
GOCACHE="$HOME/.cache/ailang-mission-go" go test ./host/store ./host/surfacefollow -run '^(TestEpisodeStartsUpgradeV2AndAtomicMint|TestOpenCredentialsReadOnlyNeverCreates|TestConfigRefusals|TestOverlayCapAndReadBoundsAreExplicit|TestPublishFailuresKeepLastGood)$' -count=1
```

```text
configured_symlink_resolves=true slug=world
removed_repo_eval_not_exist=true clean_still_matches_config=true
read_only_open_1 episode=plain credential_found=true start_present=false repo_field_matches=false
read_only_open_2 episode=started credential_found=true start_present=true repo_field_matches=true
ok github.com/sunholo-data/ailang-world/host/store         0.336s
ok github.com/sunholo-data/ailang-world/host/surfacefollow 0.780s
```

V23. Extract and verify the revised AILANG block. The checked file was extracted directly from
this doc. Read the pinned prompt before changing the source refusal law.

```sh
R1_DIR=/tmp/world-history-r1.LeU7Nh
export AILANG_STATE_DIR="$R1_DIR/state" AILANG_CACHE_DIR="$R1_DIR/cache"
"$HOME/.pinned-ailang/v0.64.1/ailang" prompt > "$R1_DIR/prompt.txt"
sed -n '/^```ailang$/,/^```$/{ /^```/d; p; }' design_docs/planned/w-agent-world-history.md > "$R1_DIR/world_history.ail"
"$HOME/.pinned-ailang/v0.64.1/ailang" version
"$HOME/.pinned-ailang/v0.64.1/ailang" check "$R1_DIR/world_history.ail"
"$HOME/.pinned-ailang/v0.64.1/ailang" verify --strict "$R1_DIR/world_history.ail"
"$HOME/.pinned-ailang/v0.64.1/ailang" test --format json "$R1_DIR/world_history.ail" > "$R1_DIR/inline.json"
python3 -c 'import json,sys,collections; d=json.load(open(sys.argv[1])); print(dict(collections.Counter(t["status"] for t in d["tests"])),d["failed_tests"],d["skipped_tests"],d["vacuous_skips"])' "$R1_DIR/inline.json"
```

Observed v0.64.1 (`f43d12e`), 3,052 prompt lines, and check “No errors found!” with the expected
relaxed `MOD010` for the temporary path. Z3 4.16.0 verified all 14 exported laws, including
`sourceRefusal`. Inline results `{'pass': 71} 0 13 0`. The 13 skips are generated contract
properties. The 71 named cases all passed.

V24 checks the final document and the extracted source against the verified sketch.

```sh
DOC=design_docs/planned/w-agent-world-history.md
rg -n '^\| (Episode alias miss|Zero-hit path lookup|Matched path|Zero-hit lookup)|string\\\|null|start-read-deadline|repo-symlink-error|TestWorldHistoryStartBeforeReconcile' "$DOC"
sed -n '/^```ailang$/,/^```$/{ /^```/d; p; }' "$DOC" | cmp - /tmp/world-history-r1.LeU7Nh/world_history.ail
GIT_OPTIONAL_LOCKS=0 git diff --check
GIT_OPTIONAL_LOCKS=0 git diff --name-only
```

Observed the nullable field, all four fixed note rows, and acceptance and mutation entries for the
pre-reconcile start, symlink error and store timeout. `cmp` and `git diff --check` exited 0 with no
output. The changed file list contained only `design_docs/planned/w-agent-world-history.md`.

### V25 — credentials journal mode (controller, r2)

| ID | Exact command | Observed output |
|---|---|---|
| V25 | `rg -n 'journal_mode\|_journal\|wal\|WAL\|busy_timeout' host/store/credentials.go host/store/writer_lock.go` and `rg -n 'journal_mode' host/store/ --glob '!*_test.go'` (control: `rg -c 'func ' host/store/credentials.go` = 30) | No WAL or journal-mode pragma in the opener; `writer_lock.go:189-229` injects `busy_timeout` unless the DSN carries one. `credentials_migrate.go:11` documents the credentials file as `journal_mode=delete`, and `:226-230` refuses any other mode for the atomic two-file move. The store is a rollback journal, so a reader can meet a writer's commit lock. |

## Quorum log

| Revision | Result | Review record |
|---|---|---|
| r0 (`808fda45`) | **BLOCKED** at pick | `claude-fable-5-2@claude-p` REJECT, `gemini-4-carbon` REJECT, `oc-glm-5-3` unreachable, `oc-kimi-k3` unreachable, controller PASS. Both present reviewers blocked on §2.2 caller identity through the asynchronous capped overlay. Gemini also flagged §2.4's incomplete note contract. |
| r1 | Protocol revision for re-quorum | §2.2 uses Fable's preferred option, a bounded per-call read of the caller's own start record and strict repo canonicalization before capturing one snapshot. The publisher and rollback path need no changes. §§2.4–2.5 specify nullable notes with four fixed strings and distinct source refusals. §§5–6 cover fresh and recovered starts, missing starts, symlinks, timeouts and the preset-backed QUICKSTART. V16–V24 record the evidence. |
| r1 (`354b34ed`) | **BLOCKED** at re-quorum; `oc-glm-5-3` and `oc-kimi-k3` absent (unreachable) | `gemini-4-carbon` PASS, `claude-fable-5-2@claude-p` REJECT, controller PASS. One surface: §2.2's per-call `filepath.EvalSymlinks` is unbounded (no context) and its retarget behaviour, the credentials journal mode and the retry count were unstated. The objection accepts the direction and carries a concrete fix. |
| r2 | Narrow-refinement carve-out (ratified; controller applies the reviewer's verbatim fix, no designer run) | §2.2 resolver seam under the 2 s sub-context with a single-flight worker and the deadline refusal (fable's text verbatim); exactly one start-read attempt with no lock retry; §4 retarget sentence verbatim; §5 `repo-resolve-deadline`, `symlink-retarget` and the concurrent-mint arm; the inline-`EvalSymlinks` mutant; V25 journal mode measured by the controller. |
