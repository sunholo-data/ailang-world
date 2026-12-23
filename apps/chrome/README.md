# Confined Browser App (`chrome`)

Implements Row 323 M3 (`design_docs/planned/w-mcp-app-marketplace-and-browser-confinement.md`): an ephemeral-profile, domain-allowlisted headless Chromium MCP connector and World App package.

## Confinement Invariants

1. **Zero personal browser state:** every Chromium invocation runs inside a fresh ephemeral `HOME` and `--user-data-dir` (with `--incognito`, `--no-first-run`, `--disable-extensions`, `--disable-sync`, `--password-store=basic`, and `--use-mock-keychain`) that is deleted before the tool call returns.
2. **Domain allowlist (`Mcp.Call` scopes):**
   - `connector:chrome:browse:<domain-glob>` authorizes `screenshot` and `dump_dom` strictly on matching `https://` hosts (or `http://` on `127.0.0.1` / `localhost` / `::1`) and passes `--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE ...` to Chromium so subresources and client-side redirects cannot resolve ungranted domains.
   - `connector:chrome:act:<domain-glob>` (or `connector:chrome:act` paired with a granted `browse:<domain-glob>`) gates `download` and `act` (defaulting `act` to `mode: "draft"` for Passkey `#review/<id>` approval).
   - Generic `connector:chrome:read`, bare `*` / `*.*` / `*.<tld>` globs, `file://` / `javascript:` / `data:` / `chrome://` URLs, plain `http://` to non-loopback hosts, and private/link-local/metadata IPs are refused.
3. **Composable `world/app-run/v1` artifacts & `workspace-read-image`:**
   - Every run writes an immutable `run.json` and artifact under `<worldDir>/app-runs/chrome/<run-id>/`, surfaced via `GET /surface/app-runs.json?app=chrome` and `GET /surface/app-runs/blob?app=chrome&run=<run-id>&file=<file>&download=1`.
   - Supplying an optional worktree-relative `out_path` writes screenshots (`*.png`) into the episode worktree (enforcing symlink, traversal, protected-prefix, and `package:<dir>` guards) so vision agents can inspect them immediately via `workspace-read-image`.
