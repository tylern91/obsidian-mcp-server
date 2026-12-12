#!/usr/bin/env bash
# Asserts internal/version/version.go's Version const matches the top
# ## [X.Y.Z] heading in CHANGELOG.md and the version fields in server.json and plugin/.claude-plugin/plugin.json.
# Run from the repo root.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERSION_FILE="$REPO_ROOT/internal/version/version.go"
CHANGELOG_FILE="$REPO_ROOT/CHANGELOG.md"

code_version=$(grep -oE 'const Version = "[^"]+"' "$VERSION_FILE" | grep -oE '[0-9]+\.[0-9]+\.[0-9]+')
if [[ -z "$code_version" ]]; then
    echo "error: could not parse Version const from $VERSION_FILE" >&2
    exit 1
fi

changelog_version=$(grep -m1 -oE '^## \[[0-9]+\.[0-9]+\.[0-9]+\]' "$CHANGELOG_FILE" | grep -oE '[0-9]+\.[0-9]+\.[0-9]+')
if [[ -z "$changelog_version" ]]; then
    echo "error: could not find a top ## [X.Y.Z] heading in $CHANGELOG_FILE" >&2
    exit 1
fi

if [[ "$code_version" != "$changelog_version" ]]; then
    echo "error: version mismatch — internal/version/version.go has $code_version, CHANGELOG.md top release heading has $changelog_version" >&2
    exit 1
fi

command -v jq >/dev/null || { echo "error: jq is required to check server.json" >&2; exit 1; }
server_json="$REPO_ROOT/server.json"
want_url_tail="/download/v${code_version}/obsidian-mcp-v${code_version}.mcpb"
for field in .version .packages[0].version; do
    got=$(jq -r "$field" "$server_json")
    if [[ "$got" != "$code_version" ]]; then
        echo "error: version mismatch — internal/version/version.go has $code_version, server.json $field has $got (run scripts/set-version.sh $code_version)" >&2
        exit 1
    fi
done
plugin_version=$(jq -r '.version' "$REPO_ROOT/plugin/.claude-plugin/plugin.json")
if [[ "$plugin_version" != "$code_version" ]]; then
    echo "error: version mismatch — internal/version/version.go has $code_version, plugin/.claude-plugin/plugin.json has $plugin_version (run scripts/set-version.sh $code_version)" >&2
    exit 1
fi
plugin_json="$REPO_ROOT/plugin/.claude-plugin/plugin.json"
if ! jq -e '.mcpServers.obsidian.command == "obsidian-mcp" and ((.mcpServers.obsidian.env // {}) | keys) == ["OBSIDIAN_VAULT_PATH"]' "$plugin_json" >/dev/null; then
    echo "error: plugin.json must run obsidian-mcp with only OBSIDIAN_VAULT_PATH in env" >&2
    exit 1
fi
if ! jq -e '.plugins[] | select(.name == "obsidian-mcp" and .source == "./plugin")' "$REPO_ROOT/.claude-plugin/marketplace.json" >/dev/null; then
    echo "error: .claude-plugin/marketplace.json must list obsidian-mcp with source ./plugin" >&2
    exit 1
fi
identifier=$(jq -r '.packages[0].identifier' "$server_json")
if [[ "$identifier" != *"$want_url_tail" ]]; then
    echo "error: server.json packages[0].identifier is $identifier, want it to end with $want_url_tail (run scripts/set-version.sh $code_version)" >&2
    exit 1
fi

echo "ok: version.go, CHANGELOG.md, server.json and plugin.json agree on $code_version"
