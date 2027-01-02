# Blender Studio (`blender`)

On-prem creative 3D World App powered by live-executed AILANG planning (`apps/blender/app.ail`) and a local `stdio` MCP connector (`apps/blender/blender.connector.json`) talking only to your local Blender addon over loopback (`127.0.0.1:9876`).

## 1. Install `blender-mcp` & Set Up the Connector

Ensure Blender is running locally with the BlenderMCP addon listening on `127.0.0.1:9876` and `uvx` (or a local `blender-mcp` binary) is installed, then run interactive setup:

```bash
brew install uv
ailang-worldd connector setup blender
```

What setup does:
- Resolves `blender-mcp` directly if installed on `PATH`, or falls back to `uvx blender-mcp`.
- Pins `BLENDER_HOST` (default `127.0.0.1`) and `BLENDER_PORT` (default `9876`) with zero external credentials and zero outbound network access.
- Installs a mode-`0600` connector manifest at `~/.ailang-world/connectors/blender.connector.json` and asks before overwriting any existing working config.

## 2. Confinement & Allowlisted Tools

All five allowlisted tools are strictly non-destructive (`mode: "read"`):
- `get_scene_info` — inspect the active scene's objects, cameras, lights, and render settings
- `get_object_info` — inspect one named object's transform, mesh stats, and materials
- `get_viewport_screenshot` — capture a bounded viewport PNG (`64..1600px`) into `world/app-run/v1`
- `render_scene` — render the scene (`BLENDER_EEVEE_NEXT`, `BLENDER_EEVEE`, `CYCLES`, or `WORKBENCH`; `64..2048px`, `1..128` samples) into a confined `.png`/`.jpg`/`.webp` artifact in `world/app-run/v1`
- `export_glb` — export the active scene or one named object to a validated glTF binary (`.glb`, `model/gltf-binary`) artifact in `world/app-run/v1`

**Explicitly refused (never allowlisted, Z3-proven in `apps/blender/app.ail`):**
- `execute_blender_code` (arbitrary Python execution inside Blender)
- External asset downloaders (`download_polyhaven_asset`, `download_sketchfab_model`, `generate_hyper3d_model_via_text`)

## 3. Confined Artifact Capture & Preview

Every `.png`/`.jpg`/`.webp` render and `.glb` 3D export returned by the connector is validated, hashed with SHA-256, and persisted under `~/.ailang/world/app-runs/blender/<run-id>/outputs/`:
- Previewed inline in `/surface#apps/blender` and downloadable in one click via `/surface/app-runs/blob?app=blender&run=<id>&file=<name>&download=1`
- Readable by downstream coding/vision agents over MCP via `app-run-list` and `app-run-read` (`mode: "image"` for `.png`, `mode: "metadata"` for `.glb`)

## 4. Verify & Publish

```bash
ailang-worldd connector verify blender
# or check all installed connectors read-only:
ailang-worldd doctor --online

mkdir -p ~/.ailang-world/apps
cp apps/blender/app.json ~/.ailang-world/apps/blender.json
ailang-worldd app check ~/.ailang-world/apps/blender.json
```

Attach the read-only connector grant at episode start (`--grant Mcp.Call=connector:blender:read:20`) or via a standing allowance.
