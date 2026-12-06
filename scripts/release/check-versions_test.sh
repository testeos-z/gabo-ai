#!/usr/bin/env bash
# Tests check-versions.sh (I0037 T13, S16, S17): the release tree carries 0.10.0
# where it ships, and a stale Codex manifest in a fixture is refused.
set -uo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
script="$here/check-versions.sh"
status=0
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

if out="$(bash "$script" 2>&1)"; then
  echo "ok: release tree carries 0.10.0"
else
  echo "FAIL: release tree: $out" >&2
  status=1
fi

fx="$tmp/fixture"
mkdir -p "$fx/plugins/claude-code/.claude-plugin" "$fx/plugins/codex/.codex-plugin" "$fx/packages/pi" "$fx/docs/releases"
printf '{\n  "name": "gabo",\n  "version": "0.10.0"\n}\n' > "$fx/plugins/claude-code/.claude-plugin/plugin.json"
printf '{\n  "name": "gabo",\n  "version": "0.6.0"\n}\n' > "$fx/plugins/codex/.codex-plugin/plugin.json"
printf '{\n  "name": "@gabo-ai/pi",\n  "version": "0.10.0"\n}\n' > "$fx/packages/pi/package.json"
if out="$(REPO_ROOT="$fx" bash "$script" 2>&1)"; then
  echo "FAIL: fixture with a stale Codex manifest passed" >&2
  status=1
elif printf '%s' "$out" | grep -q 'codex'; then
  echo "ok: stale Codex manifest refused and named"
else
  echo "FAIL: stale Codex manifest refused without naming codex: $out" >&2
  status=1
fi

exit "$status"
