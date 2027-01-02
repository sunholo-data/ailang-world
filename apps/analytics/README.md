# Google Analytics (GA4) (`analytics`)

Read-only Google Analytics 4 World App powered by live-executed AILANG planning (`apps/analytics/app.ail`) and a blind-credential MCP connector (`apps/analytics/analytics.connector.json`) backed by Google's official [Google Analytics MCP server](https://github.com/googleanalytics/google-analytics-mcp) (`analytics-mcp`).

## 1. Install `analytics-mcp` & Set Up the Connector

Ensure `uvx` (or a locally installed `analytics-mcp` binary) is available, grant your Google credentials the `https://www.googleapis.com/auth/analytics.readonly` scope, and run interactive connector setup:

```bash
brew install uv
ailang-worldd connector setup analytics
```

What setup does:
- Resolves `analytics-mcp` directly if installed on `PATH`, or falls back to `uvx analytics-mcp`.
- Verifies your read-only credential file (`~/.config/gcloud/application_default_credentials.json` or a read-only service account JSON with GA4 Viewer role) exists outside the repo with exact mode `0600`.
- Asks before overwriting any existing working connector config.

The World host injects the resolved credential path into `GOOGLE_APPLICATION_CREDENTIALS` via `provider: "file0600_path"` strictly for the connector child process at call time, and redacts both the path and file contents from any leaked output or errors. Agents never see the secret file.

## 2. Verify Live Against Upstream `tools/list`

```bash
ailang-worldd connector verify analytics
# or verify all installed connectors read-only:
ailang-worldd doctor --online
```

Allowlisted tools (all `mode: "read"`, matching `googleanalytics/google-analytics-mcp`):
- `get_account_summaries` — list accessible GA4 accounts and property IDs
- `get_property_details` — inspect configuration details for one GA4 property
- `get_custom_dimensions_and_metrics` — discover custom dimensions and metrics for one property
- `run_report` — run a read-only GA4 Data API report with Z3-verified row/metric/dimension/date caps (`apps/analytics/app.ail`)
- `run_realtime_report` — run a read-only GA4 realtime report over recent active user activity

## 3. Publish the World App Manifest

```bash
mkdir -p ~/.ailang-world/apps
cp apps/analytics/app.json ~/.ailang-world/apps/analytics.json
ailang-worldd app check ~/.ailang-world/apps/analytics.json
```

Note: `world/app/v1` template grants cover `Workspace.*`/`Ailang.*`; attach the read-only connector grant at episode start (`--grant Mcp.Call=connector:analytics:read:20`) or via a standing allowance.
