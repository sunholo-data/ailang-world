# BigQuery Analytics (`bigquery`)

Read-only BigQuery World App powered by live-executed AILANG planning (`apps/bigquery/app.ail`) and a Row 294 blind-credential MCP connector (`apps/bigquery/bigquery.connector.json`).

## 1. Store Service Account Key with `chmod 600` (Blind Credentials)

Keep your read-only GCP service account JSON (`roles/bigquery.dataViewer` + `roles/bigquery.jobUser`) outside any repository worktree with mode `0600`:

```bash
mkdir -p ~/.ailang-world/secrets
chmod 700 ~/.ailang-world/secrets
cp /path/to/readonly-bigquery-sa.json ~/.ailang-world/secrets/bigquery-sa.json
chmod 600 ~/.ailang-world/secrets/bigquery-sa.json
```

The World host injects `GOOGLE_APPLICATION_CREDENTIALS` strictly into the connector child process at call time and redacts any leaked secret bytes from responses and errors. Agents never see the secret file.

## 2. Install the `bigquery` MCP Connector

```bash
mkdir -p ~/.ailang-world/connectors
sed "s|/Users/operator|$HOME|g" apps/bigquery/bigquery.connector.json \
  > ~/.ailang-world/connectors/bigquery.json
chmod 600 ~/.ailang-world/connectors/bigquery.json
```

If `npx` is installed elsewhere (check `which npx`), update `command[0]` in `~/.ailang-world/connectors/bigquery.json` to that absolute path.

Allowlisted tools (all `mode: "read"`):
- `list_datasets` — list accessible datasets
- `list_tables` — list tables in a dataset
- `get_table_schema` — inspect table columns and types
- `execute_sql_readonly` — run a single-statement `SELECT`/`WITH` query under bounded row (`1..1000`) and `max_bytes_billed` (`1 MiB..10 GiB`) caps

## 3. Publish the World App Manifest

```bash
mkdir -p ~/.ailang-world/apps
cp apps/bigquery/app.json ~/.ailang-world/apps/bigquery.json
ailang-worldd app check ~/.ailang-world/apps/bigquery.json
```

Note: `world/app/v1` template grants cover `Workspace.*`/`Ailang.*`; attach the read-only connector grant at episode start (`--grant Mcp.Call=connector:bigquery:read:20`) or via a standing allowance.
