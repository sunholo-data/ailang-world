# Gemini & Dev Docs (`docs`)

Grounded read-only documentation search powered by live-executed AILANG validation (`apps/docs/app.ail`) and Google's official hosted Gemini API Docs MCP (`https://gemini-api-docs-mcp.dev`). No credentials required.

## Install the `docs` MCP Connector

```bash
mkdir -p ~/.ailang-world/connectors
cp apps/docs/docs.connector.json ~/.ailang-world/connectors/docs.connector.json
chmod 600 ~/.ailang-world/connectors/docs.connector.json
```

Allowlisted tools (all `mode: "read"`):
- `gemini_search_docs` — search current upstream Gemini API & SDK docs by query and language
- `gemini_get_doc` — retrieve full content of a doc chunk by `chunk_id`

Attach the read-only connector grant at episode start (`--grant Mcp.Call=connector:docs:read:20`) or via a standing allowance. Every run writes an immutable `app-run:docs/<run-id>/output.json` artifact that opens directly in Document Studio (`#apps/files`).
