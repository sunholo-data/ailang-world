# World OS Assistant (`world-assistant`)

Canonical World App MVP providing a calm voice, text, and file front door that routes requests to installed World Apps, active MCP Connectors, or confined episodes (see `design_docs/planned/w-world-os-assistant.md`).

## Publish the World App

Copy `app.json` into your local World apps catalog so `ailang-worldd` surfaces it in `/surface/apps.json` and `/surface/directory.json`:

```bash
mkdir -p ~/.ailang-world/apps
cp apps/world-assistant/app.json ~/.ailang-world/apps/world-assistant.json
```

Validate or inspect the app manifest with `ailang-worldd app list` (or open the Surface composer and switch to the **Apps** tab).

## Install the `ailang-messages` MCP Connector

Copy the ready-to-use read-only connector config into your connectors directory (configured via `--connectors-dir`, default `~/.ailang-world/connectors`):

```bash
mkdir -p ~/.ailang-world/connectors
cp apps/world-assistant/ailang-messages.connector.json ~/.ailang-world/connectors/ailang-messages.json
```

This enables read-only tools (`list_messages`, `read_message`, `list_inboxes`) under `connector:ailang-messages:read` grants. To allow write actions (`ack_message` or `send_message`), explicitly add those tools with `"mode": "write"` (or `"mode": "draft"` for review-only proposals) and grant the exact `connector:ailang-messages:<tool>` scope on the episode.
