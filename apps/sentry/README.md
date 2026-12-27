# Sentry Error Triage (`sentry`)

Read-only Sentry World App powered by live-executed AILANG triage planning and fix-brief generation (`apps/sentry/app.ail`) plus a Row 294 blind-credential Streamable HTTP MCP connector (`apps/sentry/sentry.connector.json`).

## 1. Set Up the `sentry` Connector (1Password First)

Run the interactive setup command:

```bash
ailang-worldd connector setup sentry
```

What setup does:
- **1Password first (recommended — zero plaintext token on disk):** When the `op` CLI is installed, setup lists matching 1Password item titles only (never reading secret values during discovery), lets you pick your Sentry token item (for example `SENTRY_ACCESS_TOKEN`, field `credential`), and writes an `op://<vault>/<item>/<field>` reference with `provider: "op"`.
- **Mode-`0600` file fallback:** If `op` is not installed or you choose a local file, setup reads the token via a hidden TTY prompt (never in shell history or process arguments) and writes `~/.ailang-world/secrets/sentry.token` with mode `0600`.
- **No placeholders left behind, no unasked overwrites:** Setup validates readiness before finishing and asks before overwriting an existing working connector or token.

The World host injects `Authorization: Sentry-Bearer ${secret.SENTRY_AUTH_TOKEN}` on outbound HTTPS calls to `https://mcp.sentry.dev/mcp` (required by `mcp.sentry.dev` for Sentry API tokens; `Authorization: Bearer` is reserved for OAuth access tokens) and redacts any echoed token from responses, errors, and run records. Agents never see the token.

For unattended scheduled runs with 1Password, optionally store a dedicated 1Password Service Account token at `~/.ailang-world/secrets/op-service-account.token` (`chmod 600`).

## 2. Verify Live Against Upstream `tools/list`

```bash
ailang-worldd connector verify sentry
# or verify all installed connectors read-only:
ailang-worldd doctor --online
```

Allowlisted tools (all `mode: "read"`, verified against `https://mcp.sentry.dev/mcp`):
- `whoami` — verify authentication and identify the token owner
- `find_organizations` — list organizations visible to the read-only token (used automatically if no organization slug is supplied)
- `find_projects` — list projects in an organization
- `search_issues` — search issues (`organizationSlug`, `projectSlugOrId`, `query`, `limit`, `period`, `sort`, `regionUrl`, `fresh`; severity levels are folded into `query` as `level:<level>`)
- `get_issue_details` — inspect metadata, tags, stack trace, and breadcrumbs for one issue (`organizationSlug` + `issueId` or `issueUrl`)

## 3. Publish the World App Manifest

```bash
mkdir -p ~/.ailang-world/apps
cp apps/sentry/app.json ~/.ailang-world/apps/sentry.json
ailang-worldd app check ~/.ailang-world/apps/sentry.json
```

Note: `world/app/v1` template grants cover `Workspace.*`/`Ailang.*`; attach the read-only connector grant at episode start (`--grant Mcp.Call=connector:sentry:read:20`) or via a standing allowance.
