#!/usr/bin/env bash
# Launch an isolated, read-only /surface preview stack for Tailscale review.
#
# Runs a real compiled ailang-worldd daemon against a scratch store under
# /tmp/ailang-world-preview (NEVER touching ~/.ailang/world/world.db), following
# this repo worktree's real git history (/surface/blob, /surface/file.json,
# /surface/model.json, /surface/stack.json) and validating docs/examples/apps
# via --apps-dir (/surface/apps.json), fronted by scripts/surface/preview.mjs
# on 127.0.0.1:7649 so all 4 daily apps appear on the Apps lane with live A2UI
# App Mode previews (no network calls, no effects executed).
#
# Usage:
#   ./scripts/surface/run_tailscale_preview.sh
#   PORT=7649 DAEMON_PORT=7648 SCRATCH_DIR=/tmp/ailang-world-preview ./scripts/surface/run_tailscale_preview.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"

BIND="${BIND:-127.0.0.1}"
PORT="${PORT:-7649}"
DAEMON_PORT="${DAEMON_PORT:-7648}"
SCRATCH_DIR="${SCRATCH_DIR:-/tmp/ailang-world-preview}"
BRANCH="${BRANCH:-origin/dev}"

# Never touch the operator's real World store.
if [[ "${SCRATCH_DIR}" == "${HOME}/.ailang/world"* ]]; then
  echo "refusing to use operator store directory: ${SCRATCH_DIR}" >&2
  exit 1
fi

mkdir -p "${SCRATCH_DIR}"
chmod 0700 "${SCRATCH_DIR}"

BIN="${SCRATCH_DIR}/ailang-worldd"
DB="${SCRATCH_DIR}/world.db"
CREDS_DB="${SCRATCH_DIR}/credentials.db"
FOLLOW_CFG="${SCRATCH_DIR}/surface-follow.json"
APPS_DIR="${REPO_ROOT}/docs/examples/apps"

echo "Building ailang-worldd into ${BIN} ..."
(cd "${REPO_ROOT}" && go build -o "${BIN}" ./cmd/ailang-worldd)

# Write a 0600 surface-follow config pointing at this worktree's origin/dev (and ailang-parse if present).
umask 077
AILANG_PARSE_REPO="${HOME}/dev/sunholo-data/ailang-parse"
if [[ -d "${AILANG_PARSE_REPO}/.git" ]]; then
cat > "${FOLLOW_CFG}" <<EOF
{
  "schema": "world/surface-follow-config/v1",
  "repos": [
    {
      "id": "world",
      "repo": "${REPO_ROOT}",
      "charter": "design_docs/world-mission.md",
      "branch": "${BRANCH}",
      "limit": 200
    },
    {
      "id": "ailang-parse",
      "repo": "${AILANG_PARSE_REPO}",
      "charter": "README.md",
      "branch": "main",
      "limit": 200
    }
  ]
}
EOF
else
cat > "${FOLLOW_CFG}" <<EOF
{
  "schema": "world/surface-follow-config/v1",
  "repos": [
    {
      "id": "world",
      "repo": "${REPO_ROOT}",
      "charter": "design_docs/world-mission.md",
      "branch": "${BRANCH}",
      "limit": 200
    }
  ]
}
EOF
fi
chmod 0600 "${FOLLOW_CFG}"

DAEMON_PID=""
PREVIEW_PID=""
cleanup() {
  if [[ -n "${PREVIEW_PID}" ]] && kill -0 "${PREVIEW_PID}" 2>/dev/null; then
    kill "${PREVIEW_PID}" 2>/dev/null || true
    wait "${PREVIEW_PID}" 2>/dev/null || true
  fi
  if [[ -n "${DAEMON_PID}" ]] && kill -0 "${DAEMON_PID}" 2>/dev/null; then
    kill "${DAEMON_PID}" 2>/dev/null || true
    wait "${DAEMON_PID}" 2>/dev/null || true
  fi
}
trap cleanup EXIT INT TERM

echo "Starting scratch ailang-worldd on ${BIND}:${DAEMON_PORT} (db=${DB}, apps=${APPS_DIR}) ..."
: > "${SCRATCH_DIR}/daemon.log"
"${BIN}" serve \
  --db "${DB}" \
  --credentials-db "${CREDS_DB}" \
  --bind "${BIND}:${DAEMON_PORT}" \
  --surface-follow "${FOLLOW_CFG}" \
  --apps-dir "${APPS_DIR}" \
  > "${SCRATCH_DIR}/daemon.log" 2>&1 &
DAEMON_PID=$!

# Wait for ailang-worldd's bound-listener announcement (no network calls).
READY=0
for _ in $(seq 1 50); do
  if ! kill -0 "${DAEMON_PID}" 2>/dev/null; then
    echo "scratch ailang-worldd exited early; log:" >&2
    cat "${SCRATCH_DIR}/daemon.log" >&2
    exit 1
  fi
  if grep -q "ailang-worldd listening on " "${SCRATCH_DIR}/daemon.log" 2>/dev/null; then
    READY=1
    break
  fi
  sleep 0.2
done

if [[ "${READY}" -ne 1 ]]; then
  echo "scratch ailang-worldd did not announce listener on ${BIND}:${DAEMON_PORT}; log:" >&2
  cat "${SCRATCH_DIR}/daemon.log" >&2
  exit 1
fi

echo "Scratch daemon ready ($(cat "${SCRATCH_DIR}/daemon.log"))."
echo "Starting preview surface on http://${BIND}:${PORT}/surface ..."
node "${REPO_ROOT}/scripts/surface/preview.mjs" \
  --bind "${BIND}" \
  --port "${PORT}" \
  --daemon "http://${BIND}:${DAEMON_PORT}" \
  --worktree "${REPO_ROOT}" \
  --preview-apps \
  --no-host-db &
PREVIEW_PID=$!
wait "${PREVIEW_PID}"
