#!/usr/bin/env bash
# Checks that release 0.32.2 is carried by the CLI build, the Claude Code and
# Codex plugin manifests and the Pi package (I0037 T13, S16, S17).
# The Pi package may keep 0.10.0 only when packages/pi did not change since the
# apps/cli/v0.10.0 tag, and docs/releases/v0.32.2.md records that reason.
# REPO_ROOT overrides the repository root; the test uses a fixture with it.
set -uo pipefail

EXPECTED=0.32.2
PI_PREVIOUS=0.10.0
PI_TAG=apps/cli/v0.10.0
root="${REPO_ROOT:-$(cd "$(dirname "$0")/../.." && pwd)}"
status=0

version_of() {
  sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$1" | head -n 1
}

check_manifest() { # label file
  local got
  got="$(version_of "$2")"
  if [ "$got" = "$EXPECTED" ]; then
    echo "ok: $1 $got"
  else
    echo "FAIL: $1 is '$got', expected $EXPECTED ($2)" >&2
    status=1
  fi
}

check_manifest "claude-code plugin" "$root/plugins/claude-code/.claude-plugin/plugin.json"
check_manifest "codex plugin" "$root/plugins/codex/.codex-plugin/plugin.json"

check_cli() {
  local tmp got
  tmp="$(mktemp -d)"
  if ! go -C "$root/apps/cli" build -ldflags "-X main.buildVersion=$EXPECTED" -o "$tmp/gabo" ./cmd/gabo; then
    echo "FAIL: CLI build with buildVersion $EXPECTED" >&2
    status=1
  else
    got="$("$tmp/gabo" version 2>&1)"
    if printf '%s\n' "$got" | grep -qxF "gabo $EXPECTED"; then
      echo "ok: CLI build reports $EXPECTED"
    else
      echo "FAIL: CLI build reports '$got', expected gabo $EXPECTED" >&2
      status=1
    fi
  fi
  rm -rf "$tmp"
}
check_cli

check_manifest "opencode package" "$root/packages/opencode/package.json"

pi_version="$(version_of "$root/packages/pi/package.json")"
pi_notes="$root/docs/releases/v0.32.2.md"
if [ "$pi_version" = "$EXPECTED" ]; then
  echo "ok: pi package $EXPECTED"
elif [ "$pi_version" = "$PI_PREVIOUS" ] && git -C "$root" diff --quiet "$PI_TAG" HEAD -- packages/pi; then
  if [ -f "$pi_notes" ] && grep -q 'packages/pi' "$pi_notes" && grep -q "$PI_PREVIOUS" "$pi_notes"; then
    echo "ok: pi package stays $PI_PREVIOUS, unchanged since $PI_TAG, reason in v0.32.2.md"
  else
    echo "FAIL: pi package stays $PI_PREVIOUS but docs/releases/v0.32.2.md does not record why" >&2
    status=1
  fi
else
  echo "FAIL: pi package is '$pi_version': expected $EXPECTED, or $PI_PREVIOUS unchanged since $PI_TAG" >&2
  status=1
fi

exit "$status"
