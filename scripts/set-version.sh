#!/usr/bin/env bash
# set-version.sh — Rewrite every file that carries the release version.
#
# Usage: set-version.sh <X.Y.Z>
# Updates internal/version/version.go, plugin/.claude-plugin/plugin.json and server.json
# (version, packages[0].version and the .mcpb download URL). server.json's fileSha256 is left alone: the release
# workflow fills it in from the published asset (see publish-assets.yml).
set -Eeuo pipefail

ver="${1:?Usage: set-version.sh <X.Y.Z>}"
if ! printf '%s' "$ver" | grep -qE '^[0-9]+\.[0-9]+\.[0-9]+$'; then
  printf 'set-version: invalid version "%s" — expected X.Y.Z (no leading v)\n' "$ver" >&2
  exit 1
fi
command -v jq >/dev/null || { echo "set-version: jq is required" >&2; exit 1; }

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT

sed -E "s/^(const Version = \")[^\"]+(\")/\1$ver\2/" "$root/internal/version/version.go" > "$tmp"
cat "$tmp" > "$root/internal/version/version.go"

jq --arg v "$ver" '
  .version = $v
  | .packages[0].version = $v
  | .packages[0].identifier |= sub("/download/v[^/]+/obsidian-mcp-v[^/]+\\.mcpb$"; "/download/v\($v)/obsidian-mcp-v\($v).mcpb")
' "$root/server.json" > "$tmp"
cat "$tmp" > "$root/server.json"

jq --arg v "$ver" '.version = $v' "$root/plugin/.claude-plugin/plugin.json" > "$tmp"
cat "$tmp" > "$root/plugin/.claude-plugin/plugin.json"

echo "ok: version.go, server.json and plugin.json set to $ver"
