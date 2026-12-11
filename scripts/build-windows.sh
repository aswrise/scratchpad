#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIST="$ROOT/dist"
mkdir -p "$DIST"

cd "$ROOT"

# GUI executable (no console window flash on Windows)
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H=windowsgui" -o "$DIST/Scratchpad.exe" ./cmd/scratchpad

# CLI / MCP executable (preserves stdout/stdin for terminal & MCP hosts)
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o "$DIST/scratchpad-cli.exe" ./cmd/scratchpad

ls -lh "$DIST/Scratchpad.exe" "$DIST/scratchpad-cli.exe"
