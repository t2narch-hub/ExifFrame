#!/usr/bin/env bash
# Build ExifFrame for Windows (x64) and macOS (universal: Apple Silicon + Intel).
# Requirements: Go 1.24+, python3, zip. Optional: rcodesign (ad-hoc signs the .app).
# usage: scripts/build.sh [version]     e.g. scripts/build.sh 1.01  (version comes from the git tag v1.01 in CI)
set -euo pipefail
cd "$(dirname "$0")/.."
VER="${1:-dev}"
DIST=dist; rm -rf "$DIST"; mkdir -p "$DIST"
XV=""; [ "$VER" != "dev" ] && XV="-X main.version=v${VER}"   # version shown in the app / used by the updater

# ---------- Windows ----------
W="$DIST/ExifFrame_v${VER}_Windows"
mkdir -p "$W/logo"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui $XV" -o "$W/ExifFrame.exe" .
cp packaging/HuongDan.txt "$W/"
cp assets/logo.svg assets/logo512.png assets/ExifFrame.ico "$W/logo/"
(cd "$DIST" && zip -rq "ExifFrame_v${VER}_Windows.zip" "$(basename "$W")")

# ---------- macOS ----------
M="$DIST/ExifFrame_v${VER}_macOS"; APP="$M/ExifFrame.app"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources" "$M/logo"
for a in amd64 arm64; do
  GOOS=darwin GOARCH=$a CGO_ENABLED=0 go build -trimpath -ldflags "-s -w $XV" -o "$DIST/mac_$a" .
done
python3 scripts/fat_macho.py "$APP/Contents/MacOS/ExifFrame" "$DIST/mac_amd64" "$DIST/mac_arm64"
rm "$DIST"/mac_amd64 "$DIST"/mac_arm64
chmod +x "$APP/Contents/MacOS/ExifFrame"
cp assets/ExifFrame.icns "$APP/Contents/Resources/"
sed "s/<string>1\.01<\/string>/<string>${VER}<\/string>/g" packaging/macos/Info.plist > "$APP/Contents/Info.plist"
cp packaging/macos/HuongDan_macOS.txt "$M/"
cp assets/logo.svg assets/logo1024.png "$M/logo/"
if command -v rcodesign >/dev/null; then rcodesign sign "$APP" >/dev/null; else echo "rcodesign not found: .app left unsigned"; fi
(cd "$DIST" && zip -ryq "ExifFrame_v${VER}_macOS.zip" "$(basename "$M")")

ls -la "$DIST"/*.zip
