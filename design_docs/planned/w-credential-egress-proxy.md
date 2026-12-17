# w-credential-egress-proxy — Blind Secret Management & Host-Side Credential-Injecting Egress Proxy — r0

**Status:** **RATIFIED (2026-12-17, Mark, attended)** — `D-PROXY-1=A`, `D-PROXY-2=A`, `D-PROXY-3=A`, `D-PROXY-4=A`. Queue **row 294** is unblocked for unattended M1–M3 implementation.
**Authority:** Mark, attended 2026-12-06 (filed r0) and 2026-12-17 (ratified §7 all A).
**Base:** ailang-world `dev` at `1216b03` (2026-12-06); every `file:line` below was read at this base.

## §1 Why

Apps and agents running inside AILANG World need to call external APIs (SaaS connectors, LLM/media APIs, webhooks, issue trackers, package registries) that require credentials. Today, World proves the "use a secret without seeing it" pattern in exactly one narrow place (`Registry.Publish`), and has no general blind secret broker for Apps or agents.

### Why environment-variable injection is not blind

Passing a secret into a subprocess environment variable (or mounting a secret file readable by the child) is **not** blind secret management:

- Any script or agent-authored code running in that child can read `os.Environ()` / `printenv` / `/proc/self/environ`, print it to stdout/stderr, write it into the worktree, encode it (base64, hex, split substrings), or exfiltrate it in an outbound request body or URL.
- Even benign code leaks environment secrets into crash dumps, debug logs, and HTTP client error traces.
- `host/broker/registry_publish.go` is safe with env injection *only* because the child is a single pinned, trusted binary (`ailang publish`) with constrained flags (`forbiddenPublisherFlags`), an empty synthetic `HOME`, and `redactSecret` over all captured output and errors. That trust boundary collapses the moment the child runs arbitrary agent code, an App script, or a general-purpose runtime.

Closing ambient env inheritance (`buildExecChildEnv` in `host/broker/exec_long.go:1092` and row 292 `w-launched-agent-env-allowlist`) prevents *accidental* leakage of host keys, but does not give sandboxed Apps or agents a way to *use* credentials they are not allowed to *read*.

## §2 Measured facts (2026-12-06, base `1216b03`)

| # | Fact | Evidence |
|---|---|---|
| F1 | World enforces no ambient registry credential at startup and never names the secret value in errors | `host/broker/credential.go:20-43` (`ErrAmbientRegistryCredential`, `AssertNoAmbientRegistryCredential`) |
| F2 | `FileRegistryCredentialProvider` stores only the path (never the bytes), requires an absolute regular file outside the repo root with exact mode `0600`, and re-checks mode on every `Credential()` read | `host/broker/credential.go:55-128` (`NewFileRegistryCredentialProvider`, `Credential`) |
| F3 | `redactSecret` scrubs every occurrence of the secret bytes from output and error strings before returning them to the caller | `host/broker/credential.go:136-141`; `host/broker/registry_publish.go:523,535,542` |
| F4 | `RegistryPublishHandler.childEnvironment` builds the publisher child env from scratch and injects `AILANG_REGISTRY_API_KEY` only on live (non-dry-run) dispatch, with a fail-closed runtime guard on dry-run | `host/broker/registry_publish.go:487-516,645-657` |
| F5 | Brokered exec builds its child environment from scratch (`HOME`, `TMPDIR`, `PATH`, `LANG`, caches, profile `Env`); no host secrets are inherited | `host/broker/exec_long.go:1092-1110` (`buildExecChildEnv`) |
| F6 | Launched agent CLIs still inherit `childenv.Scrubbed(os.Environ())` (which strips only `RegistryVariables`); row 292 (`w-launched-agent-env-allowlist`) closes that gap | `design_docs/world-mission.md` row 292 (`episode_launch.go:534`, `host/childenv/childenv.go:24-58`) |
| F7 | `Secret.Read` is named in World's effect list, but no general secret broker or handler exists | `design_docs/DESIGN.md:282` |
| F8 | `REFERENCES.md` already identifies allowlisted egress via proxies (`srt` / Anthropic `sandbox-runtime`) as the concrete OS-level boundary for network egress | `design_docs/REFERENCES.md:379` |
| F9 | Row 273 Phase 3 (`D-WORLD-142`, Option A recommended) uses the typed-broker pattern for `ailang messages` (read named inboxes, draft outbound messages without exposing store write authority) | `design_docs/world-mission.md:1111` |

## §3 Architecture: Two Complementary Blind Patterns

World should treat blind secret use as **two complementary patterns**, chosen by the risk and generality of the integration:

### Pattern 1 — Typed brokered transitions (high-stakes, fixed-verb)

The host owns the entire operation, constructs the child process or wire request itself, loads the credential on demand, and returns only a typed, redacted result object. The agent/App never crafts raw HTTP requests.

- **Proven today:** `Registry.Publish` (`host/broker/registry_publish.go`) — irreversible public package publish with one-shot attended approval, recomputed tarball hashes, and `FileRegistryCredentialProvider`.
- **Same shape in flight:** Row 273 Phase 3 (`D-WORLD-142 = A` for `ailang messages` read/draft) and Row 286 (`w-app-ai-actions`, `D-WORLD-140 = B`: AILANG AI host-handler where World owns the provider call, key, recording, and replay).
- **When to use:** irreversible actions, narrow domain verbs, or integrations where World must validate semantic invariants before dispatch.

### Pattern 2 — Host-side credential-injecting HTTP(S) egress proxy (general APIs & Apps)

For general Apps, connectors, and agent tools that need to talk to external HTTP(S) APIs without World implementing a bespoke Go handler per endpoint, World runs a **host-side credential-injecting egress proxy**:

```
┌──────────────────────────────┐        local Unix socket / loopback port        ┌───────────────────────────────────────────┐        HTTPS (real auth header)        ┌──────────────────┐
│ Sandboxed Child / App        │ ──────────────────────────────────────────────▶ │ World Host Egress Proxy                   │ ─────────────────────────────────────▶ │ External API     │
│ - no direct external network │   no real secret (or opaque handle              │ 1. Authenticate session / episode         │                                        │ (allowlisted     │
│ - no secrets in env or FS    │   `world-secret:<name>`)                        │ 2. Check grant: host, method/path,        │ ◀───────────────────────────────────── │  origin only)    │
│                              │ ◀────────────────────────────────────────────── │    secret handle, call budget             │        HTTPS response                  └──────────────────┘
└──────────────────────────────┘   response with any echoed secret redacted      │ 3. Load secret on demand (0600 file / op) │
                                                                                 │ 4. Inject real auth header host-side      │
                                                                                 │ 5. Redact echoed secret from resp/errors  │
                                                                                 │ 6. Record EffectRecord (provenance/replay)│
                                                                                 └───────────────────────────────────────────┘
```

Key properties:

1. **Zero secrets in the sandbox.** The child process has no direct internet egress (enforced by OS sandbox / `srt` profile) and no credential in its environment or filesystem. Its only network path is the episode-scoped local proxy endpoint.
2. **No real secret on the child→proxy hop.** Requests carry either an opaque handle (`world-secret:<name>`) or no auth header at all (see §7 `D-PROXY-1`). Even if the child logs its own outgoing requests, no credential appears.
3. **Capability-checked before secret load.** On every request, the host proxy verifies the session's active grant:
   - **Allowlisted host** (exact origin match; no wildcard `*`, no private/link-local/loopback/metadata IP SSRF after DNS resolution).
   - **Allowed HTTP method and path prefix** (e.g. `GET /repos/sunholo-data/*` vs `POST /repos/...`).
   - **Bound secret handle** (the session is granted handle `<name>`, and `<name>` is explicitly bound to that host — a handle for `api.github.com` can never be injected into a request to `evil.example`).
   - **Call budget** (debited before upstream dispatch, fail-closed on exhaustion).
   - If any check fails, the proxy refuses *before* consulting the credential provider.
4. **On-demand secret loading.** Generalising `FileRegistryCredentialProvider` (`host/broker/credential.go:55-128`), providers store only a reference (file path or `op://vault/item/field` URI), never the secret bytes in long-lived memory, config structs, or `String()` output.
5. **Host-side header injection and redirect safety.** The proxy injects the configured header (e.g. `Authorization: Bearer <secret>`, `x-api-key: <secret>`) only on the upstream HTTPS request. Cross-origin redirects (`3xx`) must never forward the injected credential (strip auth or return the `3xx` directly to the child for a fresh grant check).
6. **Response and error redaction.** Before returning anything to the child or writing to logs/records, the proxy scrubs any occurrence of the secret bytes (raw, URL-encoded, and base64-encoded forms) from response headers, response body, and transport error strings.
7. **Provenance and replay.** Every proxied request produces a recorded effect entry under the episode: timestamp, secret handle name (never bytes), target host, method, path, status code, request/response digests (post-redaction), latency, and budget debit.

## §4 Milestones

### M1 — Host proxy + `0600` file provider + grant check + redaction + tests
- Generalise `host/broker/credential.go` into a `CredentialProvider` interface with `FileCredentialProvider` (absolute path outside repo root, mode `0600` re-checked on every read, empty-file refusal) and multi-encoding `redactSecret` (raw + URL-encoded + base64).
- Implement the episode-scoped host-side HTTP(S) egress proxy listener (loopback or Unix socket bound to the episode session).
- Enforce capability grant checks on every request: allowlisted host (with post-DNS private-IP/SSRF block), method/path allowlist, handle-to-host binding, and per-grant call budget.
- Inject the auth header host-side, forward HTTPS upstream, refuse/strip auth on cross-origin redirects, and redact response headers/body/errors.
- Record each proxied call as a World effect record (handle name + digests, never secret bytes).
- **Tests (unit + integration):**
  - Secret-echo test: mock upstream echoes the injected header in response headers, response body, and error payload → child and recorded artifacts see only `[REDACTED:world-secret:<name>]`.
  - Refusal tests: disallowed host, disallowed method/path, mismatched handle-to-host binding, SSRF/loopback target, and budget exhaustion all fail closed with zero credential-provider loads.
  - Redirect test: `302` to a different host never leaks the injected header.
  - Child-env assertion: sandboxed child environment contains no secret bytes.

### M2 — 1Password `op` service account provider + App manifest / preset bindings
- Implement `OpCredentialProvider` backed by the 1Password CLI (`op read op://<vault>/<item>/<field>`) using a host-side service account token (stored in a mode-`0600` file outside any repo, never passed to any child process). Short, bounded timeout and fail-closed on `op` errors without echoing stdout/stderr on failure.
- Extend App manifests and episode presets to declare named secret-handle bindings (`handle`, `hosts`, `methods`/`paths`, `header` template, `budget`), minted via standing allowances or attended `Human.Approve`.
- Startup / mint validation: refuse any manifest or preset whose secret handle is unbound, whose host list is empty or wildcarded, or whose provider reference fails validation.

### M3 — Recorded replay + Surface timeline / audit display
- **Recorded replay:** replay mode serves recorded responses by canonical request digest `(method, host, path, redacted-headers, body-sha256)` with zero network and zero credential loads; a cache miss is a hard error (matching Row 286's replay discipline).
- **Surface timeline & `why`:** display proxied calls in `/surface` and `ailang-worldd why <entry>` with target host, method/path, secret handle badge (never bytes), budget remaining, and a redaction indicator if any echoed bytes were scrubbed.

## §5 Acceptance Criteria

- **AC1 (M1):** A sandboxed child makes an authenticated HTTPS call through the local World proxy using a `0600` file-backed secret handle; the child's env and FS contain no secret bytes; an upstream that echoes the token has it redacted from headers, body, errors, and stored records; disallowed host/method/path/budget calls are refused before the provider is consulted.
- **AC2 (M2):** An App manifest binds a named secret handle backed by a 1Password `op` service account; minting and running the App succeeds without exposing either the `op` service account token or the fetched secret to the child.
- **AC3 (M3):** Replaying a recorded episode reproduces proxied calls offline with zero network and zero credential loads (and fails loudly on request divergence); `/surface` and `why` show the handle name, host, budget debit, and redaction count.

## §6 Risks & Mitigations

| Risk | Mitigation |
|---|---|
| Upstream echoes secret in transformed form (URL-encoded, base64, JSON-escaped) | Redact raw, URL-encoded, and base64 forms in M1; note that cryptographic/partial-byte exfiltration by a *hostile* upstream cannot be fully prevented by byte matching, so host allowlisting + handle-to-host binding is the primary control. |
| Cross-origin `3xx` redirect leaks injected header to an attacker host | Disable automatic redirect following in the proxy's `http.Client` (`CheckRedirect` returns `http.ErrUseLastResponse`); return `3xx` to child so any follow-up hits the grant check fresh. |
| DNS rebinding / SSRF to localhost or cloud metadata (`169.254.169.254`) | Resolve and validate the dialed IP in a custom `net.Dialer` `Control` hook; refuse loopback, link-local, RFC1918, and ULA addresses unless explicitly test-injected. |
| 1Password `op` CLI latency or rate limiting on bursty API calls | Per-handle short TTL in-memory cache (optional, zeroed on session end) or rate-limited fetch; decide in M2 without ever writing secrets to disk. |
| Child learns secret indirectly via timing or oracle against a permissive upstream | Scope grants tightly by host + method + path + call budget; prefer Pattern 1 (typed brokered transitions) for irreversible writes. |

## §7 Decisions (RATIFIED 2026-12-17 — Mark, attended: ALL A)

All four decisions were **RESOLVED = A** by Mark (attended 2026-12-17: *"go with the recommendations — ratify 294 all A"*). M1–M3 implementation is unblocked:

- **D-PROXY-1 — RESOLVED = A (Opaque handle `world-secret:<name>`):**
  - **A (recommended):** **Opaque handle (`world-secret:<name>`).** The child explicitly passes a placeholder (e.g. `Authorization: Bearer world-secret:github-ro` or `X-World-Secret: github-ro`) which the proxy verifies against the grant and replaces host-side. Explicit in code/traces, supports multiple credentials for the same host (e.g. read-only vs write token), and works cleanly with standard SDKs that require a non-empty API key string.
  - **B:** **Host-rule automatic injection.** The child sends no auth header; the proxy injects the credential solely based on destination host/path. Simpler for callers, but ambiguous when two accounts/scopes target the same host and breaks SDKs that validate a key is set before sending.
- **D-PROXY-2 — RESOLVED = A (Forbid TLS MITM; plain HTTP to local proxy → HTTPS upstream):**
  - **A (recommended):** **Forbid TLS MITM; plain HTTP to local proxy → HTTPS upstream.** The child talks plain HTTP to a local World proxy endpoint (loopback/Unix socket) using either a rewritten base URL (`http://127.0.0.1:<port>/proxy/<host>/...`) or plain-HTTP forward proxy, and the host proxy opens the real TLS connection upstream. No root CA installation, no MITM cert-pinning breakage, and simple Go `net/http` reverse-proxy code.
  - **B:** **HTTPS `CONNECT` with ephemeral per-session MITM CA.** Transparent to unmodified HTTPS clients, but requires injecting a trusted CA into every runtime (Go, Python/certifi, Node, curl) and breaks certificate-pinned clients.
- **D-PROXY-3 — RESOLVED = A (Dedicated blind-use effect `Net.Proxy` / `Http.Egress`, deprecating `Secret.Read`):**
  - **A (recommended):** Introduce a dedicated blind-use effect (e.g. `Net.Proxy` or `Http.Egress` with a `secret:<handle>` scope/binding) and keep `Secret.Read` (`DESIGN.md:282`) unused/deprecated, because `Secret.Read` implies returning secret bytes to the caller — the exact thing blind secret management forbids.
  - **B:** Reuse `Secret.Read` as the grant name for blind proxy injection, redefining its semantics to "authorize host-side use of secret `<name>`".
- **D-PROXY-4 — RESOLVED = A (Never auto-follow `3xx` redirects in the proxy):**
  - **A (recommended):** Never auto-follow redirects in the proxy; return `3xx` responses directly to the child so every redirected request is re-evaluated against the host/path grant.
  - **B:** Auto-follow same-origin redirects only, stripping auth and refusing cross-origin redirects.

## §8 Queue Row (added as row 294, attended 2026-12-06)

> **w-credential-egress-proxy** · clauses 3, 5 · **WORLD HAS NO GENERAL BLIND SECRET BROKER FOR APPS OR AGENTS CALLING EXTERNAL APIS.** Proven narrowly by `host/broker/credential.go` + `host/broker/registry_publish.go`; `buildExecChildEnv` and row 292 close env inheritance, but env injection is not blind. Pair typed brokered transitions with a host-side credential-injecting HTTP(S) egress proxy (M1 proxy + `0600` file provider + grant check + redaction + tests; M2 1Password `op` provider + manifest/preset bindings; M3 recorded replay + Surface audit). Design `planned/w-credential-egress-proxy.md` r0.
