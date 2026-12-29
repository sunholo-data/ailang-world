# w-context-clipboard — Typed Context Clipboard, Cross-App Drag-and-Drop, and the Shelf App

**Status**: DRAFT r1 (2026-12-29). Three decisions are OPEN for Mark (§7).

**Base:** `ailang-world` `dev` `4629efde` (`AILANG v1.8.0`).

**Related:** `w-intent-ledger` (#1258), Rama Priority & Semantic LOD (#1259), `w-cloud-run-executors` (#1251).

**Clauses:** Confinement (agents never hold ambient clipboard read access — pasting/dropping is an explicit operator capability grant), Provenance (every transferred clip records source app/episode/commit in `world.db`), Secret Safety (pure AILANG + regex secret scanner warns/blocks before pasting credentials into untrusted scopes), and Dual Interop (typed structured refs inside World + clean plain-text sync with the host OS clipboard).

---

## 1. Why Traditional OS Clipboards Break Down in an Agentic Workspace

A traditional OS clipboard (`Cmd+C` / `Cmd+V`) is a **single-slot, untyped, amnesiac global variable**:
- Copying a second item destroys the first.
- All structure and origin vanish — a DocParse table, a git diff hunk, a failing test trace, or a GitHub issue becomes flat text with zero link back to its source.
- Any process on the machine can silently sniff the clipboard, making it a notorious secret-leak vector.
- Moving *live work* between apps or coding episodes still forces manual re-explaining in chat prompts.

**In AILANG World, operator data movement should be typed, historical, drag-friendly, and provenance-preserving.**

---

## 2. Core Primitives: Copy, Cut, Paste, and Drag-Context

### 2.1 `world/clip/v1` — Content-Addressed Typed Clip
Every copy, cut, or drag-stash writes an immutable `world/clip/v1` object into `world.db` (never overwriting history):

```json
{
  "schema": "world/clip/v1",
  "clip_id": "clip-20261229t150000z-9a4c1b2e",
  "kind": "text | diff_hunk | file_slice | episode_ref | pr_ref | ui_note | docparse_block | image | a2ui_selection",
  "mode": "copy | cut",
  "summary": "PR #3104: std/terminal APC/DCS/OSC decoder fix (+77/-2)",
  "text_fallback": "https://github.com/sunholo-data/ailang/pull/3104",
  "payload_ref": "sha256:...",
  "mime": "application/json",
  "bytes": 4120,
  "provenance": {
    "context_app": "docparse | agentq | assistant | ailang-world | <app-id>",
    "source_surface": "heads | apps | schedules | external_os",
    "source_app": "docparse | agentq | assistant | ailang-world",
    "source_repo": "sunholo-data/ailang",
    "source_episode": "sched-20261229t135955z-aceb15e4",
    "source_commit": "f68f084e"
  },
  "sensitivity": "public | private | secret_blocked",
  "pinned": false,
  "expires_at_unix": 0
}
```

### 2.2 Explicit Semantics: Copy vs. Cut vs. Paste-as-Grant
- **Copy (`Cmd+C` / drag):** Appends a `world/clip/v1` entry and mirrors `text_fallback` to the browser/OS clipboard. Source stays untouched.
- **Cut (`Cmd+X` / `Shift+drag`):** For transferable World objects (UI notes, queued schedule tasks, draft messages, stashed doc blocks), records a `mode: "cut"` clip; dropping it onto a destination atomically transfers ownership (e.g. moving a misrouted UI note from `world-mission` to `ailang-ops`) with a `world.db` causal link instead of duplicating it.
- **Paste / Drop (`Cmd+V` / drop):** Never grants ambient clipboard access to an agent. Instead, the operator's paste/drop action creates a **single-item scoped grant** handing that exact `payload_ref` (`sha256`) to the target app, episode composer, or schedule queue — and appends a `paste` edge in `world.db` (`ailang-worldd why` can later trace *"Episode X knew about DocParse table Y because operator dragged clip Z at 15:02"*).

---

## 3. Frictionless Cross-App & Cross-Episode Drag-and-Drop (Rama Integration)

On the priority-packed Rama cylinder (#1259), drag-and-drop becomes the fastest way to wire apps and episodes together:

1. **Drag anything structured:** A diff hunk from Heads, a parsed table from DocParse, a bad-UI screenshot note, a failing Cloud Run episode summary, or a clip chip from the Shelf.
2. **Hover-open curved drop targets:** Dragging over any `compact` or `glyph` app/episode on the curved side walls triggers its **Lens Pop** as a typed drop zone showing only the actions valid for that `clip.kind` + target:
   - Drop a **DocParse table / file slice** onto an **active episode** → *"Inject as read-only attachment into workspace / prompt"*.
   - Drop a **failing episode / UI note** onto **`ailang-backlog` or `world-mission` schedule** → *"Queue follow-up task with this context"*.
   - Drop an **episode result / PR ref** onto **`ailang-messages` / Assistant** → *"Draft reply to originating inbox"*.
   - Drop anything onto the **Shelf rim glyph** → *"Stash for later"*.
3. **Zero-click keyboard path (`Cmd+Shift+V`):** Opens a fast command-palette picker over the Shelf history so keyboard-first operators get the exact same typed paste without touching the mouse.

---

## 4. The Shelf — App-Scoped Clipboard History World App (`apps/shelf`)

A first-class A2UI World App that records every copy, cut, and drag action, **automatically scoped to the main app you are currently in**, and demonstrates Semantic LOD (#1259) natively:

- **Per-App Context Binding (`context_app`):** Every clip binds to the active main app/workspace you were in when you copied, cut, or pasted it. Switching your center app automatically switches the Shelf's active working set — e.g. in **DocParse**, the side Shelf surfaces your recent tables, schemas, and document blocks; switch to **Heads (`ailang`)**, and it surfaces your recent diff hunks, PR refs, and test traces with zero cross-app clutter.
- **Cross-App Bridge (`This app · All apps`):** One toggle (or searching across all apps in `Cmd+Shift+V`) lets you grab a clip from another app. Dropping an App A clip into App B records an explicit cross-app transfer edge in `world.db` (and feeds `w-intent-ledger` when you repeatedly bridge the same pair of apps).
- **`full` LOD (center floor):** Searchable, filterable history of `world/clip/v1` clips (defaulting to current `context_app`, toggleable to `All apps`, filter by kind/repo/pinned), rich previews (syntax-highlighted diff/code, rendered markdown/table, image thumbnail), provenance link, **Pin / Redact / Delete / Send-to-Episode** actions.
- **`compact` LOD (curved side wall):** Always-reachable strip of the **3 most recent / pinned clips for the active main app** as draggable chips right alongside your center app or episode.
- **`glyph` LOD (upper rim):** Quiet clip counter badge (for the active app) that doubles as a quick **drop-to-stash** pocket.

---

## 5. Security & AILANG-First Policy (`host/assistantail/clipboard.ail`)

All routing, compatibility, and secret-gating rules live in Z3-verified AILANG:

- `clipSecretVerdict(text: string) -> string` — classifies `"clean"`, `"warn_possible_secret"`, or `"block_secret"` (matching API keys, PEM blocks, `WORLD_CLOUD_HMAC_KEY`, `AILANG_REGISTRY_API_KEY`, OAuth tokens). Blocked clips are **never persisted** in `world.db` and **refused** on drop into any public-repo or Cloud Run episode.
- `dropActionsFor(clipKind: string, targetKind: string, targetPrivate: bool) -> [string]` — pure capability table deciding which drop actions appear (e.g. refusing private `ailang-ops` clips from being dropped into public `sunholo-data/ailang` without an explicit confirmation override — enforcing ADR-003!).
- `clipRetentionDecision(clip: ClipMeta, nowUnix: int) -> string` — enforces TTL expiry and storage caps (`keep`, `expire`, `prune`).

---

## 6. Phased Rollout

- **M1 — `world/clip/v1` Ledger + Secret Gate + `Cmd+Shift+V` Picker:** Add `host/assistantail/clipboard.ail`, daemon `GET/POST /surface/clips` endpoints, automatic capture on in-surface copy/cut/drag, and keyboard quick-paste into Composer / Assistant / Schedules.
- **M2 — Shelf World App (`apps/shelf`) + Rama Drag-and-Drop:** Ship the Shelf A2UI app (`full`/`compact`/`glyph` LOD) and typed HTML5/pointer drag handles across Heads, Schedules, UI Notes, DocParse, and Assistant.
- **M3 — Host OS Clipboard Bridge & ADR-003 Cross-Repo Guard:** Optional opt-in sync with macOS `pbcopy`/`pbpaste` (strictly explicit/foreground — never silent background keylogging), plus automatic `IntentEvent` emission (`w-intent-ledger`) when you repeatedly drag outputs from App A → App B (proposing a permanent workflow/schedule!).

---

## 7. Open Decisions for Mark

1. **D1 — Host macOS clipboard capture scope:**
   - **A (Recommended):** Capture copies/cuts made **inside World surfaces** automatically into Shelf history, plus an explicit *"Import from macOS clipboard"* (`Cmd+V` / button) action — never run a silent background OS clipboard poller (avoids capturing passwords from 1Password/other apps).
   - **B:** Optional foreground macOS clipboard watcher with automatic 1Password/secret-concealed pasteboard exclusion (`org.nspasteboard.ConcealedType`).
2. **D2 — Retention window for unpinned clips:**
   - **A (Recommended):** Keep unpinned clips for **14 days** (max 500 entries, 64 KiB inline / 4 MiB blob ref); pinned clips kept indefinitely until deleted.
   - **B:** Keep all clips indefinitely in `world.db` (like episode history) with manual forget/redact.
3. **D3 — Cross-repo privacy boundary (private → public drop):**
   - **A (Recommended):** Hard-warn with explicit confirmation when dragging a clip whose provenance is a private repo (e.g. `ailang-ops`, `sunholo-platform`) onto a public repo episode (`sunholo-data/ailang`, `ailang-world`).
   - **B:** Allow freely after secret redaction only.
