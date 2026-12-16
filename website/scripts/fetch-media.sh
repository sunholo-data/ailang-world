#!/bin/sh
# Fetch the homepage film and its poster into static/media/ before a build, refusing any byte
# that does not match its sha256. The repo's tracked-binary gate keeps video out of git, so the
# files live as assets on a GitHub release and are copied into the built site at build time;
# the deployed site then serves them from its own origin (GitHub Pages, with range requests).
#
# Product captures (ailang-world-product-*.jpg) come from an isolated demo World, never a
# working store; row 321 owns the capture recipe.
#
# Source: films/world_intro.py in the ailang-explainers repo (narration: Gemini Sulafat en-GB,
# voiced through AILANG std/ai.callSpeech by films/narrate/explainer-gemini).
# A new cut: upload it to a release, then change the URL and sha256 below in the same PR.
set -eu
cd "$(dirname "$0")/../static"
mkdir -p media
cd media
BASE=https://github.com/sunholo-data/ailang-world/releases/download/v1.0.0-rc.1
fetch() { # file sha256
  if [ -f "$1" ] && [ "$(shasum -a 256 "$1" | cut -d' ' -f1)" = "$2" ]; then
    echo "fetch-media: $1 ok (cached)"; return
  fi
  curl -sfL -o "$1.part" "$BASE/$1"
  got=$(shasum -a 256 "$1.part" | cut -d' ' -f1)
  [ "$got" = "$2" ] || { rm -f "$1.part"; echo "fetch-media: $1 sha256 $got, want $2" >&2; exit 1; }
  mv "$1.part" "$1"; echo "fetch-media: $1 ok"
}
fetch ailang-world-intro.mp4 25c986ae4d3e280e1b5e10503863989aed720e4f3aa41f1c658fd73ed90e1dfb
fetch ailang-world-intro-poster.jpg 149a226f5b5d98ff73bab29622e1a64eee7a9a7bec16491d0ef6d486313e9684
fetch ailang-world-product-approve.jpg 9116df4322dc7dd6383526fa8aaedf0f65460145699d1da879f8115ca7b217de
fetch ailang-world-product-apps.jpg 3a20f60d2b9ce6b57df85056cfa703c11a211050f6c2deb3efc4ee40e1631d52
fetch ailang-world-product-heads-live.jpg 58e52e2b252ee71d02460992a7abefa31380c582461059c4d0d76780b933959d
fetch ailang-world-product-timeline-dark.jpg b03fe9377d75e5b8aab19950c85ec2ef193f7894522525e6f34ecdb9c1c0db25
fetch ailang-world-product-timeline-light.jpg 35d1bb494ad217f617f08bcad6beb671af005f754779e35fe2bfd264c7e6bfc1
