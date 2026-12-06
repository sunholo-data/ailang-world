# w-evidence-backed-approvals (Row 295 · r0)

**Status:** r0 design + M1 MVP in progress  
**Mission clauses:** 1 (human-verifiable trust boundary), 2 (digest-pinned evidence & provenance), 4 (confined operator UX)  
**Related rows & PRs:** PR #798/#801 (`/surface/blob` verified output previews), PR #824 (`/surface/episode-views.json` A2UI v1.0 dynamic views), PR #827 (clean conversation history & `WORKING` finish guard), Row 201 (`Needs you` decision packets), Row 243 (`operator-runner` Passkey/WebAuthn finish flow).

---

## 1. Problem Statement

Human approvals are the highest-leverage trust boundary in AILANG World — approving `Finish & review PR`, deciding `Needs you` packets (`Human.Approve`, mint requests, finish confirmations), publishing releases (`world-publish`), and approving App outputs.

Today, the evidence needed to make a fast, high-confidence decision is scattered across separate views:
- Dynamic A2UI v1.0 views (`/surface/episode-views.json`) appear inside the App workspace panel.
- Verified file/image/markdown outputs (`/surface/blob`) live in the Files tab or hover previews.
- File activity, landed diffs, and episode reports live in node tabs or verb sheets.
- Clean agent conversation and tool calls (PR #827) live in the Conversation/Overview tabs.
- Passkey/WebAuthn confirmations bind commit SHAs or request hashes, but do not yet cryptographically bind the specific visual/structured evidence manifest the reviewer inspected (leaving a potential TOCTOU gap between what the human saw and what the approval signs).

Operators also lack a single, shareable deep-link (`/surface#review/<episode-id>`) that lands directly on a review-ready surface from notifications, chat, or episode cards.

---

## 2. Design Goals

1. **One unified review surface (`#review/<id>`):** Any episode, pending approval, or app run can be opened directly at `/surface#review/<episode-id>`, presenting verified evidence right beside the approval controls.
2. **Verified vs. Claimed separation:** Always distinguish machine-verified facts (checks, file writes, blob digests, HEAD SHA, session grants) from agent-claimed narrative (conversation text, PR summary).
3. **Digest-pinned evidence (anti-TOCTOU):** Bind a canonical `evidence[]` manifest into the Passkey/WebAuthn approval challenge digest so the approval proves *what* the reviewer saw, not just *that* they clicked approve.
4. **Reuse existing World primitives:** Build directly on `/surface/episode-views.json`, `/surface/blob`, `/surface/model.json`, `/surface/conversation.json`, `/surface/requests.json`, `episode report` / `why`, and the existing `operator-runner` Passkey finish flow.
5. **Desktop 2-column, mobile-friendly:** Sticky right-hand Decision Card on desktop (`> 760px`), stacked layout with a clear bottom action bar on mobile (`<= 760px`).

---

## 3. Unified `#review/<id>` Surface Architecture

### 3.1 Hash Routing & Entry Points
- Canonical URL: `/surface#review/<episode-id>` (parsed by `parseReviewHash(hash)` and constructed by `reviewHashURL(episodeId)`).
- Entry points:
  - **"Review & approve →"** button on open/finished episode cards (`openFrontHTML`, `frontHTML`).
  - **"Review →"** deep-links on `Needs you` items (mint requests, finish confirmations, decision packets).
  - Direct links shared via **"Copy review link"** or browser notifications.
- Top navigation bar remains consistent (`λ World`, `Timeline`, `Heads`, `Apps`) with a `← Back` breadcrumb returning to the prior surface view (or `/surface` timeline).

### 3.2 Layout: Desktop 2-Column & Mobile Stacked
- **Left / Main Stage (`.review-main`):**
  1. **Action & Verification Header:** Episode title, repo/branch pill, status badge (`DONE`, `WORKING`, `NEEDS YOU`, `PR OPEN`), and a **VERIFIED vs. CLAIMED** summary strip showing verified checks/graders, touched files count, output artifacts count, and agent narrative status.
  2. **Evidence Tabs (`role="tablist"`):**
     - **`Evidence` (default):**
       - Auto-mounts A2UI v1.0 views fetched from `GET /surface/episode-views.json?episode=<id>` via `WorldA2UI.mountView`.
       - Renders inline previews from `/surface/blob` for episode `outputs[]`, image files (`.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.svg`), and Markdown/text artifacts.
       - Shows a clear, honest fallback summary when no visual or structured artifacts were attached yet (with quick jump to `Files & Diff` or `Conversation & Tools`).
     - **`Files & Diff`:**
       - Displays touched files, landed commit changes, and recorded file activity (reusing `filesTabHTML` / episode file summaries and clickable `/surface/blob` / `/surface/file.json` inspection).
     - **`Conversation & Tools`:**
       - Reuses the clean agent conversation & tool-call view (`conversationTabHTML` / `overviewConversationHTML` backed by `/surface/conversation.json`) so the reviewer can inspect agent reasoning right beside the evidence.
- **Right Rail — Sticky Decision Card (`.review-rail`):**
  - **Scope & Blast Radius:** Repo, branch, base commit, files touched, active session/grants/effects summary.
  - **Digest / HEAD Pin:** Displays the pinned commit SHA / HEAD badge (and in M2, the `evidence_digest`).
  - **Primary Action:**
    - When `DONE` / idle & ready: **`Finish & review PR`** triggers the existing Passkey/WebAuthn `operator-runner` (`episode finish <episode-id>`) flow.
    - When `WORKING`: disabled/softened with an explicit *"Agent still working…"* notice (consistent with PR #827).
    - When `PR OPEN`: displays the PR badge/link and verification status.
  - **Secondary Actions:**
    - **`Copy review link`** copies the canonical `/surface#review/<episode-id>` URL.
    - **`Episode report`** / **`Why`** provenance inspection via existing verb routes.
- **Mobile (`<= 760px`):**
  - Single-column stacked layout with a sticky bottom action bar (`.review-mobile-bar`) keeping the status summary and primary approval action reachable with one thumb.

---

## 4. Digest-Pinned `evidence[]` Manifest (M2 Contract)

To close the TOCTOU window between evidence inspection and Passkey signing, M2 introduces a canonical `evidence[]` manifest attached to episode finish confirmations, `Human.Approve` decision packets, `world-publish` requests, and App approvals.

### 4.1 Manifest Schema (`world/approval-evidence/v1`)
```json
{
  "schema": "world/approval-evidence/v1",
  "episode": "world-agy-2612061619",
  "head_sha": "9cc2263...",
  "evidence": [
    {
      "kind": "a2ui",
      "id": "ev-view-1",
      "title": "Invoice extraction summary",
      "source": "/surface/episode-views.json?episode=world-agy-2612061619",
      "digest": "sha256:...",
      "verified": true
    },
    {
      "kind": "image",
      "id": "ev-img-1",
      "title": "Rendered screenshot",
      "path": "out/review.png",
      "mime": "image/png",
      "source": "/surface/blob?...",
      "digest": "sha256:...",
      "verified": true
    },
    {
      "kind": "artifact",
      "id": "ev-doc-1",
      "title": "Generated report",
      "path": "out/report.md",
      "mime": "text/markdown",
      "digest": "sha256:...",
      "verified": true
    },
    {
      "kind": "check",
      "id": "ev-chk-1",
      "title": "go test ./host/surfacepage/...",
      "status": "pass",
      "effect_record": "sha256:...",
      "digest": "sha256:...",
      "verified": true
    },
    {
      "kind": "diff",
      "id": "ev-diff-1",
      "title": "Worktree diff (4 files)",
      "files": 4,
      "digest": "sha256:...",
      "verified": true
    }
  ],
  "evidence_digest": "sha256:..."
}
```

### 4.2 Anti-TOCTOU Passkey Digest Binding
1. The daemon computes `evidence_digest = sha256(canonical_json(evidence[]))` over the immutable content digests of all attached evidence items (and `head_sha`).
2. The Passkey/WebAuthn approval challenge (`operator-runner` confirm payload, `Human.Approve` decision payload, or `world-publish` payload) includes `evidence_digest` alongside `episode`, `head_sha`, and action scope.
3. `#review/<id>` displays the short `evidence_digest` badge in the Decision Card and refuses to submit a stale approval if a background poll detects a newer `head_sha` or `evidence_digest` (prompting a one-click refresh to inspect the updated evidence).
4. The recorded decision / finish receipt stores `evidence_digest`, allowing `ailang-worldd why <entry>` and `episode report` to prove exactly which evidence set was reviewed and signed.

---

## 5. Integration with Existing Primitives

| Primitive | Role in `#review/<id>` |
|---|---|
| `GET /surface/episode-views.json?episode=<id>` (PR #824) | Dynamic A2UI v1.0 views mounted into the `Evidence` tab via `WorldA2UI.mountView`. |
| `GET /surface/blob` (PR #798/#801) | Content-addressed / worktree-verified inline previews for images, Markdown, and text artifacts. |
| `GET /surface/model.json` & `GET /surface/stack.json` | Episode metadata, repo/branch, landed files, checks/graders, HEAD SHA, and session permissions. |
| `GET /surface/conversation.json` (PR #827) | Clean agent conversation and tool-call history in the `Conversation & Tools` tab. |
| `GET /surface/requests.json` (Row 201 / 243) | Pending mint requests, `Human.Approve` decisions, and finish confirmations linked to `#review/<id>`. |
| `episode report` & `why` verbs | Deep provenance inspection from the Decision Card secondary actions. |
| Passkey / WebAuthn `operator-runner` | Cryptographic human approval for `Finish & review PR` (and in M2, digest-pinned evidence binding). |

---

## 6. Milestones

### M1 — MVP `#review/<episode-id>` Surface (This PR)
- Hash routing: `parseReviewHash(hash)` and `reviewHashURL(episodeId)` in `host/surfacepage/app/app.js`, wired into `boot()`, `hashchange`/`popstate`, and `Needs you` / episode card **"Review & approve →"** buttons.
- Dedicated `#review-space` view with consistent top nav + `← Back` breadcrumb.
- 2-column desktop layout (`.review-layout`) + stacked mobile layout (`<= 760px`) with bottom action bar.
- Action & Verification Header with status badge (`DONE` / `WORKING` / `NEEDS YOU` / `PR OPEN`) and **VERIFIED vs. CLAIMED** strip.
- Tabs: `Evidence` (A2UI v1.0 mount slots + `/surface/blob` image/Markdown/artifact previews + clean fallback), `Files & Diff`, and `Conversation & Tools`.
- Sticky Decision Card with scope & blast radius, HEAD/digest badge, `Finish & review PR` (disabled with *"Agent still working…"* when `WORKING`), and `Copy review link`.
- Focused unit tests in `host/surfacepage/app_test.go`.

### M2 — Typed `evidence[]` Manifest & Passkey Digest Binding
- Daemon endpoint & packet schema (`world/approval-evidence/v1`) assembling digest-pinned `a2ui`, `image`, `artifact`, `check`, and `diff` entries on episode finish, `Human.Approve` decision packets, `world-publish`, and App approvals.
- Bind `evidence_digest` into the WebAuthn/Passkey challenge in `operator-runner` and decision confirmation cards.
- Stale-evidence guard in `#review/<id>`: detect HEAD or `evidence_digest` drift during review and require refresh before signing.
- Surface `evidence_digest` in `episode report` and `why` provenance output.

### M3 — Direct Follow-Up Turns & Mobile Passkey Notifications
- **"Request changes"** action directly in the `#review/<id>` Decision Card that posts a structured follow-up turn to the open episode (or resumes a paused episode) with referenced evidence items.
- Deep-linked Web Push / browser notifications (`Needs you` → `/surface#review/<episode-id>`) optimized for mobile Passkey review-and-approve in under 15 seconds.
