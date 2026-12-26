# Cloud Storage (`gcs`)

Read-only Google Cloud Storage explorer powered by live-executed AILANG validation (`apps/gcs/app.ail`) and Google's official Cloud Storage MCP (`https://storage.googleapis.com/storage/mcp`) with Row 294 blind ADC credentials (`file0600_path`).

## Install the `gcs` MCP Connector

Uses your existing `0600` gcloud Application Default Credentials (`~/.config/gcloud/application_default_credentials.json`) and Google's official `mcp_proxy_bundle.cjs` stdio proxy:

```bash
mkdir -p ~/.ailang-world/connectors
sed "s|/Users/operator|$HOME|g" apps/gcs/gcs.connector.json > ~/.ailang-world/connectors/gcs.connector.json
chmod 600 ~/.config/gcloud/application_default_credentials.json ~/.ailang-world/connectors/gcs.connector.json
```

If `node` is installed elsewhere (e.g. via `nvm`), update `command[0]` to `which node`.

Allowlisted tools (all `mode: "read"`):
- `list_buckets`, `get_bucket_metadata`, `list_objects`, `get_object_metadata`, `read_object`

Attach the read-only connector grant at episode start (`--grant Mcp.Call=connector:gcs:read:20`) or via a standing allowance. Every run writes an immutable `app-run:gcs/<run-id>/output.json` artifact that opens directly in Document Studio (`#apps/files`).
