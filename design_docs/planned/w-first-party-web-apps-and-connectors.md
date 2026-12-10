# First-Party Web Apps & Connectors — World-as-Tool-Broker (`w-first-party-web-apps-and-connectors`)

**Status:** Planned design (Morning Audit Item #14).
**Builds on:** `w-world-connectors.md` (Row 277), `w-world-app-model.md` §14, `transport: "docparse"` (Item #12), and `transport: "http"` Streamable HTTP MCP (Item #13).

---

## 1. Problem

First-party web applications such as `sunholo-platform` and `cphu-aipla-app` (FastAPI backends + React SPAs) need AI agents that can:
1. Inspect workspace files and parse user-uploaded documents (`docx`, `pdf`, `xlsx`, `pptx`) deterministically and offline.
2. Call domain APIs and internal MCP endpoints without exposing service credentials to the agent or embedding raw API keys in the browser.
3. Propose or execute state-changing actions under human approval, with full provenance and replayable audit logs.

Embedding third-party or React bundles directly into `ailang-worldd`'s `/surface/` UI would weaken `/surface/`'s strict Content-Security-Policy (`script-src 'self'`, no inline scripts, no cross-origin frames) and couple application release cycles to the daemon. Conversely, letting FastAPI invoke unbrokered LLMs and subprocesses directly bypasses World's confinement, grant budgets, and audit ledger.

---

## 2. Core Pattern: World-as-Tool-Broker

First-party web apps run on their **own origin and port** (e.g., behind Tailscale or a local reverse proxy) and treat `ailang-worldd` as their **confined tool broker and execution plane**:

```text
Browser (React SPA, own origin)
   │  HTTPS / Tailscale (app auth)
   ▼
FastAPI Backend (sunholo-platform / cphu-aipla-app)
   ├─► GET http://127.0.0.1:7644/surface/*.json        (read-only state discovery)
   ├─► Bind per-thread World session                   (Standing Allowance, pinned SHA-256)
   └─► Route agent turns / tool calls via World /mcp/
          │
          ▼
   ailang-worldd (Host Broker + Connector Gateway)
      ├─► transport: "docparse"  ──► local offline `docparse` (worktree-confined via toolprobe)
      ├─► transport: "http"      ──► Streamable HTTP MCP (loopback / HTTPS, blind file0600 secrets)
      ├─► transport: "stdio"     ──► local stdio MCP servers (minimal env, redacted output)
      └─► mode: "draft" / "write"──► #review/<id> Passkey gate on /surface/
```

### 2.1 Read-Only Discovery via `/surface/*.json`
FastAPI queries `ailang-worldd`'s loopback JSON projections (`/surface/resources.json`, session status, episode reports) to render live status, health warnings, and pending approval links in the React UI. Because these endpoints are read-only JSON, the React app never loads scripts from `/surface/` and `/surface/`'s CSP remains completely untouched.

### 2.2 Per-Thread World Sessions via Standing Allowances
Each user conversation thread or project workspace in `sunholo-platform` or `cphu-aipla-app` binds a dedicated World episode session backed by an operator-approved **Standing Allowance**:
- **Pinned configuration:** The allowance pins the preset, exec profile, and every connector manifest (`world/connector/v1`) by SHA-256 digest. Editing a connector config invalidates the allowance until re-approved.
- **Explicit budgets:** Each thread receives bounded `Mcp.Call` budgets (`connector:<name>:read` for read-only tools; `connector:<name>:<tool>` for individual `draft` or `write` tools).
- **Worktree isolation:** Uploaded or synced thread documents live in the episode's confined worktree; agents cannot traverse `..` or follow symlinks outside it.

### 2.3 Routing AI Tool Calls Through `/mcp/` + Connectors
Rather than handing agents raw shell access or ambient API keys, the web app's agent loop routes tool calls through World's `/mcp/` gateway.

> **Naming convention (MCP tool name vs. `Mcp.Call` grant scope):**
> - **MCP tool names** projected over `/mcp/` use **double underscores**: `connector__<name>__<tool>` (for example, `connector__docparse__parse`, `connector__docparse__formats`, `connector__docparse__convert`).
> - **Preset `Mcp.Call` grant scopes** use **colons**: `connector:<name>:read` for read-only tools (covering both `connector__docparse__parse` and `connector__docparse__formats`), and `connector:<name>:<tool>` for individual `draft` or `write` tools (for example, `connector:docparse:convert`).

- **Offline document intelligence (`transport: "docparse"`):**
  - `connector__docparse__parse` (`mode: "read"`, grant scope `connector:docparse:read`) and `connector__docparse__formats` (`mode: "read"`, grant scope `connector:docparse:read`) run local `docparse` offline and deterministically via `toolprobe.OutputEnv` (scrubbed env, isolated `--output-dir` temp directory so the episode worktree stays clean, bounded stdout/stderr, timeout).
  - `connector__docparse__convert` (`mode: "write"`, grant scope `connector:docparse:convert`) invokes `docparse <input> --convert <output> [--reference-doc <ref>]`, writes strictly inside the episode worktree, and requires the explicit per-tool grant `connector:docparse:convert`, never covered by `connector:docparse:read`.
- **App & SaaS APIs (`transport: "http"` — Streamable HTTP MCP):**
  - Connects to the FastAPI app's own loopback MCP endpoint (`http://127.0.0.1:<port>/mcp`, `http://localhost:<port>/mcp`, or `http://[::1]:<port>/mcp`) or remote HTTPS MCP servers (`https://...`). Plain `http://` to non-loopback hosts is rejected at config parse time.
  - Injects blind host credentials from `file0600` secrets (e.g., `Authorization: Bearer <secret>` or explicit `${secret.<NAME>}` headers) and passes every JSON or `text/event-stream` SSE response and error through `Redact` before returning to the agent or writing to the ledger.
  - Every connector result carries `Truth: "CLAIMED"` and `request_sha256` / `response_sha256` provenance hashes.

### 2.4 Passkey-Gated Writes Without Weakening `/surface/` CSP
- **Draft-first mutations:** High-impact external writes (creating tickets, sending emails, modifying production records) are declared `mode: "draft"` in `world/connector/v1`. Calling them produces a `DraftProposal` packet surfaced in `/surface/#review/<id>` without touching the upstream service.
- **Passkey approval handoff:** The React UI displays a deep link to `https://<studio-tailnet>/surface/#review/<id>`. The human approves with a Passkey directly on `/surface/`'s origin; FastAPI polls `/surface/*.json` to observe completion and resume the thread.
- **Zero CSP relaxation:** `/surface/` never embeds third-party iframes, never allows `unsafe-inline` / `unsafe-eval`, and never shares session cookies with first-party web apps.

---

## 3. Security Invariants

1. **Default-deny allowlists:** Only tools declared in a pinned `world/connector/v1` manifest and matched by a session `Mcp.Call` grant are projected or callable.
2. **Blind host secrets:** Neither the React frontend nor the confined agent ever sees connector tokens; secrets are read on demand from outside-repo `0600` files and redacted from all responses/errors.
3. **Subprocess scrubbing (AC10):** All host-side subprocess connectors (`docparse`, `gh-read`, `ailang-messages`, `world-inspect`) route through `host/toolprobe.OutputEnv` with minimal allowlisted environments.
4. **Loopback or TLS only for HTTP MCP:** `transport: "http"` refuses plain `http://` to any non-loopback host, refuses userinfo in URLs, refuses HTTP redirects, and enforces response size and timeout caps.

---

## 4. Adoption Checklist for First-Party Apps

1. Expose a loopback Streamable HTTP MCP endpoint (`/mcp`) from the FastAPI app for domain-specific read/draft tools.
2. Author a `world/connector/v1` manifest (e.g., `apps/sunholo-platform/platform.connector.json`) pinning the loopback URL, `file0600` service token, and per-tool `mode` (`read` vs `draft`).
3. Include `apps/docparse/docparse.connector.json` in the app's preset for offline document parsing/conversion.
4. Approve a Standing Allowance binding the preset and connector SHA-256 digests, and bind one World episode per user thread.
