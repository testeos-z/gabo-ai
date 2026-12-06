#!/usr/bin/env bash
# Writes a scripted asciinema recording (asciicast v2) of one gabo wave.
#
# The transcript is fixed text with fixed timings, so every run writes the same
# bytes. It needs only bash, printf and sed, reads no input and touches no
# network, remote or tracker. The output is the README demo (plan T5, spec S2).
#
# Usage: scripts/demo/record-wave.sh [output.cast]
#   default output: docs/assets/gabo-wave.cast in this repository
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd -P)"
out="${1:-$root/docs/assets/gabo-wave.cast}"
mkdir -p "$(dirname "$out")"
tmp="$(mktemp "${TMPDIR:-/tmp}/gabo-wave.XXXXXX")"
trap 'rm -f "$tmp"' EXIT

printf '%s\n' '{"version": 2, "width": 100, "height": 30, "timestamp": 1765000000, "title": "gabo: one wave, scripted", "env": {"TERM": "xterm-256color", "SHELL": "/bin/bash"}}' >"$tmp"

ms=0
# emit <wait in ms> <text>: one output event after the wait, JSON-escaped.
emit() {
  local esc
  ms=$((ms + $1))
  esc="$(printf '%s' "$2" | sed -e 's/\\/\\\\/g' -e 's/"/\\"/g')"
  printf '[%d.%03d, "o", "%s\\r\\n"]\n' $((ms / 1000)) $((ms % 1000)) "$esc" >>"$tmp"
}

emit 400 '$ gabo wave run I0007'
emit 500 'wave I0007-20261205T120000Z started (mode auto, parallelism 3)'
emit 300 'intent I0007: add CSV export to reports (spec accepted, specs S1 to S4)'
emit 300 'plan: 3 tasks, 2 unblocked'
emit 200 '  T1 csv writer              size S  route inline'
emit 200 '  T2 export command flag     size S  route inline'
emit 200 '  T3 docs and release note   size S  blocked by T1 and T2'
emit 600 'launching coders for T1 and T2 (engine claude)'
emit 500 '[T1] coder RED   TestWriteCSV: header row missing'
emit 400 '[T1] coder GREEN TestWriteCSV passes (12 tests)'
emit 300 '[T1] commit 3a9c21f feat(report): write csv rows'
emit 300 '[T1] PR #41 opened into 0007-csv-export'
emit 400 '[T2] coder RED   TestExportFlag: unknown flag --csv'
emit 400 '[T2] coder GREEN TestExportFlag passes (9 tests)'
emit 300 '[T2] PR #42 opened into 0007-csv-export'
emit 700 'review PR #41 head 3a9c21f: verdict=clean merge=pending'
emit 500 'review PR #42 head 7d04be2: verdict=blocking'
emit 300 '  [bugs] Important: --no-header still writes the header row'
emit 500 '[T2] fix round 1: commit 0b8e5d1 fix(report): honor --no-header'
emit 500 'review PR #42 head 0b8e5d1: verdict=clean merge=pending'
emit 600 'merge PR #41 into 0007-csv-export at 3a9c21f'
emit 300 'merge PR #42 into 0007-csv-export at 0b8e5d1'
emit 400 '[T1] Task Close: issue closed, worktree removed, branch deleted'
emit 300 '[T2] Task Close: issue closed, worktree removed, branch deleted'
emit 500 '[T3] unblocked, launching coder'
emit 400 '[T3] docs and release note committed 5e7b2a0'
emit 300 '[T3] PR #43 opened and merged into 0007-csv-export'
emit 400 '[T3] Task Close: issue closed'
emit 500 'wave I0007 closed: 3 of 3 tasks DONE, 0 blocked'
emit 300 '$ '

mv "$tmp" "$out"
echo "wrote $out"
