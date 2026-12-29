# w-activity-story — Human-Readable Activity Story & Chronicle Over `world.db`

**Status**: DRAFT r1 (2026-12-29). **Ratified default:** Story is the default user-facing history view; Timeline remains the 1-click engineering microscope.

**Base:** `ailang-world` `dev` `4629efde` (`AILANG v1.8.0`).

**World OS UX Suite (4 Pillars):**
1. **Present Workspace:** Priority-Packed Rama Cylinder & Semantic LOD (`#1259`) — Apps (day-to-day) vs. Heads (engineering underlayer).
2. **Data Flow:** App-Scoped Typed Context Clipboard & Shelf (`w-context-clipboard`, `#1261`).
3. **Direction:** Capturing, Replaying, and Ratifying User Intent (`w-intent-ledger`, `#1258`).
4. **Past & Narrative (this doc):** Human-Readable Activity Story & Chronicle (`w-activity-story`).

**Clauses:** Zero-Hallucination Grounding (every chapter/beat cites immutable `world.db` refs), Clear Attribution ("You" vs. "AI on your behalf"), AILANG-First Clustering (`host/assistantail/story.ail` performs deterministic grouping before any optional prose polish), and Seamless Zoom (Story → Chapter Beats → Raw Timeline / `ailang-worldd why`).

---

## 1. Why Timeline Alone Isn't Enough

The existing **Timeline** view is an engineering microscope: it renders every git commit, worktree branch, session credential mint, effect call, and CI state transition. That granularity is indispensable for debugging and auditing, but exhausting when a user simply wants to answer:

- *"What did I work on — and what did my AIs actually finish on my behalf — today or this week?"*
- *"Did that Tern bug get fixed, and what changed in `ohmyailang` or `DocParse`?"*
- *"Are my Cloud Run schedules spending quota on real landed work or spinning on no-ops?"*

**Story** is a **semantic zoom-out** over the exact same `world.db` causal ledger, turning dozens of fine-grained events into a handful of calm, chronological **Chapters** with one-click drill-down into Timeline whenever an operator wants raw proof.

---

## 2. Core Experience: 3-Level Semantic Zoom

### Zoom 0 — Story Feed (Default History View)
A calm, newspaper-like feed grouped by day (`Today`, `Yesterday`, `This Week`, `Earlier`) and **scoped to the active main app by default** (matching `w-context-clipboard`'s `context_app`, with an **`All activity`** toggle at the top level):

```
Today · Afternoon — Tern Terminal Fix (ailang → ohmyailang)         [Landed · H0]
  You flagged #2983 and approved TerminalEvent.Reply(string).
  AI on your behalf fixed the APC/DCS/OSC leak in Cloud Run (PR #3104, auto-merged),
  opened Reply(string) (PR #3117), and notified ohmyailang.
  [PR #3104 ✓]  [PR #3117 CI]  [2 clips]  [Zoom into Timeline →]
```

Each Story card carries:
- **Outcome pill:** `Landed` (`H0`), `In progress`, `Needs decision` (`[DECISION]` / `[NEEDS-DESIGN]`), `Rolled back` (`H2`/`H3`), or `Quiet / No-op`.
- **Two-voice attribution:** Explicitly separates **You** (approvals, focus shifts, dragged clips, UI notes, `[DECISION]` answers) from **AI on your behalf** (Cloud Run episodes, local runs, merged PRs, automated tests/rollbacks).
- **Grounded artifact chips:** Direct links to merged PRs, Shelf clips, `ailang-messages` replies, and affected apps/repos.

### Zoom 1 — Chapter Beats (Expandable)
Clicking a Story card expands its **3–6 causal beats** in plain English (still hiding noisy polling/heartbeat chatter):
1. *14:00 · You* — asked to land `#2983` and switched `ailang-backlog` to Cloud Run.
2. *14:11 · AI (`ailang-backlog-cloud`, Cloud Run)* — implemented APC/DCS/OSC decoder fix + regression tests (`+77/-2`).
3. *14:31 · World Control Plane* — verified green CI and auto-merged PR `#3104` (`H0`).
4. *14:51 · AI (`feat/terminal-reply-event`)* — opened PR `#3117` adding `TerminalEvent.Reply(string)` (256 KiB cap, 52/52 stdlib verified).

### Zoom 2 — Raw Timeline & `ailang-worldd why` (Engineering Microscope)
Clicking **`Zoom into Timeline →`** jumps directly to the exact time range / episode / repo filter in the existing **Timeline** view (and `ailang-worldd why <ref>`), preserving 100% of the fine-grained audit trail without forcing every user to start there.

---

## 3. Data Contract & Deterministic Grounding (`world/story-chapter/v1`)

To guarantee **zero hallucination**, chapters are built in two strict stages:

1. **Stage 1 — Deterministic AILANG Clustering (`host/assistantail/story.ail`, Z3-verified):**
   - Inputs: `world.db` episodes (local + Cloud Run), delivered PRs, `world/intent-event/v1` (#1258), `world/clip/v1` (#1261), UI notes, and `ailang-messages` outbox sends.
   - Pure AILANG functions:
     - `clusterStoryKey(app: string, repo: string, issueRef: string, bucketUnix: int) -> string` — groups causally linked actions (same issue/PR, same app/repo within a 4-hour activity window, or linked by a Shelf clip / handoff message) into one Chapter.
     - `chapterOutcome(landedPRs: int, openPRs: int, rollbacks: int, pendingDecisions: int, running: int) -> string` — computes the authoritative outcome pill (`needs_decision` > `rolled_back` > `in_progress` > `landed` > `no_op`).
     - `storyNoiseDrop(eventKind: string) -> bool` — filters mechanical churn (routine health checks, quota refreshes, `count_absent` retries that self-healed) out of Story while keeping them in Timeline.
   - Produces a complete, human-readable **template narrative** with zero LLM calls required (instant, offline, deterministic).

2. **Stage 2 — Optional Assistant Prose Polish (Grounded & Cached):**
   - When the World Assistant is enabled, it may rewrite the 1–2 sentence chapter summary for fluency using *only* the verified `StoryChapter` JSON as input.
   - Every artifact chip, count, outcome pill, and provenance link remains strictly bound to Stage 1's `world.db` hashes — never editable by the LLM.

```json
{
  "schema": "world/story-chapter/v1",
  "chapter_id": "story-20261229-ailang-2983",
  "context_app": "ailang-world",
  "repo": "sunholo-data/ailang",
  "window_start_unix": 1798552795,
  "window_end_unix": 1798555919,
  "headline": "Tern Terminal Fix (#2983 + #3026)",
  "outcome": "landed",
  "user_summary": "Flagged #2983, approved Reply(string) API, and ramped Cloud Run schedules.",
  "ai_summary": "Auto-merged PR #3104 (+77/-2, H0) in Cloud Run and opened PR #3117.",
  "beats": [
    { "at_unix": 1798552795, "actor": "ai", "label": "Cloud Run fixed #2983", "ref": "world:episode:sched-20261229t135955z-aceb15e4" },
    { "at_unix": 1798554660, "actor": "world", "label": "Auto-merged PR #3104 (H0)", "ref": "github:pr:3104" }
  ],
  "evidence_refs": ["sha256:..."]
}
```

---

## 4. Shared Substrate With Morning Brief & Rama LOD

- **Daily Morning Brief = "Yesterday's Story":** `~/.ailang-world/bin/world-morning-brief.sh` (and Daneel `ailang-messages` digests) read the exact same `GET /surface/story.json?window=24h` feed — zero duplicated summarization logic, including a compact **Quota Efficiency** footer (`N runs → M landed PRs`, Codex/Agy % spend).
- **App-Scoped Story Drawer:** Inside any World App (DocParse, Music, AgentQ, TwilightGame), opening its Story tab shows only chapters where `context_app == <app>` — giving every app a built-in, zero-effort activity journal.
- **Navigation Layout:** Top nav uses **Story** (default human-friendly history) with an inline **`Story | Timeline`** segmented switch so power users can drop into raw Timeline in one click.

---

## 5. Phased Rollout

- **M1 — Deterministic Story Projection (`host/assistantail/story.ail` + `GET /surface/story.json`):** Cluster local + Cloud Run episodes, PR deliveries, UI notes, and `ailang-messages` into `world/story-chapter/v1` chapters with pure template summaries + `Zoom into Timeline` deep links.
- **M2 — Story UI as Default History View (`Story | Timeline` switch):** Render Story cards with `You` / `AI on your behalf` rows, expandable Chapter Beats, `This app · All activity` filter, and Quota Efficiency strip.
- **M3 — Morning Brief Unification & Optional Assistant Polish:** Point `world-morning-brief.sh` at `/surface/story.json`, ingest `world/intent-event/v1` (#1258) and `world/clip/v1` (#1261) beats, and add cached Assistant headline/summary polish.
