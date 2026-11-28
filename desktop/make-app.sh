#!/bin/bash
# make-app.sh — build World.app (row 188 N3) with plain cargo, no Tauri CLI.
#
#   desktop/make-app.sh              # builds desktop/build/World.app
#   desktop/make-app.sh --install    # also copies it to ~/Applications/World.app
#
# The bundle is assembled by hand (Contents/MacOS/World, Info.plist, an .icns made with
# macOS's own sips and iconutil), so the only toolchain is the cargo/rustc on PATH. The app
# holds no data: its one window loads the daemon's /surface (src/main.rs). Build artefacts
# stay out of git: desktop/target/ and desktop/build/ are ignored, and verify_go.sh rejects
# tracked binaries.
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
install=0
for a in "$@"; do
  case "$a" in
    --install) install=1 ;;
    *) echo "make-app.sh: unknown argument $a (use --install)" >&2; exit 2 ;;
  esac
done
[ "$(uname -s)" = Darwin ] || { echo "make-app.sh: World.app is a macOS bundle; build on macOS" >&2; exit 1; }
command -v cargo >/dev/null || { echo "make-app.sh: cargo is not on PATH (brew install rust)" >&2; exit 1; }

export CARGO_TARGET_DIR="${CARGO_TARGET_DIR:-$here/target}"
( cd "$here" && cargo build --release )
bin="$CARGO_TARGET_DIR/release/World"
[ -x "$bin" ] || { echo "make-app.sh: cargo produced no $bin" >&2; exit 1; }

version="$(sed -n 's/^version = "\(.*\)"/\1/p' "$here/Cargo.toml" | head -1)"
rev="$(git -C "$here" rev-parse --short HEAD 2>/dev/null || echo unknown)"
app="$here/build/World.app"
rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp "$bin" "$app/Contents/MacOS/World"

iconset="$(mktemp -d)/World.iconset"
mkdir -p "$iconset"
for s in 16 32 128 256 512; do
  sips -z "$s" "$s" "$here/icons/icon.png" --out "$iconset/icon_${s}x${s}.png" >/dev/null
  d=$((s * 2)); [ "$d" -le 512 ] && sips -z "$d" "$d" "$here/icons/icon.png" --out "$iconset/icon_${s}x${s}@2x.png" >/dev/null
done
iconutil -c icns "$iconset" -o "$app/Contents/Resources/World.icns"

cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleName</key><string>World</string>
  <key>CFBundleDisplayName</key><string>World</string>
  <key>CFBundleIdentifier</key><string>com.sunholo.ailang-world.app</string>
  <key>CFBundleExecutable</key><string>World</string>
  <key>CFBundleIconFile</key><string>World</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>${version}</string>
  <key>CFBundleVersion</key><string>${version}+${rev}</string>
  <key>LSMinimumSystemVersion</key><string>12.0</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSAppTransportSecurity</key><dict><key>NSAllowsLocalNetworking</key><true/></dict>
</dict></plist>
PLIST
plutil -lint "$app/Contents/Info.plist" >/dev/null

echo "built $app (version $version+$rev)"
if [ "$install" = 1 ]; then
  mkdir -p "$HOME/Applications"
  rm -rf "$HOME/Applications/World.app"
  cp -R "$app" "$HOME/Applications/World.app"
  echo "installed $HOME/Applications/World.app"
fi
echo "open it:  open \"$app\"        (tailnet: open \"$app\" --args --url https://<host>.ts.net:<port>/surface)"
