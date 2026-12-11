#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${VERSION:-v0.2.0}"
VER_NUM="${VERSION#v}"
DIST="$ROOT/dist"
STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT

mkdir -p "$DIST"
cd "$ROOT"

echo "Building Vellum ${VERSION} (macOS Universal2: arm64 + amd64)..."
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o "$STAGE/vellum-arm64" ./cmd/scratchpad
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "$STAGE/vellum-amd64" ./cmd/scratchpad

APP_DIR="$STAGE/dmg/Vellum.app"
mkdir -p "$APP_DIR/Contents/MacOS" "$APP_DIR/Contents/Resources"
lipo -create "$STAGE/vellum-arm64" "$STAGE/vellum-amd64" -output "$APP_DIR/Contents/MacOS/Vellum"
chmod +x "$APP_DIR/Contents/MacOS/Vellum"

if [ -f "$ROOT/assets/AppIcon.icns" ]; then
  cp "$ROOT/assets/AppIcon.icns" "$APP_DIR/Contents/Resources/AppIcon.icns"
fi

cat > "$APP_DIR/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key>
  <string>Vellum</string>
  <key>CFBundleDisplayName</key>
  <string>Vellum</string>
  <key>CFBundleIdentifier</key>
  <string>com.wangshi.vellum</string>
  <key>CFBundleVersion</key>
  <string>${VER_NUM}</string>
  <key>CFBundleShortVersionString</key>
  <string>${VER_NUM}</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleExecutable</key>
  <string>Vellum</string>
  <key>CFBundleIconFile</key>
  <string>AppIcon</string>
  <key>LSMinimumSystemVersion</key>
  <string>13.0</string>
  <key>NSHighResolutionCapable</key>
  <true/>
</dict>
</plist>
PLIST

codesign --force --deep --sign - "$APP_DIR" >/dev/null 2>&1 || true

ln -s /Applications "$STAGE/dmg/Applications"

DMG_OUT="$DIST/Vellum-${VERSION}-macos-universal.dmg"
rm -f "$DMG_OUT"
hdiutil create \
  -volname "Vellum" \
  -srcfolder "$STAGE/dmg" \
  -ov \
  -format UDZO \
  "$DMG_OUT"

ls -lh "$DMG_OUT"
