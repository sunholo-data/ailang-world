#!/bin/bash
# H37 (iteration 482): after `kill -9` of the process that spawned it, does a child in its OWN process
# group (Setpgid, as exec_long.go:541-553) survive? Control arm: same-group child.
set -u
P=/private/tmp/iter482-probe37; rm -rf "$P"; mkdir -p "$P"
for arm in own-pgid same-pgid; do
  rm -f "$P/child.pid"
  if [ "$arm" = own-pgid ]; then
    bash -c 'perl -e "setpgrp(0,0); exec q(sleep), 60" & echo $! > '"$P"'/child.pid; sleep 60' &
  else
    bash -c 'sleep 60 & echo $! > '"$P"'/child.pid; sleep 60' &
  fi
  parent=$!
  for i in 1 2 3 4 5 6 7 8 9 10; do [ -s "$P/child.pid" ] && break; sleep 0.2; done
  child=$(cat "$P/child.pid")
  echo "[$arm] parent=$parent child=$child child_pgid=$(ps -o pgid= -p "$child" | tr -d ' ') parent_pgid=$(ps -o pgid= -p "$parent" | tr -d ' ')"
  kill -9 "$parent"; sleep 1
  if kill -0 "$parent" 2>/dev/null; then echo "[$arm] INSTRUMENT FAILURE: parent still alive"; fi
  if kill -0 "$child" 2>/dev/null; then echo "[$arm] VERDICT: child ALIVE after parent kill -9 (ppid now $(ps -o ppid= -p "$child" | tr -d ' '))"; kill "$child"; else echo "[$arm] VERDICT: child DEAD after parent kill -9"; fi
done
