# w-world-os-assistant — Unified Human-AI Front Door for AILANG World

**Status:** Draft r0 (2026-12-07)
**Related rows:** Row 151 (A2UI views), Row 274/276/286 (World Applications & App Mode), Row 277 (MCP Connectors), Row 291/293 (Package-scoped grants & package swarms), Rows 278–285 (`w-world-os-after-files`).

---

## 1. Problem & Goal

Today, AILANG World's core capabilities — confined episodes, World Applications, MCP Connectors, A2UI views, Passkey confirmations, cost telemetry, and system self-observability — all work, but starting general work still falls back to a CLI terminal, and episode outputs default to raw logs/prompts rather than calm human-first interfaces.

**Goal:** Give the human a single, calm, **pure-UI front door** (accessible from desktop, laptop, and phone over Tailscale) where you can **speak, type, or drop files**, and an **AILANG World Assistant** (itself a confined World App) routes your intent cleanly:

1. **Run an existing World App** when one already matches (e.g. *Convert Documents*), pre-filling dropped files and arguments.
2. **Drive traditional apps via MCP Connectors** (`Row 277`, e.g. `ailang messages`, GitHub, email, calendar) with full capability budgets and provenance.
3. **Compose or build a new World App** on top of confined episodes/traces underneath — reusing verified AILANG packages and A2UI view components from a **Component & App Directory** — so the human interacts with a calm App/A2UI surface instead of a terminal wall.

---

## 2. Core User Flow (Zero-CLI)

```mermaid
flowchart TD
    U["Human: Voice / Text / Dropped Files"] --> A["World OS Assistant (Confined World App)"]
    A --> R{"Intent Router"}
    R -->|"Matches existing app"| E["Launch World App (/surface/app-launch)"]
    R -->|"External service / inbox"| M["MCP Connector (Row 277: ailang-messages, GitHub, ...)"]
    R -->|"New capability / repo task"| C["Compose App or Launch Confined Episode(s)"]
    C --> D["Component & Package Directory (AILANG pkgs + A2UI templates)"]
    E & M & C --> P["Presenter / Review-Brief Pass → POST /surface/episode-views.json"]
    P --> S["Calm A2UI Surface & Passkey Gate (/surface/confirm, /surface/approve, /surface/decide)"]
```

### Interaction Principles
- **Text + Voice + Files in one surface:** browser-native `SpeechRecognition` mic input + optional `speechSynthesis` readback (strict CSP, zero external scripts, full keyboard fallback), plus drag-and-drop file staging (`POST /surface/app-inputs`, `credentials: 'omit'`).
- **Explicit authority at every boundary:** the Assistant starts **read-only** over `/surface/apps.json`, `/surface/presets.json`, `/surface/allowances.json`, `/surface/resources.json` (storage + `recent_ui_errors`), and read-only connectors. Any state-changing launch, allowance grant, or PR publish goes through either an active **standing allowance** or a **Passkey ceremony** (`/surface/approve/{id}`, `/surface/confirm/{id}`).
- **Self-observability built in:** the Assistant reads `/surface/resources.json` (`total_bytes`, `warnings`, `recent_ui_errors`) and proactively surfaces storage or UI issues in plain language.

---

## 3. Three Concrete Bridges (Wave 3 Deliverables)

### Bridge 1 — Pure-UI Episode Launch (`POST /surface/episode-launch`)
- **Gap today:** `/surface/app-launch` launches registered World Apps from the browser, while the general composer (`composer.js`) only renders a CLI command.
- **Design:**
  - Add a standing-allowance-backed (or Passkey-confirmed) `POST /surface/episode-launch` endpoint behind `approvalRoute` (`credentials: 'omit'`, no Cookie/Authorization header).
  - Accepts `{preset, task, inputs?, model?}`, validates against the preset and active standing allowance (or stages a `/surface/approve/{id}` mint request when no allowance covers it), writes the task brief cleanly into `sessions/`, and spawns the confined episode asynchronously.
  - Wire the **Launch** button in `composer.js` directly to this endpoint, navigating straight to the live episode card in `#heads`.

### Bridge 2 — Presenter / Review-Brief A2UI Synthesizer + `episode-view` Tool
- **Gap today:** `POST /surface/episode-views.json` exists, but confined agents have no MCP tool to emit views and `episode finish` never publishes a curated A2UI summary — so `/surface/confirm/{id}` and episode cards show raw task prompts instead of structured human reviews.
- **Design:**
  - **Automatic Presenter pass:** a lightweight, bounded post-run (or `episode finish`) synthesizer reads the git diff stat, `episode report` (files, checks, refusals, `cost`), and any staged screenshots/media, and posts a structured `world/a2ui-view-revision/v1` card to `POST /surface/episode-views.json`:
    - 3-bullet human summary ("What changed & why"),
    - Verification checklist (`done` / `blocked` items) + grade/risk badges,
    - Cost & budget pill + grouped file summary + inline visual media.
  - Works identically for **external harnesses** (PLE, `pkg-swarm`, Ollama Cloud) as well as launched episodes.
  - **Optional `episode-view` MCP tool:** allows long-running coding agents to push live progress checklists mid-episode without network access.

### Bridge 3 — World OS Assistant App + Component Directory + `ailang messages` Connector
- **Component & App Directory:**
  - Unified read-only catalog (`GET /surface/directory.json`) combining:
    1. Installed **World Apps** (`/surface/apps.json`),
    2. Configured **MCP Connectors** (`--connectors-dir`, e.g. `github-read`, `ailang-messages`),
    3. Reusable **AILANG packages & A2UI view templates** (seeded from local workspace package cache + curated app blueprints).
- **`ailang messages` Connector (`~/.ailang-world/connectors/ailang-messages.json`):**
  - Read-only `messages_list` / `messages_read` + gated `messages_send` / `messages_ack` so the Assistant (and Surface Inbox) can read `mission-world` feedback and turn any message into a 1-click confined episode.
- **World OS Assistant App (`world-assistant`):**
  - Registered as a first-class World App (reusing App Mode, A2UI renderer, voice/text/file inputs, and `Ailang.RunAI` / model routing).
  - Answers *"What's running?", "Any UI or storage warnings?", "Check my ailang messages", "Convert these files", "Build a small app for X"*, proposing concrete one-click cards backed by existing apps, MCP connectors, or new confined episodes.

---

## 4. Phased Implementation Plan (Wave 3)

| Slice | Scope | Primary Files | Independent? |
|---|---|---|---|
| **W3-1** | **Pure-UI Episode Launch** (`POST /surface/episode-launch` + Launch button in `composer.js`) | `host/daemon/surface_episode_launch.go`, `host/surfacepage/app/composer.js` | Yes |
| **W3-2** | **Presenter / Review-Brief A2UI Synthesizer** (auto-publish A2UI summary/checklist/cost view on `episode finish` + CLI `episode present <ep>`) | `cmd/ailang-worldd/episode_present.go`, `host/daemon/surface_views.go` | Yes |
| **W3-3** | **`ailang messages` Connector + Surface Inbox & Directory** (`GET /surface/directory.json` + `ailang-messages` connector + Inbox card) | `host/daemon/surface_directory.go`, `host/surfacepage/repos/` | Yes |
| **W3-4** | **`world-assistant` World App MVP** (manifest + AILANG entry + calm Voice/Text/Files A2UI front door) | `apps/world-assistant/` (or `~/.ailang-world/apps/`) | After W3-1..W3-3 |

---

## 5. Non-Goals & Guardrails
- **No bypass of World authority:** the Assistant never gets ambient shell, git push, or unapproved write access. Every mutation is either covered by an explicit standing allowance or confirmed via Passkey.
- **Strict CSP & zero `innerHTML`:** all new Surface views and A2UI components stay 100% DOM-only with `credentials: 'omit'` on every `/surface/*` fetch.
- **No silent UI failures:** all new endpoints sit behind `approvalRoute`, inheriting automatic 4xx/5xx refusal logging + client error beacons (`#871`).
