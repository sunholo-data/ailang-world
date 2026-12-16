# External MCP App Marketplace & Browser Confinement (`w-mcp-app-marketplace-and-browser-confinement`)

**Status:** Design r0 (2026-12-16). Unifies `w-world-connectors.md`, `w-first-party-web-apps-and-connectors.md`, `w-credential-egress-proxy.md` (Row 294), `w-world-app-model.md`, `w-app-registry.md`, and the `world/app-run/v1` artifact store into one coherent operating model for **online and on-prem MCP server apps** usable by both humans in `/surface` and downstream agents/episodes over MCP.

---

## 1. Vision: AILANG World OS as a Composable App Library

Every service — whether an **online cloud API** (BigQuery, Google Analytics, GitHub, Scaleway), an **on-prem creative/engineering tool** (Blender, Docparse, CAD/BIM, DuckDB/`agentq`), or a **confined browser** (Chrome DevTools / Playwright) — joins AILANG World through one uniform contract:

1. **Connector transport (`world/connector/v1`):**
   - `transport: "stdio"` for on-prem local tools (Blender MCP, Chrome DevTools MCP, `docparse`, `agentq`).
   - `transport: "http"` (Streamable HTTP, `host/connector/http.go`) for online and tailnet services (BigQuery MCP, Google Analytics MCP, `sunholo-platform`).
2. **Human pane (`/surface` `#apps`):**
   - Zero SSH or hidden folders on disk: humans upload inputs, invoke the app, inspect **inline previews** (Markdown, JSON, tables, images, A2UI cards), and **download outputs in 1 click** (`?download=1`).
3. **Composable artifact envelope (`world/app-run/v1`):**
   - Every run writes an immutable `run.json` (`inputs[]`, `outputs[]` with `sha256`, `bytes`, `mime_type`, `download_url`, `duration_ms`, optional `a2ui_view`) under `~/.ailang/world/app-runs/<app>/<run-id>/`.
   - Downstream apps and coding episodes can consume any prior run's output by `app-run:<app>/<run-id>/<file>` (verified by `sha256`), enabling **multi-app pipelines** (e.g., BigQuery MCP query → `docparse` report `.docx` → `chrome` visual QA → GitHub PR).
4. **Defense-in-depth confinement & blind credentials:**
   - Every tool call is capability-gated (`Mcp.Call` with per-connector scopes + budgets), provenance-recorded in `world.db`, and separated from ambient host credentials.

---

## 2. Four App Archetypes & Confinement Profiles

| Archetype | Examples | Transport | Confinement & Auth Model | Outputs & Composition |
| :--- | :--- | :--- | :--- | :--- |
| **1. Cloud Data & Analytics MCPs** | **BigQuery MCP**, **Google Analytics (GA4) MCP**, Stripe/Linear | Streamable HTTP (`transport: "http"`) or hosted stdio wrapper | **Blind host-side auth** via `w-credential-egress-proxy` (Row 294): World injects OAuth/service-account/API tokens from `0600` files or 1Password (`op`) host-side; agent never sees raw secrets; echoed secrets redacted. Read-only scopes (`connector:bigquery:query-read`) enforce dry-run byte caps (`max_bytes_billed`) and row caps; write/DDL scopes require explicit Passkey grant. | Structured JSON/CSV tables saved to `world/app-run/v1` + A2UI table view; downstream `docparse` or Python episodes consume by SHA-256. |
| **2. On-Prem Compute & Creative MCPs** | **Blender MCP**, **Docparse (`v0.71.0`)**, CAD/BIM, `agentq` | Local `stdio` (`transport: "stdio"` / `docparse`) | Sandboxed working directory restricted strictly to episode worktree or `app-runs/<app>/<run-id>/`; no network; symlink/traversal/protected-path guards; bounded CPU/wall-clock timeout. | Binary renders & deliverables (`.png`, `.glb`, `.blend`, `.docx`, `.dxf`, `.ifc`) served via `/surface/app-runs/blob?download=1` and readable by vision agents via `workspace-read-image`. |
| **3. Browser MCP (Chrome / Playwright)** | **Chrome DevTools MCP**, Playwright MCP | Local `stdio` spawning an isolated Chromium profile | **Zero personal browser state:** ephemeral `--user-data-dir` per episode (no personal cookies, passwords, or extensions). **Domain allowlist grant** (`connector:chrome:browse:<domain-glob>`). Read/navigate/screenshot allowed under read budget; form submits, downloads, or authenticated sessions gated behind explicit `connector:chrome:act` or Passkey `#review/<id>` approval. | Screenshots saved as content-addressed PNG artifacts (immediately inspectable by agents via `workspace-read-image` and humans on `/surface`); DOM/console/network traces recorded for provenance. |
| **4. First-Party Tailnet Web Apps** | `sunholo-platform`, `cphu-aipla-app`, `daneel` | Streamable HTTP over loopback/tailnet (`w-first-party-web-apps-and-connectors.md`) | Scoped bearer/OIDC token injected host-side; read-only observability endpoints separate from write/mutation endpoints; full ledger attribution. | Cross-app summaries and A2UI cards projected directly onto `/surface`. |

---

## 3. Marketplace & Packaging Contract

Building on `w-app-registry.md` and `w-world-app-model.md`, each installable App package (`apps/<name>/`) declares:

1. **`app.json` (`world/app/v1`):** title, summary, archetype (`cloud-data` | `on-prem-tool` | `browser` | `web-app`), connector manifest reference, required `Mcp.Call` grant scopes, input/output MIME types, and optional A2UI workbench schema.
2. **`<name>.connector.json` (`world/connector/v1`):** transport (`stdio` | `http`), tool list (`read` vs `write`), timeout, byte/row caps, and required secret handles (`world-secret:<name>` — resolved host-side via Row 294, never stored in the app manifest!).
3. **Human + Agent Parity:**
   - **Humans** browse installed apps in `/surface` `#apps`, click to open the app's workbench pane, upload/configure inputs, preview results inline, and download outputs.
   - **Agents / Episodes** receive the exact same app's tools via `connector__<name>__<tool>` when granted in their preset (or dynamically requested via `#review/<id>`).
   - **Chaining:** an app's `world/app-run/v1` output can be piped into another app's input (both via a "Send to App…" button in `/surface` and via `input_run_ref` over MCP).

---

## 4. Phased Implementation Plan

- **M1 (Shipped / In Flight):**
  - Streamable HTTP connector (`host/connector/http.go`, PR #925) + offline `docparse` v0.71.0 connector (PRs #925, #947, #1022).
  - Universal `/surface/blob?download=1` + `world/app-run/v1` artifact store + interactive **Docparse Workbench** in `/surface` `#apps`.
- **M2 — Blind Credentials for Cloud MCPs (Row 294 M1/M2):**
  - Ratify `w-credential-egress-proxy.md` §7 decisions, ship host-side secret injection (`0600` files + 1Password `op`) for `transport: "http"` connectors, and wire **BigQuery MCP** + **Google Analytics MCP** as the first two cloud-data marketplace apps with read-only query/row caps.
- **M3 — Confined Browser MCP (Chrome DevTools / Playwright):**
  - Ephemeral-profile Chromium launcher (`--user-data-dir` per episode, domain allowlist grant, Passkey gate on write actions) + automatic screenshot capture into `world/app-run/v1` + `workspace-read-image` integration.
- **M4 — On-Prem Creative MCPs & App-to-App Chaining:**
  - Wire **Blender MCP** (confined render output → `world/app-run/v1` `.png`/`.glb` preview & download), add **"Send output to App…"** chaining in `/surface` and `input_run_ref` in MCP, and publish signed catalog entries via `w-app-registry.md`.
