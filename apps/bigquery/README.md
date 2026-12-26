# BigQuery Analytics (`bigquery`)

Read-only BigQuery World App powered by live-executed AILANG planning (`apps/bigquery/app.ail`) and a Row 294 blind-credential MCP connector (`apps/bigquery/bigquery.connector.json`) backed by Google's official [MCP Toolbox for Databases](https://github.com/googleapis/mcp-toolbox) (`toolbox --prebuilt bigquery --stdio`).

## 1. Install Google MCP Toolbox & Configure Read-Only Credentials (`chmod 600`)

Install Google's official published BigQuery MCP server:

```bash
brew install mcp-toolbox
```

Use either your existing `0600` gcloud Application Default Credentials (`~/.config/gcloud/application_default_credentials.json`) or a read-only GCP service account JSON (`roles/bigquery.dataViewer` + `roles/bigquery.jobUser`) stored outside any repository worktree with mode `0600`:

```bash
chmod 600 ~/.config/gcloud/application_default_credentials.json
```

The World host verifies the file is a regular `0600` file outside the repo tree, injects its resolved path into `GOOGLE_APPLICATION_CREDENTIALS` via `provider: "file0600_path"` strictly for the connector child process at call time, and redacts both the path and file contents from any leaked output or errors. Agents never see the secret file.

## 2. Install the `bigquery` MCP Connector

Replace `YOUR_GCP_PROJECT_ID` with your GCP project ID:

```bash
mkdir -p ~/.ailang-world/connectors
sed -e "s|/Users/operator|$HOME|g" -e "s|your-gcp-project-id|YOUR_GCP_PROJECT_ID|g" \
  apps/bigquery/bigquery.connector.json > ~/.ailang-world/connectors/bigquery.json
chmod 600 ~/.ailang-world/connectors/bigquery.json
```

If `toolbox` is installed elsewhere (check `which toolbox`), update `command[0]` in `~/.ailang-world/connectors/bigquery.json` to that absolute path.

Allowlisted tools (all `mode: "read"`, matching `toolbox --prebuilt bigquery`):
- `list_dataset_ids` — list accessible datasets
- `list_table_ids` — list tables in a dataset
- `get_dataset_info` — inspect dataset metadata
- `get_table_info` — inspect table schema and metadata
- `execute_sql` — run a single-statement `SELECT`/`WITH` query validated by Z3-verified `apps/bigquery/app.ail`
- `execute_sql_readonly` — read-only SQL execution alias

## 3. Publish the World App Manifest

```bash
mkdir -p ~/.ailang-world/apps
cp apps/bigquery/app.json ~/.ailang-world/apps/bigquery.json
ailang-worldd app check ~/.ailang-world/apps/bigquery.json
```

Note: `world/app/v1` template grants cover `Workspace.*`/`Ailang.*`; attach the read-only connector grant at episode start (`--grant Mcp.Call=connector:bigquery:read:20`) or via a standing allowance.
