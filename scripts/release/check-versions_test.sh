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

# A stale @gabo-ai/opencode manifest is refused and named (I0038 T15, S12).
fx2="$tmp/fixture2"
mkdir -p "$fx2/plugins/claude-code/.claude-plugin" "$fx2/plugins/codex/.codex-plugin" "$fx2/packages/pi" "$fx2/packages/opencode" "$fx2/docs/releases"
printf '{\n  "name": "gabo",\n  "version": "0.10.0"\n}\n' > "$fx2/plugins/claude-code/.claude-plugin/plugin.json"
printf '{\n  "name": "gabo",\n  "version": "0.10.0"\n}\n' > "$fx2/plugins/codex/.codex-plugin/plugin.json"
printf '{\n  "name": "@gabo-ai/pi",\n  "version": "0.10.0"\n}\n' > "$fx2/packages/pi/package.json"
printf '{\n  "name": "@gabo-ai/opencode",\n  "version": "0.6.0"\n}\n' > "$fx2/packages/opencode/package.json"
if out="$(REPO_ROOT="$fx2" bash "$script" 2>&1)"; then
  echo "FAIL: fixture with a stale opencode package passed" >&2
  status=1
elif printf '%s' "$out" | grep -q 'opencode package'; then
  echo "ok: stale opencode package refused and named"
else
  echo "FAIL: stale opencode package refused without naming it: $out" >&2
  status=1
fi

exit "$status"
