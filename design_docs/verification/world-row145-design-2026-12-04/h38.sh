#!/bin/bash
# H38 (iteration 482): can a stdin "launch gate" hold a command under srt until the daemon releases it,
# and does the gated child exit WITHOUT running the command when the holder of the pipe dies (kill -9)?
# Gate = the trampoline shape of handlers_exec.go:108, prefixed by a read of one line from stdin.
set -u
SRT=/tmp/iter482-srt/node_modules/@anthropic-ai/sandbox-runtime/dist/cli.js
P=/private/tmp/iter482-probe38; rm -rf "$P"; mkdir -p "$P/w"
cat > "$P/s.json" <<EOF
{"filesystem":{"denyRead":[],"allowRead":[],"allowWrite":["$P/w"],"denyWrite":[]},"network":{"allowedDomains":[],"deniedDomains":[]}}
EOF
GATE='IFS= read -r g || exit 125; [ "$g" = go ] || exit 125; /usr/bin/env -i "$@"; exit $?'
cd "$P/w"
echo "== ARM A (release): 'go' on stdin -> command runs"
printf 'go\n' | node "$SRT" --settings "$P/s.json" -- /bin/sh -c "$GATE" world-exec /usr/bin/touch "$P/w/ranA"; echo "  rc=$?"; [ -f "$P/w/ranA" ] && echo "  VERDICT A: command RAN" || echo "  VERDICT A: command did NOT run"
echo "== ARM B (EOF): stdin closed before release -> command must not run"
node "$SRT" --settings "$P/s.json" -- /bin/sh -c "$GATE" world-exec /usr/bin/touch "$P/w/ranB" < /dev/null; echo "  rc=$?"; [ -f "$P/w/ranB" ] && echo "  VERDICT B: command RAN" || echo "  VERDICT B: command did NOT run"
echo "== ARM C (holder killed -9 while child waits at the gate)"
mkfifo "$P/fifo"
# holder: opens the fifo for writing and sleeps (stands in for the daemon holding the pipe's write end)
bash -c 'exec 3>'"$P"'/fifo; exec sleep 60' & holder=$!
node "$SRT" --settings "$P/s.json" -- /bin/sh -c "$GATE" world-exec /usr/bin/touch "$P/w/ranC" < "$P/fifo" > "$P/c.out" 2>&1 &
child=$!
sleep 3
kill -0 $child 2>/dev/null && echo "  child waiting at gate (alive) before kill: yes" || echo "  INSTRUMENT: child already gone before kill"
kill -9 $holder;
for i in $(seq 1 20); do kill -0 $child 2>/dev/null || break; sleep 0.5; done
if kill -0 $child 2>/dev/null; then echo "  VERDICT C: child STILL ALIVE 10 s after holder kill -9"; kill $child; else wait $child; echo "  child exited rc=$?"; fi
[ -f "$P/w/ranC" ] && echo "  VERDICT C: command RAN" || echo "  VERDICT C: command did NOT run"
