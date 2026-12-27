# GitHub Triage (`github`)

Read-only GitHub issue & pull-request triage powered by live-executed AILANG planning (`apps/github/app.ail`) and GitHub's official hosted Streamable HTTP MCP (`https://api.githubcopilot.com/mcp/`) with Row 294 blind credentials (1Password `op://` or `file0600`).

## Install the `github` MCP Connector (1Password First)

```bash
ailang-worldd connector setup github
```

- **Recommended (1Password — zero plaintext token on disk):** When the `op` CLI is installed, setup lists matching 1Password item titles only (never reading secret values), lets you pick your read-only GitHub PAT (`issues:read`, `pull_requests:read`, `contents:read`), and writes an `op://<vault>/<item>/<field>` reference.
- **Fallback (`file0600` file):** Setup reads the token via a hidden TTY prompt (never in shell history or process arguments) and writes `~/.ailang-world/secrets/github.token` with mode `0600`.
- **Verify live:** `ailang-worldd connector verify github` or `ailang-worldd doctor --online`.

Allowlisted tools (all `mode: "read"`):
- `list_issues`, `get_issue`, `list_pull_requests`, `get_pull_request`, `search_issues`, `search_code`

Attach the read-only connector grant at episode start (`--grant Mcp.Call=connector:github:read:20`) or via a standing allowance. Every run writes an immutable `app-run:github/<run-id>/output.json` artifact that opens directly in Document Studio (`#apps/files`).
