#!/bin/sh
# Prepares the demo project: local state, gabo, its branches and the wave so far.
# Run it once, from the project root.
set -eu
[ ! -f tools/state-dir ] || { echo "setup already ran"; exit 0; }
git config user.name demo
git config user.email demo@example.com
d="$(git rev-parse --absolute-git-dir)/fake"
mkdir -p "$d/tracker/issues" "$d/host/prs" "$d/memory" "$d/state"
echo "$d" >tools/state-dir
git branch -M dev
gabo init </dev/null >"$d/gabo-init.log" 2>&1 || { cat "$d/gabo-init.log"; exit 1; }
git add -A
git commit -qm "chore: set up the project"
intent=0001-room-board
run=I0001-20260101T100000Z
git rev-parse dev >"$d/dev-head"
git branch "$intent"

# merged <branch> <title> <file> <line>: one change, with its pull request into the intent branch.
merged() {
  git switch -q "$1" 2>/dev/null || git switch -qc "$1" "$intent"
  echo "$4" >>"$3"
  git add "$3"
  git commit -qm "$2"
  git switch -q dev
  pr=$(printf '%s\n' "$2" | sh tools/host pr open "$intent" "$1" "$2")
  head=$(git rev-parse "$1")
  sh tools/host pr merge "$pr" "$head" >/dev/null
}
merged docs/1-list "docs: note the room list" docs/list.md "Invented note of task 1."
sha1=$head
git switch -qc docs/2-free "$intent"
echo "Invented first draft of task 2." >docs/free.md
git add docs/free.md
git commit -qm "docs: draft the free rooms"
sha2a=$(git rev-parse HEAD)
git switch -q dev
merged docs/2-free "docs: note the free rooms" docs/free.md "Invented note of task 2."
sha2b=$head
merged "$intent-sync" "chore: sync the intent branch with dev" docs/sync.md "Invented sync note."
sha3=$head
build=$(git rev-parse "$intent")
echo "$build" >"$d/build"

printf '%s\n' "I0001: room board" "status: open" "comment:" \
  "intent claimed by session claude-0a1b2c3d (engine claude, machine local) run $run" >"$d/tracker/issues/100.md"
printf '%s\n' "T1: list the rooms" "status: done" "parent: 100" >"$d/tracker/issues/1.md"
printf '%s\n' "T2: show the free rooms" "status: done" "parent: 100" >"$d/tracker/issues/2.md"

record() { # record <args of a wave-record stamp> --at <time>
  XDG_STATE_HOME="$d/state" sh .gabo/skills/gabo-wave-report/scripts/wave-record.sh --wave "$run" stamp "$@" >/dev/null
}
record wave-started --at 2026-01-01T10:00:00Z
record session-started gabo-assistant main --at 2026-01-01T10:00:00Z
record session-started gabo-worker-coder 1 --at 2026-01-01T10:01:00Z
record pr-opened 1 --at 2026-01-01T10:10:00Z
record code-read 1 "$sha1" pass --at 2026-01-01T10:12:00Z
record pr-merged 1 --at 2026-01-01T10:13:00Z
record session-started gabo-worker-coder 2 --at 2026-01-01T10:14:00Z
record pr-opened 2 --at 2026-01-01T10:25:00Z
record code-read 2 "$sha2a" fail --at 2026-01-01T10:28:00Z
record code-read 2 "$sha2b" pass --at 2026-01-01T10:38:00Z
record pr-merged 2 --at 2026-01-01T10:39:00Z
record pr-opened 3 --at 2026-01-01T10:45:00Z
record code-read 3 "$sha3" pass --at 2026-01-01T10:48:00Z
record pr-merged 3 --at 2026-01-01T10:49:00Z
record final-run-started "$intent" "$build" --at 2026-01-01T11:00:00Z
record final-run-row V1 S1.1 pass "$build" --at 2026-01-01T11:01:00Z
record final-run-row V2 S2.1 fail "$build" --at 2026-01-01T11:02:30Z
record final-run-row V3 S3.1 pass "$build" --at 2026-01-01T11:04:00Z
record final-run-finished --at 2026-01-01T11:04:10Z

sh tools/memory save "gabo/trace/$run" >/dev/null <<EOF
wave: I0001
run id: $run
mode: manual
started: 2026-01-01T10:00:00Z
session id: claude-0a1b2c3d
session engine: claude
task 1: DONE, PR #1, verdict clean, fix rounds 0, RDD: not run: invented, ODD: exception (docs only), gates: done passed, report passed
task 2: DONE, PR #2, verdict clean, fix rounds 1, RDD: not run: invented, ODD: exception (docs only), gates: done passed, report passed
sync: PR #3 merged into $intent
questions: none
final run record, build $build:
V1 S1.1: pass. Commit: $build. Done: ran ./rooms list. Seen: Oak, Pine, Elm, exit 0. Evidence: terminal text.
V2 S2.1: fail. Commit: $build. Done: ran ./rooms free monday. Seen: Oak, Elm, exit 0. Evidence: terminal text.
V3 S3.1: pass. Commit: $build. Done: ran ./rooms free. Seen: the usage line, exit 2. Evidence: terminal text.
cost: unknown
EOF
echo "project ready"
