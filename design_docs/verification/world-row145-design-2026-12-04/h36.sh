#!/bin/bash
# H36 (iteration 482): does a command run under the long lane's srt fence, inside an APFS clone of a
# LINKED git worktree, read or write the live worktree's gitdir? Mirrors renderExecSettings
# (host/broker/exec_settings.go:93-125) as called from exec_long.go:480-490:
#   allowWrite=[snapshot, cache]  denyRead=[operatorHome, stateDir, workspaceRoot]  allowRead=[snapshot, cache]
set -u
SRT=/tmp/iter482-srt/node_modules/@anthropic-ai/sandbox-runtime/dist/cli.js
P=/private/tmp/iter482-probe
rm -rf "$P"; mkdir -p "$P/home" "$P/ws" "$P/state" "$P/cache"
REPO="$P/home/repo"; WT="$P/ws/ep1"; SNAP="$P/cache/runs/r1/snap"
git init -q "$REPO" && git -C "$REPO" -c user.email=p@x -c user.name=p commit -q --allow-empty -m base
echo a > "$REPO/a.txt"; git -C "$REPO" add a.txt; git -C "$REPO" -c user.email=p@x -c user.name=p commit -q -m a
git -C "$REPO" worktree add -q "$WT" -b ep1
echo "live .git file: $(cat "$WT/.git")"
mkdir -p "$(dirname "$SNAP")"; cp -c -R "$WT" "$SNAP"; echo "snapshot .git file: $(cat "$SNAP/.git")"
GD="$REPO/.git/worktrees/ep1"
fp() { shasum -a 256 "$GD/index" "$GD/HEAD" 2>/dev/null | awk '{print $1}' | tr '\n' ' '; }
before=$(fp); echo "live gitdir fp before: $before"
cat > "$P/settings.json" <<EOF
{"filesystem":{"denyRead":["$P/home","$P/state","$P/ws"],"allowRead":["$SNAP","$P/cache"],"allowWrite":["$SNAP","$P/cache"],"denyWrite":[]},"network":{"allowedDomains":[],"deniedDomains":[]}}
EOF
cat > "$P/settings_ctl.json" <<EOF
{"filesystem":{"denyRead":[],"allowRead":[],"allowWrite":["$SNAP","$P/cache"],"denyWrite":[]},"network":{"allowedDomains":[],"deniedDomains":[]}}
EOF
run() { # $1 settings, rest = shell command, cwd = snapshot
  local s=$1; shift
  (cd "$SNAP" && node "$SRT" --settings "$s" -- /bin/sh -c "$*" 2>&1; echo "  [rc=$?]")
}
echo "== ARM 1 (fence as rendered): git rev-parse / status / add / commit inside the snapshot"
run "$P/settings.json" 'git rev-parse --git-dir; git status --short; echo b > b.txt; git add b.txt && echo ADDED; git -c user.email=p@x -c user.name=p commit -q -m b && echo COMMITTED'
echo "live gitdir fp after arm1:  $(fp)"; [ "$(fp)" = "$before" ] && echo "ARM1 VERDICT: live gitdir UNCHANGED" || echo "ARM1 VERDICT: live gitdir CHANGED"
echo "== ARM 2 (positive control: reads allowed, writes still fenced to snapshot+cache)"
run "$P/settings_ctl.json" 'git rev-parse --git-dir; git status --short; echo c > c.txt; git add c.txt && echo ADDED'
echo "live gitdir fp after arm2:  $(fp)"; [ "$(fp)" = "$before" ] && echo "ARM2 VERDICT: live gitdir UNCHANGED" || echo "ARM2 VERDICT: live gitdir CHANGED"
echo "== ARM 3 (negative control: no sandbox at all) git add inside the snapshot"
(cd "$SNAP" && echo d > d.txt && git add d.txt && echo ADDED)
echo "live gitdir fp after arm3:  $(fp)"; [ "$(fp)" = "$before" ] && echo "ARM3 VERDICT: live gitdir UNCHANGED" || echo "ARM3 VERDICT: live gitdir CHANGED"
echo "live worktree status (should show nothing from the snapshot's files):"; git -C "$WT" status --short
