# GitHub Triage (`github`)

Read-only GitHub issue & pull-request triage powered by live-executed AILANG planning (`apps/github/app.ail`) and GitHub's official hosted Streamable HTTP MCP (`https://api.githubcopilot.com/mcp/`) with Row 294 blind `file0600` credentials.

## Install the `github` MCP Connector

**Recommended (1Password — zero plaintext token on disk):** Store a fine-grained read-only GitHub PAT (`issues:read`, `pull_requests:read`, `contents:read`) in 1Password and set `"secrets"` in `~/.ailang-world/connectors/github.connector.json` to:

```json
"secrets": {
  "GITHUB_TOKEN": {
    "provider": "op",
    "ref": "op://Private/GitHub/token"
  }
}
```

**Alternative (`file0600` file):** Store the token outside any repo with mode `0600`:

```bash
mkdir -p ~/.ailang-world/connectors && mkdir -p -m 700 ~/.ailang-world/secrets
sed "s|/Users/operator|$HOME|g" apps/github/github.connector.json > ~/.ailang-world/connectors/github.connector.json
printf '%s\n' '<GITHUB_READ_ONLY_TOKEN>' > ~/.ailang-world/secrets/github.token && chmod 600 ~/.ailang-world/secrets/github.token ~/.ailang-world/connectors/github.connector.json
```

Allowlisted tools (all `mode: "read"`):
- `list_issues`, `get_issue`, `list_pull_requests`, `get_pull_request`, `search_issues`, `search_code`

Attach the read-only connector grant at episode start (`--grant Mcp.Call=connector:github:read:20`) or via a standing allowance. Every run writes an immutable `app-run:github/<run-id>/output.json` artifact that opens directly in Document Studio (`#apps/files`).
