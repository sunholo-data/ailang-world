# Agent Client Protocol (`w-agent-client-protocol`) — Design

**Status:** Slice 1 (pure-stdlib ACP stdio client + design) implemented; Slices 2–3 planned.

---

## 1. Problem & Protocol Complementarity

AILANG World sits between human operators (browser Surface) and autonomous coding agents (`agy`, Claude Code, Codex, Pi). Today, World speaks two open protocols well — **MCP** for tool capabilities and **AG-UI** for browser streaming — while managing agent harnesses through ad-hoc per-CLI argv flags, background MCP registration races, and brittle stdout/transcript parsers.

**Agent Client Protocol (ACP)** fills the missing middle layer cleanly without overlapping either existing protocol:

| Protocol | Direction | Responsibility in AILANG World |
| :--- | :--- | :--- |
| **MCP** | World → Agent (tools) | Capability-gated World tools (`ailang-read`, `ailang-edit`, `ailang-exec`, connectors, memory) enforced by AILANG grants and Z3 proofs. |
| **ACP** | World ↔ Agent (harness lifecycle) | Structured JSON-RPC 2.0 over stdio: capability negotiation (`fs: false, terminal: false`), synchronous `mcpServers` attachment in `session/new`, prompt turns (`session/prompt`), cancellation (`session/cancel`), permission gating (`session/request_permission`), and canonical streaming updates (`session/update`). |
| **AG-UI** | World → Browser Surface | Real-time projection of episode activity, `#conversation` timeline, `#review/<id>` approvals, and live operator steering controls. |

Adopting ACP resolves three concrete operational failures:

1. **Eliminates the turn-1 MCP attach race (#904):** `session/new` passes World's `mcpServers` synchronously and blocks until the harness confirms the session is ready, guaranteeing World tools are attached before the first `session/prompt`.
2. **Defense-in-depth confinement:** `initialize` explicitly declares `clientCapabilities: {fs: {readTextFile: false, writeTextFile: false}, terminal: false}`, and every inbound `session/request_permission` request is evaluated by a strict World-only policy that allows only World MCP tools (`mcp(world/*)`, `mcp(ailang-world_world/*)`, `world__*`, `ailang-world_world__*`) and hard-denies all native host filesystem, shell, and network tools.
3. **Canonical transcripts across harnesses:** Every ACP harness streams structured `session/update` notifications (`agent_message_chunk`, `tool_call`, `tool_call_update`, `plan`, `user_message_chunk`), which World writes as uniform `acp.session_update` JSONL envelopes into `<sessions>/<ep>.transcript.jsonl`.

---

## 2. Slice 1 — Pure-Stdlib ACP Stdio Client (`host/acp/`)

Slice 1 delivers a zero-external-dependency Go package (`host/acp/`) implementing the ACP JSON-RPC 2.0 stdio client:

- **Wire types (`host/acp/protocol.go`):**
  - `InitializeParams` / `InitializeResult` with explicit `ClientCapabilities{FS: {ReadTextFile: false, WriteTextFile: false}, Terminal: false}` (never omitted on the wire).
  - `MCPServerConfig{Name, Command, Args, Env}` and `SessionNewParams{Cwd, MCPServers}` / `SessionNewResult{SessionID}`.
  - `SessionPromptParams{SessionID, Prompt []ContentBlock}` / `SessionPromptResult{StopReason}` and `SessionCancelParams{SessionID}`.
  - `SessionUpdateParams{SessionID, Update SessionUpdate}` covering `agent_message_chunk`, `user_message_chunk`, `tool_call`, `tool_call_update`, and `plan`.
  - `RequestPermissionParams` / `RequestPermissionResult` for agent-to-client permission gating.
  - `TranscriptEvent{Type: "acp.session_update", Timestamp, SessionID, Update}` as the canonical JSONL record for `<sessions>/<ep>.transcript.jsonl`.
- **Client & transport (`host/acp/client.go`):**
  - `NewClient(r io.Reader, w io.Writer, opts Options) *Client`: newline-delimited JSON-RPC 2.0 reader loop (unbounded line length via `bufio.Reader.ReadBytes`), ID-correlated request/response dispatch, `session/update` fan-out to `OnUpdate` and `TranscriptWriter`, and fail-closed `WorldOnlyPermissionPolicy` handling of `session/request_permission`.
  - `StartStdio(bin, args, stderr, opts)`: launches the ACP subprocess through `host/agentrun.StartWorkerStdio` (scrubbed environment, dedicated process group, zero raw `exec.Command` sites outside `host/agentrun` so AC10(a) remains green).
  - Lifecycle methods: `Initialize`, `NewSession`, `Prompt`, `Cancel`, and `Close`.
- **Verification (`host/acp/client_test.go`):**
  - In-process mock ACP server over `io.Pipe()` verifying capability advertisement (`fs: false`, `terminal: false`), synchronous `mcpServers` attachment before `session/prompt`, streaming updates to both `OnUpdate` and JSONL transcript, World-only permission enforcement (allowing `ailang-world_world/ailang-read`, hard-denying `run_command`/`write_file`/`read_file`), and `session/cancel` + context cancellation.

---

## 3. Slice 2 — Headless ACP Runner in `ailang-worldd run`

Slice 2 wires `host/acp` into `ailang-worldd run` for harnesses configured with `protocol: "acp"` (starting with `agy acp`):

- Launch the harness via `acp.StartStdio`, run `Initialize` + `NewSession(cwd, worldMCPServers)` synchronously, then issue `Prompt`.
- Stream `acp.session_update` JSONL events directly into `<sessions>/<ep>.transcript.jsonl` alongside existing session metadata.
- Extend the `#conversation` transcript parser to render `acp.session_update` entries natively (assistant text chunks, tool call lifecycle cards, and agent plans) without harness-specific regexes.

---

## 4. Slice 3 — Live Surface Steering & Passkey Permission Bridge

Slice 3 connects the long-lived ACP session directly to the Surface AG-UI control plane:

- **Send guidance:** Operators submit follow-up instructions from the Surface, dispatched as subsequent `session/prompt` turns (or queued steering messages) on the active ACP session without restarting the episode.
- **Cancel:** Surface cancel buttons send `session/cancel` to abort an in-flight turn cleanly while keeping the session inspectable.
- **Passkey permission bridge:** When a preset explicitly opts in to interactive escalation for specific drafted actions, a custom `PermissionPolicy` parks the `session/request_permission` call behind a `#review/<id>` WebAuthn Passkey approval card and returns the operator's `allow_once` / `reject_once` decision to the agent; all unapproved native host tools remain unconditionally denied.

---

## 5. Generalized Multi-Harness World Swarms (ACP + M3 `session/narrow` + World Board)

Single-harness swarms (such as `agy`'s native swarm mode) prove the value of parallel workers coordinated on a shared message board, but they are locked to one vendor CLI and rely on prompt-level discipline for workspace and budget boundaries.

Combining three World primitives generalizes this model into **Multi-Harness World Swarms**:

1. **ACP uniform control plane (`host/acp`):** World drives every worker — whether `agy acp`, Claude Code ACP, Codex ACP, or Pi — through the same `initialize` / `session/new` / `session/prompt` / `session/cancel` / `session/update` interface. A coordinator can mix models and harnesses freely within one swarm (e.g., Codex for backend Go, Claude Code for frontend TS, `agy` for verification) with zero harness-specific glue.
2. **Z3-verified `POST /v1/session/narrow` (M3, PR #912):** Before spawning each worker's ACP session, World narrows the parent session into a child grant with **disjoint `package:<dir>` write confinement** and **atomic budget carving**. Because narrowing is Z3-verified at mint time, sibling workers are mathematically prevented from colliding on files or exceeding the parent episode's aggregate budget — even across heterogeneous harnesses.
3. **World-brokered shared message board:** A lightweight board (`post`, `read`, `claim`, `status`) exposed as World MCP tools lets every narrowed worker coordinate through the same audited boundary. Every post, tool call, and `acp.session_update` flows into the episode ledger and projects live onto the Surface over AG-UI, giving operators full provenance, deterministic replay, and per-worker steering/cancellation across the entire swarm.
