#!/usr/bin/env bash
set -euo pipefail

tmp=$(mktemp -d "${TMPDIR:-/tmp}/race-leg.XXXXXX")
cleanup_probe() {
  local pid
  if [ -s "$tmp/detached" ]; then kill -KILL "$(cat "$tmp/detached")" 2>/dev/null || :; fi
  if [ -s "$tmp/group.pid" ]; then
    pid=$(cat "$tmp/group.pid")
    kill -KILL -- "-$pid" 2>/dev/null || true
  fi
  rm -f "$tmp/group.pid" "$tmp/gc.pid" "$tmp/ready" "$tmp/detached"
}
cleanup() {
  cleanup_probe
  rm -rf "$tmp"
}
trap cleanup EXIT

gate=(bash scripts/verify_go.sh)
expected='race bounds: per-package 1500s, start allowance 1900s, leg 3500s, scope 90s'
printf '%s\n' "$expected" >"$tmp/expected"
order='must be at least per-package 1500s + 60s backup kill + start allowance 1900s (3460s)'
fail() { echo "FAIL $arm: $* (rc=$rc, elapsed=${SECONDS}s)" >&2; cat "$tmp/out" "$tmp/err" >&2; exit 1; }
run() {
  rc=0
  SECONDS=0
  "$@" >"$tmp/out" 2>"$tmp/err" || rc=$?
}
ok() { echo "ok $arm"; }

arm='R1 default'
run env -u VERIFY_GO_RACE_TIMEOUT_S "${gate[@]}" --race-bounds-check
[ "$rc" -eq 0 ] && cmp -s "$tmp/out" "$tmp/expected" || fail "$expected"
ok
arm='R2 boundary accept'
run env VERIFY_GO_RACE_TIMEOUT_S=3460 "${gate[@]}" --race-bounds-check
[ "$rc" -eq 0 ] || fail 'expected rc 0 at 3460s'
ok
arm='R3 boundary refuse'
run env VERIFY_GO_RACE_TIMEOUT_S=3459 "${gate[@]}" --race-bounds-check
[ "$rc" -eq 2 ] && grep -qF "$order" "$tmp/err" || fail 'expected rc 2 and the bound calculation'
ok
arm='R4 malformed'
run env VERIFY_GO_RACE_TIMEOUT_S=15m "${gate[@]}" --race-bounds-check
[ "$rc" -eq 2 ] && grep -qF 'must be a positive integer' "$tmp/err" || fail 'expected rc 2 and the integer diagnostic'
ok
arm='R5 passthrough'
run "${gate[@]}" --race-leg-wrapper-check 30 sh -c 'exit 3'
[ "$rc" -eq 3 ] && ! grep -qF FATAL "$tmp/err" || fail 'expected child rc 3 without FATAL'
ok

export RACE_PROBE_DIR="$tmp"
# Keep the command on one line so ps lists it with the shell's $0 marker.
printf -v hang_probe '%s ' \
  "trap '' TERM;" \
  'echo "$$" > "$RACE_PROBE_DIR/group.pid";' \
  'sleep 300 &' \
  'echo "$!" > "$RACE_PROBE_DIR/gc.pid";' \
  ': > "$RACE_PROBE_DIR/ready";' \
  'wait'
watchdog() {
  python3 - "$@" <<'PYTHON'
import os, signal, subprocess, sys
bound = int(sys.argv[1])
p = subprocess.Popen(sys.argv[2:], start_new_session=True)
try:
    sys.exit(p.wait(timeout=bound))
except subprocess.TimeoutExpired:
    os.killpg(p.pid, signal.SIGKILL)
    p.wait()
    sys.exit(f"watchdog fired after {bound}s")
PYTHON
}
check_reaped() {
  [ -s "$tmp/gc.pid" ] || fail 'grandchild PID control missing'
  local pid i
  pid=$(cat "$tmp/gc.pid")
  for ((i=0; i<50; i++)); do
    if ! kill -0 "$pid" 2>/dev/null; then
      rm -f "$tmp/group.pid" "$tmp/gc.pid" "$tmp/ready"
      return
    fi
    sleep 0.1
  done
  fail "grandchild $pid still alive after reap poll"
}
check_timeout() {
  [ "$rc" -eq 124 ] && grep -qF "FATAL: -race leg timed out after ${hang_bound}s" "$tmp/err" || fail 'expected rc 124 and timeout diagnostic'
  [ "$elapsed" -ge "$hang_bound" ] && [ "$elapsed" -lt "$wall_upper_bound" ] ||
    fail "wrapper elapsed ${elapsed}s, expected ${hang_bound}s to under ${wall_upper_bound}s"
}

# The probe writes ready after recording its child PID. The TERM trap makes
# child survival detectable if the wrapper sends SIGTERM.
hang_bound=10
# The exclusive upper wall bound adds 2s of ps grace and 8s of scheduling time.
readonly wall_upper_bound=$((hang_bound + 2 + 8))
watchdog_bound=$((hang_bound + 40))

# The wrapper starts its clock at launch, so retry only when ready is absent,
# up to three attempts. Every product assertion runs on a ready attempt, and
# any assertion failure exits immediately. A mutant that prevents readiness
# still fails after three attempts.
run_hang() {
  local attempt
  for attempt in 1 2 3; do
    run watchdog "$watchdog_bound" "$@" "${gate[@]}" --race-leg-wrapper-check "$hang_bound" \
      /bin/sh -c "$hang_probe" hang_probe.test
    elapsed=$SECONDS
    [ -f "$tmp/ready" ] && return 0
    echo "retry $arm: probe not ready before the ${hang_bound}s bound (attempt $attempt/3, rc=$rc, elapsed=${elapsed}s)" >&2
    cat "$tmp/err" >&2
    cleanup_probe
  done
  fail 'probe never signaled readiness'
}

arm='R6 hang'
run_hang
check_timeout
check_reaped
grep -F 'still running at the leg bound' "$tmp/err" | grep -qF 'hang_probe.test' || fail 'expected a process listing naming the probe'
if grep -qF -- '--race-leg-wrapper-check' "$tmp/err"; then
  fail 'listing included the wrapper outside the probe group'
fi
echo "ok $arm (wrapper ${elapsed}s, arm ${SECONDS}s)"

arm='R7 stalled ps'
printf '#!/bin/sh\nexec sleep 300\n' > "$tmp/ps"
chmod +x "$tmp/ps"
run_hang env PATH="$tmp:$PATH"
check_timeout
grep -qF 'could not list' "$tmp/err" || fail 'expected a failed listing diagnostic'
check_reaped
echo "ok $arm (wrapper ${elapsed}s, arm ${SECONDS}s)"
arm='R1 upper boundary'
run env VERIFY_GO_RACE_TIMEOUT_S=3501 "${gate[@]}" --race-bounds-check
[ "$rc" = 2 ] && grep -Fq 'leg + scope + 600s + 10s exceeds 4200s' "$tmp/err" || fail 'upper order'
ok
mkdir "$tmp/scripts" "$tmp/bin"
sed 's/^VERIFY_GO_RACE_SCOPE_TIMEOUT_S=90$/VERIFY_GO_RACE_SCOPE_TIMEOUT_S=3/' scripts/verify_go.sh >"$tmp/scripts/verify_go.sh"
cat >"$tmp/bin/go" <<'STUB'
#!/bin/bash
set -eu
name=list
if [ "$1" = test ]; then
  case "${!#}" in
    '^TestWorldRaceControlLocal$') name=Local ;;
    '^TestWorldRaceControlBlob$') name=Blob ;;
    *) exit 2 ;;
  esac
fi
echo "$name" >>"$RACE_PROBE_DIR/calls"
if [ "$name" = "$HANG" ]; then
  echo "partial-$name" >&2
  echo "$PPID" >"$RACE_PROBE_DIR/group.pid"
  sleep 300 &
  echo "$!" >"$RACE_PROBE_DIR/gc.pid"
  : >"$RACE_PROBE_DIR/ready"
  wait
  exit 2
fi
if [ "$name" = list ]; then
  printf '%s\n' modernc.org/sqlite/lib modernc.org/libc
  if [ "$HANG" = listrc ]; then exit 1; fi
  exit 0
fi
if [ "$name" = Local ]; then
  case "$HANG" in
    timeout) exit 124 ;;
    compile) echo "FAIL pkg [build failed]"; exit 1 ;;
    empty) echo "ok pkg 0.001s [no tests to run]"; exit 0 ;;
    double) echo 'WARNING: DATA RACE' ;;
    wrong) name=Elsewhere ;;
  esac
fi
if [ "$name" = Blob ] && [ "$HANG" = driver ]; then
  echo 'WARNING: DATA RACE'
  echo '  github.com/sunholo-data/ailang-world/host/store.TestWorldRaceControlBlob()'
  exit 1
fi
echo 'WARNING: DATA RACE'
echo "  github.com/sunholo-data/ailang-world/host/store.TestWorldRaceControl$name.func1()"
echo '  modernc.org/sqlite.(*conn).bindBlob()'
if [ "$HANG" = fail ]; then echo '--- FAIL: control'; fi
if [ "$HANG" = green ]; then exit 0; fi
exit 1
STUB
chmod +x "$tmp/bin/go"
for mode in good timeout compile empty double wrong driver fail green listrc; do
  arm="R12 $mode"
  want=1
  case "$mode" in good) want=0 ;; timeout) want=124 ;; esac
  run watchdog 12 env PATH="$tmp/bin:$PATH" HANG="$mode" bash "$tmp/scripts/verify_go.sh" --race-scope-check
  [ "$rc" = "$want" ] || fail "expected $want"
  if [ "$want" = 124 ]; then grep -Fq 'FATAL: race scope timed out' "$tmp/err" || fail '124'; fi
  ok
done
calls=
pids=()
for name in list Local Blob; do
  arm="R12 $name"
  if [ "$name" = list ]; then arm='R11 list'; fi
  calls="$calls$name "
  (
  base=$tmp
  tmp="$base/$name"
  mkdir "$tmp"
  trap cleanup_probe EXIT
  export RACE_PROBE_DIR="$tmp" TMPDIR="$tmp"
  run watchdog 12 env PATH="$base/bin:$PATH" HANG="$name" bash "$base/scripts/verify_go.sh" --race-scope-check
  if [ ! -f "$tmp/ready" ] && [ "$rc" = 124 ] && grep -Fq "FATAL: race scope timed out" "$tmp/err"; then
    cleanup_probe; rm -f "$tmp/calls"
    run watchdog 12 env PATH="$base/bin:$PATH" HANG="$name" bash "$base/scripts/verify_go.sh" --race-scope-check
  fi
  [ "$rc" = 124 ] && [ "$SECONDS" -le 8 ] && [ -f "$tmp/ready" ] &&
    grep -Fxq "partial-$name" "$tmp/out" && grep -Fq 'FATAL: race scope timed out' "$tmp/err" &&
    [ "$(tr '\n' ' ' <"$tmp/calls")" = "$calls" ] || fail 'scope timeout'
  check_reaped
  ok
  ) &
  pids+=("$!")
done
bad=0
for pid in "${pids[@]}"; do wait "$pid" || bad=1; done
[ "$bad" = 0 ] || exit 1
python3 scripts/test_race_cost.py
cost=(bash scripts/verify_go.sh --race-cost-wrapper-check)
pids=()
(
tmp="$tmp/stream"; mkdir -p "$tmp/scripts"
trap cleanup EXIT
export TMPDIR="$tmp"
cp scripts/verify_go.sh "$tmp/scripts/verify_go.sh"
arm='R8 stream'
line=$'ok  \tgithub.com/sunholo-data/ailang-world/host/daemon\t1.000s'
watchdog 18 "${cost[@]}" 12 python3 -c '
import os, sys, time
print(sys.argv[1], flush=True)
print("stderr-line", file=sys.stderr, flush=True)
sys.stdout.buffer.write(b"\xe2")
sys.stdout.buffer.flush()
while not os.path.exists(sys.argv[2]):
    time.sleep(.02)
sys.stdout.buffer.write(b"\x82\xac\n"+b"x"*262144+b"\nLAST\n")
sys.exit(3)' "$line" "$tmp/release" >"$tmp/out" 2>"$tmp/err" &
reader=$!
rc=0
for ((i=0; i<250; i++)); do
  if grep -Fxq "$line" "$tmp/out"; then touch "$tmp/release"; break; fi
  sleep .02
done
wait "$reader" || rc=$?
[ "$rc" = 3 ] && [ -f "$tmp/release" ] && grep -Fxq '€' "$tmp/out" && grep -Fxq stderr-line "$tmp/out" &&
  grep -Eq '^race-cost nproc ([1-9][0-9]*|unavailable)$' "$tmp/out" &&
  awk '/^LAST$/{n++} /^race-cost host\/daemon ok 1.000s 0.1% of 1500s$/{if(n==1) good++} END{exit !(good==1 && n==1)}' "$tmp/out" || fail 'stream, tail or rc'
ok
echo 'raise SystemExit(7)' >"$tmp/scripts/race_cost.py"
for code in 0 3; do
  arm="R8 parser $code"
  run watchdog 10 bash "$tmp/scripts/verify_go.sh" --race-cost-wrapper-check 5 sh -c "exit $code"
  [ "$rc" = "$code" ] && grep -Fq '::warning::race-cost parser failed' "$tmp/out" || fail 'parser changed rc'
  ok
done
) &
pids+=("$!")
(
tmp="$tmp/fallback"; mkdir -p "$tmp/bin"
trap cleanup EXIT
arm='R13 no capture'
printf '#!/bin/sh\nexit 1\n' >"$tmp/bin/mktemp"
chmod +x "$tmp/bin/mktemp"
run watchdog 10 env PATH="$tmp/bin:$PATH" "${cost[@]}" 5 sh -c 'echo "WARNING: DATA RACE"; exit 3'
[ "$rc" = 3 ] && grep -Fxq 'WARNING: DATA RACE' "$tmp/out" &&
  grep -Fxq '::warning::race-cost capture unavailable' "$tmp/out" &&
  [ "$(grep -c ' missing unavailable$' "$tmp/out")" = 4 ] || fail 'lost fallback'
ok
) &
pids+=("$!")
(
tmp="$tmp/broken"; mkdir "$tmp"
trap cleanup EXIT
export TMPDIR="$tmp"
arm='R14 stdout closed'
SECONDS=0
rc=0
watchdog 12 "${cost[@]}" 9 python3 -c '
import os, sys, time
with open(sys.argv[1], "w") as f:
    print(os.getpid(), file=f)
while True:
    print("line", flush=True)
    time.sleep(.05)' "$tmp/group.pid" 2>"$tmp/err" | head -2 >"$tmp/out" || rc=$?
[ "$rc" != 0 ] && [ "$SECONDS" -le 7 ] && [ -s "$tmp/group.pid" ] || fail 'closed stdout'
for ((i=0; i<100; i++)); do kill -0 "$(cat "$tmp/group.pid")" 2>/dev/null || break; sleep .02; done
if kill -0 "$(cat "$tmp/group.pid")" 2>/dev/null; then fail 'child outlived the closed stdout'; fi
ok
) &
pids+=("$!")
for arm in R10 R9; do
  (
  tmp="$tmp/$arm"; mkdir "$tmp"
  trap cleanup EXIT
  export RACE_PROBE_DIR="$tmp" TMPDIR="$tmp"
  cat >"$tmp/ps" <<'STUB'
#!/bin/bash
for log in "$RACE_PROBE_DIR"/race-cost.*; do
  [ -f "$log" ] && echo KILLTAIL >>"$log"
done
STUB
chmod +x "$tmp/ps"
  for attempt in 1 2; do
  run watchdog 13 env TMPDIR="$tmp" PATH="$tmp:$PATH" "${cost[@]}" 2 python3 -c '
import os, subprocess, sys, time
if sys.argv[1]=="R10":
    p=subprocess.Popen(["sleep","600"], start_new_session=True)
    with open(os.environ["RACE_PROBE_DIR"]+"/detached", "w") as f:
        print(p.pid, file=f)
print("ready", flush=True)
time.sleep(300)' "$arm"
  grep -Fxq ready "$tmp/out" && break
  [ "$rc" = 124 ] && grep -Fq 'FATAL: -race leg timed out after 2s' "$tmp/err" || fail 'retry status or diagnostic'
  cleanup_probe
  done
  [ "$rc" = 124 ] && [ "$SECONDS" -le 9 ] && grep -Fxq ready "$tmp/out" && grep -Fq 'FATAL: -race leg timed out after 2s' "$tmp/err" &&
    [ "$(grep -c ' missing unavailable$' "$tmp/out")" = 4 ] || fail 'timeout, missing or wall'
  if [ "$arm" = R10 ]; then
    kill -0 "$(cat "$tmp/detached")" || fail 'no detached writer'
  else
    grep -Fxq KILLTAIL "$tmp/out" || fail 'lost timeout tail'
  fi
  ok
  ) &
  pids+=("$!")
done
bad=0
for pid in "${pids[@]}"; do wait "$pid" || bad=1; done
[ "$bad" = 0 ] || exit 1
echo 'PASS R1–R14'
