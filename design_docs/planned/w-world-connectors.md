# Row 277 — World Connectors (`w-world-connectors`) — Design r0

**Status:** r0 draft for Mark's approval (Row 277 exit criterion: *"a design approved by Mark; nothing is built before then"*).
**Origin:** `D-WORLD-137 = A` (`design_docs/planned/w-world-app-model.md` §14), sharpened by live dogfooding on `sunholo-platform` (2026-12-06, where a confined `codex` episode needed read-only GitHub issue/backlog access while keeping `GH_TOKEN` and raw network out of the sandbox, and supporting GitLab/Gitea/Forgejo/Drive/Slack via the same boundary).

---

## 1. Problem
Confined World episodes are offline and hold no external API credentials by design. That protects secrets and prevents unapproved mutations, but it also blocks legitimate read-only situational awareness (reading live issues/PRs on GitHub, GitLab, or Gitea; inspecting Google Drive folders; checking Linear/Slack context) and forces operators to copy-paste external context into prompts.

Hard-coding one custom broker per service (GitHub, GitLab, Bitbucket, Drive, Slack…) does not scale. World already speaks MCP natively; external services increasingly ship MCP servers. What is missing is a **host-side MCP Connector Gateway** that lets World mount any external MCP server under strict grants, argument pinning, blind host credentials, response redaction, and provenance recording.

---

## 2. Core Design: Host-Side MCP Connector Gateway

### 2.1 Connector Declaration (`~/.ailang-world/connectors/<name>.json`, `world/connector/v1`)
A connector is operator-installed host configuration (mode `0600`, pinned by SHA-256 in presets/apps just like exec profiles):

```json
{
  "schema": "world/connector/v1",
  "name": "github-read",
  "transport": "stdio",
  "command": ["/opt/homebrew/bin/github-mcp-server", "stdio"],
  "secrets": {
    "GITHUB_PERSONAL_ACCESS_TOKEN": {
      "provider": "file0600",
      "path": "/Users/voightkampff/.ailang-world/secrets/github-ro.token"
    }
  },
  "tools": {
    "list_issues": {
      "mode": "read",
      "pin_args": {
        "owner": "${episode.repo_owner}",
        "repo": "${episode.repo_name}"
      }
    },
    "get_issue": {
      "mode": "read",
      "pin_args": {
        "owner": "${episode.repo_owner}",
        "repo": "${episode.repo_name}"
      }
    },
    "list_pull_requests": {
      "mode": "read",
      "pin_args": {
        "owner": "${episode.repo_owner}",
        "repo": "${episode.repo_name}"
      }
    },
    "get_pull_request": {
      "mode": "read",
      "pin_args": {
        "owner": "${episode.repo_owner}",
        "repo": "${episode.repo_name}"
      }
    }
  }
}
```

Key properties:
1. **Default-deny tool allowlist:** Only tools explicitly named in `tools` are projected into the episode's MCP tool list (prefixed as `connector:<name>:<tool>`, e.g., `connector:github-read:list_issues`). All other tools offered by the upstream MCP server (e.g., `create_issue`, `merge_pull_request`, `delete_branch`) are hidden and refused at dispatch.
2. **Broker-enforced argument pinning (`pin_args`):** Before forwarding a tool call to the upstream MCP server, the host broker overwrites every pinned key with its resolved value (e.g., `${episode.repo_owner}` / `${episode.repo_name}` derived from the episode's configured repo remote). Even if an agent passes another repo name, the broker enforces the pinned target (or refuses on mismatch).
3. **Blind host credentials:** Secrets are resolved on the host from `file0600` (reusing `host/broker/credential.go`'s outside-repo mode-`0600` rules) or 1Password `op` service account (Row 294 M2). The connector subprocess runs on the host with an explicit minimal env (`buildExecChildEnv` + its declared secrets); the confined agent never sees the token. Every response and error string passes through `redactSecret` before returning to the agent or entering the ledger.
4. **Provider-agnostic:** GitHub, GitLab, Gitea/Forgejo, Bitbucket, Google Drive, Linear, and Slack all use the exact same `world/connector/v1` schema — swapping git providers is just a connector config file, zero Go/AILANG changes.

### 2.2 Per-Tool Modes (`read` | `draft` | `write`)
- **`read`:** Executed immediately on the host under the session's `Mcp.Call` grant budget.
- **`draft`:** Does **not** call the upstream server immediately. Instead, World records a draft decision packet and surfaces it in `#review/<id>` (Row 295) with the exact connector, tool, and arguments; the host executes it only after Passkey approval (matching `D-WORLD-142 = A` for `ailang messages`).
- **`write`:** Requires an explicit per-tool write grant (never covered by a wildcard `:read` grant) and optional Passkey gate.

### 2.3 Grant Model (`Mcp.Call`)
- Effect: `Mcp.Call`
- Scope:
  - `connector:<name>:read` — admits all `mode: "read"` tools listed in connector `<name>`'s pinned config, up to the grant budget.
  - `connector:<name>:<tool>` — admits one specific tool (required for `draft` or `write` tools).
- Preset binding: presets bind `connectors: [{name, sha256}]`, so editing a connector config invalidates standing allowances until re-approved (same security invariant as exec profiles).

### 2.4 Provenance, Replay & `CLAIMED` Boundary
- Every connector call writes a provenance record containing `{connector, connector_sha256, tool, args_effective, request_sha256, response_sha256, response_bytes (redacted), duration_ms, status}`.
- **Replay:** In replay mode, `Mcp.Call` returns the recorded redacted response bytes without spawning or contacting the upstream MCP server (matching `Model.Infer` replay).
- **Truth label:** External connector outputs render as **`CLAIMED`** in Surface and `#review/<id>` because World verified *what was asked and returned*, not what the remote service executed internally (`w-world-app-model.md` §14).

---

## 3. Milestones

- **M1 — Host `stdio` MCP Connector Proxy + Git Provider Read-Only Reference:**
  - `host/connector/` package: `world/connector/v1` loader + SHA-256 pinning, `stdio` MCP client, `tool_allowlist`, `pin_args` resolver (`${episode.repo_owner}`, `${episode.repo_name}`), `file0600` secret provider + `redactSecret`, provenance recording.
  - `Mcp.Call` grant & projection into `/mcp/` tool list for confined episodes.
  - Reference `github-read.json` (and example `gitlab-read.json` / `gitea-read.json`) connector configs + integration tests with a mock stdio MCP server asserting: (a) unlisted tools are hidden & refused, (b) `pin_args` cannot be overridden by the agent, (c) echoed secrets in upstream output are redacted before returning to the agent, and (d) budget exhaustion fails closed.
- **M2 — Streamable HTTP Transport, 1Password Secrets & `draft` Approvals:**
  - Add `transport: "http"` (allowlisted URL + host-injected headers, sharing Row 294's egress proxy primitives).
  - Plug in 1Password `op` service account secret provider (Row 294 M2).
  - Route `mode: "draft"` connector calls into `#review/<id>` Passkey approvals (Row 295).
- **M3 — Deterministic Replay & Surface Audit Cards:**
  - Replay recorded `Mcp.Call` entries offline without upstream connectivity.
  - Render connector calls with `CLAIMED` badges in Surface timeline & `#review/<id>` Conversation & Tools tab.

---

## 4. Open Decisions for Mark
1. **D-CONN-1 (Pin mismatch behavior):** If an agent passes a different `owner`/`repo` than `pin_args`, should World **A (recommended): refuse with a clear error naming the pinned repo**, or **B: silently overwrite with the pinned value**?
2. **D-CONN-2 (GitHub M1 upstream server):** For Connector #1 on Studio, should M1 target **A (recommended): official `github-mcp-server` (or any stdio MCP binary on PATH) with a tiny built-in `gh`-backed fallback**, or **B: external stdio MCP binaries only**?
