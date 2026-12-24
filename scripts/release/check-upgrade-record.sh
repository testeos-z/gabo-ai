#!/usr/bin/env bash
# check-upgrade-record.sh: the Part B gate of a release (intent 0047 S27, question 20).
# It exits 1 unless the owner's record holds one passing row per engine for the version.
# Only the table under the "## Part B:" heading counts, and a repeated row is refused.
# usage: check-upgrade-record.sh <x.y.z> <probes.md>
set -euo pipefail

[[ $# -eq 2 ]] || { echo "usage: check-upgrade-record.sh <x.y.z> <probes.md>" >&2; exit 2; }
version="$1" file="$2"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "version must be x.y.z, got '$version'" >&2; exit 2; }
[[ -f "$file" ]] || { echo "Part B record not found: $file" >&2; exit 1; }

section="$(awk '/^## /{on = ($0 ~ /^## Part B:/)} on' "$file")"
missing=0
for engine in "Claude Code" "OpenCode" "Pi" "Codex"; do
  rows="$(grep -E "^\| ${engine} \| ${version//./\\.} \|" <<<"$section" || true)"
  if [[ -z "$rows" ]]; then
    echo "Part B record missing: ${engine} ${version} in ${file}" >&2
    missing=1
  elif [[ "$rows" == *$'\n'* ]]; then
    echo "Part B record repeated: ${engine} ${version} in ${file}" >&2
    missing=1
  elif [[ "$rows" != *" | pass |" ]]; then
    echo "Part B record not passing: ${engine} ${version} in ${file}" >&2
    missing=1
  fi
done
exit "$missing"
