# Sentry Error Triage (`sentry`)

Read-only Sentry World App powered by live-executed AILANG triage planning and fix-brief generation (`apps/sentry/app.ail`) plus a Row 294 blind-credential Streamable HTTP MCP connector (`apps/sentry/sentry.connector.json`).

## 1. Store Read-Only Auth Token with `chmod 600` (Blind Credentials)

Create a Sentry Auth Token with strictly read-only scopes (`project:read`, `event:read`, `org:read`) and store it outside any repository worktree with mode `0600`:

```bash
mkdir -p ~/.ailang-world/secrets
chmod 700 ~/.ailang-world/secrets
printf '%s\n' 'sntrys_YOUR_READ_ONLY_TOKEN' > ~/.ailang-world/secrets/sentry.token
chmod 600 ~/.ailang-world/secrets/sentry.token
```

The World host injects `Authorization: Bearer ${secret.SENTRY_AUTH_TOKEN}` on outbound HTTPS calls to `https://mcp.sentry.dev/mcp` and redacts any echoed token from responses and errors. Agents never see the token file.

## 2. Install the `sentry` MCP Connector

```bash
mkdir -p ~/.ailang-world/connectors
sed "s|/Users/operator|$HOME|g" apps/sentry/sentry.connector.json \
  > ~/.ailang-world/connectors/sentry.json
chmod 600 ~/.ailang-world/connectors/sentry.json
```

Allowlisted tools (all `mode: "read"`, matching `https://mcp.sentry.dev/mcp`):
- `find_organizations` — list organizations visible to the read-only token
- `find_projects` — list projects visible to the read-only token
- `list_issues` — list unresolved or filtered issues for an org/project
- `search_issues` — search issues with Sentry query syntax
- `get_issue_details` — inspect metadata, counts, and latest event details for one issue

## 3. Publish the World App Manifest

```bash
mkdir -p ~/.ailang-world/apps
cp apps/sentry/app.json ~/.ailang-world/apps/sentry.json
ailang-worldd app check ~/.ailang-world/apps/sentry.json
```

Note: `world/app/v1` template grants cover `Workspace.*`/`Ailang.*`; attach the read-only connector grant at episode start (`--grant Mcp.Call=connector:sentry:read:20`) or via a standing allowance.
