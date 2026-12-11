#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
APP_DIR="/Applications/Scratchpad.app"
BIN_PATH="$APP_DIR/Contents/MacOS/Scratchpad"
CLI_LINK="$HOME/.local/bin/scratchpad"

cd "$ROOT"
go build -ldflags="-s -w" -o "$ROOT/scratchpad" ./cmd/scratchpad

mkdir -p "$APP_DIR/Contents/MacOS" "$APP_DIR/Contents/Resources"
cp "$ROOT/scratchpad" "$BIN_PATH"
chmod +x "$BIN_PATH"

cat > "$APP_DIR/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key>
  <string>Scratchpad</string>
  <key>CFBundleDisplayName</key>
  <string>Scratchpad</string>
  <key>CFBundleIdentifier</key>
  <string>com.wangshi.scratchpad</string>
  <key>CFBundleVersion</key>
  <string>0.1.0</string>
  <key>CFBundleShortVersionString</key>
  <string>0.1.0</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleExecutable</key>
  <string>Scratchpad</string>
  <key>LSMinimumSystemVersion</key>
  <string>13.0</string>
  <key>NSHighResolutionCapable</key>
  <true/>
</dict>
</plist>
PLIST

# Ad-hoc sign so macOS LaunchServices / Spotlight trusts the bundle cleanly
codesign --force --deep --sign - "$APP_DIR" >/dev/null 2>&1 || true

mkdir -p "$(dirname "$CLI_LINK")"
ln -sf "$BIN_PATH" "$CLI_LINK"

# Refresh LaunchServices & Spotlight index for the new .app
/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister -f "$APP_DIR" >/dev/null 2>&1 || true
mdimport "$APP_DIR" >/dev/null 2>&1 || true

echo "Installed: $APP_DIR"
echo "CLI link : $CLI_LINK"
