# BigQuery Analytics (`bigquery`)

Read-only BigQuery World App powered by live-executed AILANG planning (`apps/bigquery/app.ail`) and a Row 294 blind-credential MCP connector (`apps/bigquery/bigquery.connector.json`) backed by Google's official [MCP Toolbox for Databases](https://github.com/googleapis/mcp-toolbox) (`toolbox --prebuilt bigquery --stdio`).

## 1. Install Google MCP Toolbox & Set Up the Connector

Install Google's official published BigQuery MCP server and run interactive connector setup:

```bash
brew install mcp-toolbox
ailang-worldd connector setup bigquery
```

What setup does:
- Resolves the installed `toolbox` binary path.
- Detects your default `gcloud` project (`gcloud config get-value project`), warns that **BigQuery queries will be billed to that GCP project**, and refuses to leave `your-gcp-project-id` or any placeholder behind.
- Verifies your read-only credential file (`~/.config/gcloud/application_default_credentials.json` or a read-only service account JSON with `roles/bigquery.dataViewer` + `roles/bigquery.jobUser`) exists outside the repo with exact mode `0600`.
- Asks before overwriting any existing working connector config.

The World host injects the resolved credential path into `GOOGLE_APPLICATION_CREDENTIALS` via `provider: "file0600_path"` strictly for the connector child process at call time, and redacts both the path and file contents from any leaked output or errors. Agents never see the secret file.

## 2. Verify Live Against Upstream `tools/list`

```bash
ailang-worldd connector verify bigquery
# or verify all installed connectors read-only:
ailang-worldd doctor --online
```

Allowlisted tools (all `mode: "read"`, matching `toolbox --prebuilt bigquery`):
- `list_dataset_ids` — list accessible datasets
- `list_table_ids` — list tables in a dataset
- `get_dataset_info` — inspect dataset metadata
- `get_table_info` — inspect table schema and metadata
- `execute_sql` — run a single-statement `SELECT`/`WITH` query validated by Z3-verified `apps/bigquery/app.ail`

## 3. Publish the World App Manifest

```bash
mkdir -p ~/.ailang-world/apps
cp apps/bigquery/app.json ~/.ailang-world/apps/bigquery.json
ailang-worldd app check ~/.ailang-world/apps/bigquery.json
```

Note: `world/app/v1` template grants cover `Workspace.*`/`Ailang.*`; attach the read-only connector grant at episode start (`--grant Mcp.Call=connector:bigquery:read:20`) or via a standing allowance.
