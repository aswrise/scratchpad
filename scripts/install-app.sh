#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
APP_DIR="/Applications/Vellum.app"
BIN_PATH="$APP_DIR/Contents/MacOS/Vellum"
CLI_LINK="$HOME/.local/bin/vellum"
LEGACY_LINK="$HOME/.local/bin/scratchpad"

cd "$ROOT"
go build -ldflags="-s -w" -o "$ROOT/vellum" ./cmd/scratchpad

mkdir -p "$APP_DIR/Contents/MacOS" "$APP_DIR/Contents/Resources"
cp "$ROOT/vellum" "$BIN_PATH"
chmod +x "$BIN_PATH"

if [ -f "$ROOT/assets/AppIcon.icns" ]; then
  cp "$ROOT/assets/AppIcon.icns" "$APP_DIR/Contents/Resources/AppIcon.icns"
fi

cat > "$APP_DIR/Contents/Info.plist" <<'PLIST'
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
  <string>0.2.0</string>
  <key>CFBundleShortVersionString</key>
  <string>0.2.0</string>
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

# Touch bundle root so macOS Finder/Spotlight/Dock refreshes the icon cache
touch "$APP_DIR"

# Ad-hoc sign so macOS LaunchServices / Spotlight trusts the bundle cleanly
codesign --force --deep --sign - "$APP_DIR" >/dev/null 2>&1 || true

mkdir -p "$(dirname "$CLI_LINK")"
ln -sf "$BIN_PATH" "$CLI_LINK"
ln -sf "$BIN_PATH" "$LEGACY_LINK"

# Refresh LaunchServices & Spotlight index for the new .app
/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister -f "$APP_DIR" >/dev/null 2>&1 || true
mdimport "$APP_DIR" >/dev/null 2>&1 || true

echo "Installed: $APP_DIR"
echo "CLI link : $CLI_LINK (and $LEGACY_LINK)"
