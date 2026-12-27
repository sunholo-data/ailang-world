#!/usr/bin/env bash
# build_release.sh — build the prebuilt AILANG World release assets. It uploads and publishes
# nothing; scripts/release/README.md has the steps that follow.
#
#   scripts/release/build_release.sh --version vX.Y.Z [--out DIR] [--app] [--allow-dirty]
#
#   --version      the release tag; the archives and the formula are named after it
#   --out          an empty or absent directory outside the checkout (default: a new temporary
#                  directory). Inside the checkout it would make the tree dirty, and Go would
#                  stamp the later binaries as modified
#   --app          also build World.app.zip (macOS with cargo; see desktop/make-app.sh)
#   --allow-dirty  build from a dirty tree or an untagged commit, for a trial run
#
# Writes one archive per platform, SHA256SUMS over every asset, and the Homebrew formula
# rendered from ailang-world.rb.tmpl. Each archive holds bin/ailang-worldd, bin/world-publish,
# packages/se-tools (the tools manifest names its sources relative to the archive's root) and
# LICENSE. The programs are built, never run.
set -euo pipefail
unset AILANG_REGISTRY_API_KEY # no build step may inherit publish authority

die() { echo "build_release.sh: $*" >&2; exit 1; }
usage() { echo "usage: scripts/release/build_release.sh --version vX.Y.Z [--out DIR] [--app] [--allow-dirty]" >&2; exit 2; }

here="$(cd "$(dirname "$0")" && pwd -P)"
root="$(cd "$here/../.." && pwd -P)"
version="" out="" app=0 dirty=0
while [ $# -gt 0 ]; do
  case "$1" in
    --version) [ $# -ge 2 ] || usage; version="$2"; shift 2 ;;
    --out) [ $# -ge 2 ] || usage; out="$2"; shift 2 ;;
    --app) app=1; shift ;;
    --allow-dirty) dirty=1; shift ;;
    *) usage ;;
  esac
done
[[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$ ]] || usage
bare="${version#v}"

for tool in go git tar sed; do command -v "$tool" >/dev/null || die "$tool is not on PATH"; done
if command -v sha256sum >/dev/null; then sum=(sha256sum); else sum=(shasum -a 256); fi
if [ "$app" = 1 ] && [ "$(uname -s)" != Darwin ]; then die "--app needs macOS"; fi
if [ "$dirty" = 0 ]; then
  [ -z "$(git -C "$root" status --porcelain)" ] || die "the tree is dirty; commit first, or pass --allow-dirty for a trial run"
  git -C "$root" tag --points-at HEAD | grep -Fxq -- "$version" || die "HEAD is not tagged $version; tag it, or pass --allow-dirty for a trial run"
fi

if [ -n "$out" ]; then
  mkdir -p "$out"
  [ -z "$(ls -A "$out")" ] || die "$out is not empty"
else
  out="$(mktemp -d "${TMPDIR:-/tmp}/ailang-world-release.XXXXXX")"
fi
out="$(cd "$out" && pwd -P)"
case "$out/" in "$root"/*) die "--out must be outside the checkout ($root)" ;; esac
# A bare mktemp -d ignores TMPDIR on macOS.
stage="$(mktemp -d "${TMPDIR:-/tmp}/ailang-world-stage.XXXXXX")"
trap 'rm -rf "$stage"' EXIT

assets=()
for platform in darwin/arm64 linux/amd64; do
  os="${platform%/*}" arch="${platform#*/}"
  name="ailang-world-$bare-$os-$arch"
  mkdir -p "$stage/$name/bin"
  for program in ailang-worldd world-publish; do
    echo "building $program $platform"
    ( cd "$root" && CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -buildvcs=true \
      -o "$stage/$name/bin/$program" "./cmd/$program" )
  done
  # Committed bytes only, whatever the working tree holds.
  git -C "$root" archive HEAD LICENSE packages/se-tools apps/docparse/docparse.connector.json | tar -xf - -C "$stage/$name"
  COPYFILE_DISABLE=1 tar -czf "$out/$name.tar.gz" -C "$stage" "$name"
  assets+=("$name.tar.gz")
done

if [ "$app" = 1 ]; then
  "$root/desktop/make-app.sh"
  ditto -c -k --keepParent "$root/desktop/build/World.app" "$out/World.app.zip"
  assets+=("World.app.zip")
fi

( cd "$out" && "${sum[@]}" "${assets[@]}" > SHA256SUMS )

digest() { awk -v f="$1" '$2 == f || $2 == "*" f { print $1 }' "$out/SHA256SUMS"; }
sed -e "s/__VERSION__/$bare/g" \
  -e "s/@SHA256_DARWIN_ARM64@/$(digest "ailang-world-$bare-darwin-arm64.tar.gz")/g" \
  -e "s/@SHA256_LINUX_AMD64@/$(digest "ailang-world-$bare-linux-amd64.tar.gz")/g" \
  "$here/ailang-world.rb.tmpl" > "$out/ailang-world.rb"
if grep -q '@[A-Z0-9_]*@' "$out/ailang-world.rb"; then die "the formula has an unfilled placeholder"; fi

echo "wrote $out:"
cat "$out/SHA256SUMS"
