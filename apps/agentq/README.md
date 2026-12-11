# Agent Session Search (`agentq`)

Read-only World App and MCP connector over the Studio's redacted agent-session Parquet archive (`~/archive/parquet`, covering `studio` and `laptop` Claude/Codex/Pi/Agy sessions) backed by local DuckDB.

## Install the `agentq` MCP Connector

Requires `agentq-mcp` installed from `sunholo-data/agentq` (`ailang install --path . --bin-dir ~/.local/bin`) and `/opt/homebrew/bin/duckdb`.

```bash
mkdir -p ~/.ailang-world/connectors
cp apps/agentq/agentq.connector.json ~/.ailang-world/connectors/agentq.json
chmod 600 ~/.ailang-world/connectors/agentq.json
```

Exposes 6 strictly read-only tools under `Mcp.Call=connector:agentq:read:<budget>` (or per-tool `connector:agentq:<tool>:<budget>`):
- `weekly` — weekly token/session rollups (`sessions.parquet`)
- `projects` — repos ranked by output tokens (`sessions.parquet`)
- `models` — calls and tokens per tool and model (`calls.parquet`)
- `sessions` — sessions for one repo (`sessions.parquet`; supports `pin_args` on `repo`)
- `grep` — case-insensitive substring search over redacted `lines/` Parquet (partition-pruned by `since`)
- `session_excerpt` — paginated read of redacted lines for one `session` and `YYYY-MM` month

Arbitrary `sql` is never exposed, and unredacted `~/archive/agent-sessions/` JSONL is never touched.

## Publish the World App Manifest

```bash
mkdir -p ~/.ailang-world/apps
cp apps/agentq/app.json ~/.ailang-world/apps/agentq.json
ailang-worldd app check ~/.ailang-world/apps/agentq.json
```

Note: `world/app/v1` template grants cover `Workspace.*`/`Ailang.*`; attach the connector grant at episode start (`--grant Mcp.Call=connector:agentq:read:20`) or via a standing allowance.
