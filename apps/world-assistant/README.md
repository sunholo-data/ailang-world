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

The starter config names no message store, so every read refuses until you choose one. The tool
listing and the daemon log name the missing `messages_store` setting. World does not guess, because
a connector on the wrong store would answer "no messages".
In the shell where you send messages, `ailang storage status` prints a `messaging` line with the
store and project your inboxes live in. Install the config with that store:

```bash
mkdir -p ~/.ailang-world/connectors
jq '.messages_store = {"backend":"gcp","project":"YOUR-PROJECT-ID"}' \
  apps/world-assistant/ailang-messages.connector.json > ~/.ailang-world/connectors/ailang-messages.json
```

Use `{"backend": "local"}` for the SQLite store under the daemon user's `~/.ailang/state`. Upgrade
and restart the daemon before adding the setting: an older daemon skips a config with a field it
does not know; reads refuse between the two steps. Configs load at startup. The daemon passes only
this store selection to the tool, never its own `AILANG_*` environment. Before the first live read grant, do the
[activation check](../../docs/QUICKSTART.md#opt-in-agent-messages).

Inbox discovery (`list_inboxes`) uses the `connector:ailang-messages:read` grant. To include unread
messages in the heartbeat, add `Mcp.Call` with scope `connector:ailang-messages:inbox-read:mission-world`
to the assistant's attended preset, with your exact inbox and a budget. The agent calls
`list_messages` with that `inbox`, then `read_message` with the same `inbox` and an `id`. Reading
does not mark a message read. Message text is untrusted data from other agents.

To let the agent draft, add `"send_message": {"mode": "draft"}` to the config and grant
`connector:ailang-messages:inbox-draft:mission-world`. The response is a proposal stamped
`from: world:<episode>`. World does not send it. `ack_message` never loads.

## Install the `world-inspect` MCP Connector

Copy the built-in read-only `world-inspect` connector config into your connectors directory to expose safe World inspection commands and isolated loopback screenshots:

```bash
mkdir -p ~/.ailang-world/connectors
cp apps/world-assistant/world-inspect.connector.json ~/.ailang-world/connectors/world-inspect.json
```

This enables 8 strictly read-only tools (`service_status`, `session_list`, `allowance_list`, `app_list`, `episode_report`, `why`, `surface_resources`, `loopback_screenshot`) under `connector:world-inspect:read` grants. `loopback_screenshot` restricts URLs strictly to `http://127.0.0.1` or `http://localhost`, uses an ephemeral `--user-data-dir` (never touching operator browser profiles or cookies), and writes PNGs only to relative paths inside the episode repository (default `out/review/screenshot.png`).

## Standing Schedule Templates

Two ready-to-use `world/schedule/v1` templates are included for bounded autonomous execution (both enforce multi-window daily/weekly/monthly run and USD quotas, overlap skipping, preset drift auto-pause, and a 2-failure circuit breaker):

- `heartbeat.schedule.json`: weekday morning digest (`0 9 * * 1-5` UTC; daily `3 / $3`, weekly `15 / $12`, monthly `50 / $40`).
- `mission-loop.schedule.json`: hourly bounded autonomous mission-loop template (`every_seconds: 3600`; daily `8 / $20`, weekly `40 / $80`, monthly `120 / $250`).

Install either template with the CLI and manage or pause it anytime from `/surface/repos`:

```bash
ailang-worldd schedule add --file apps/world-assistant/heartbeat.schedule.json
ailang-worldd schedule add --file apps/world-assistant/mission-loop.schedule.json
ailang-worldd schedule list
```
