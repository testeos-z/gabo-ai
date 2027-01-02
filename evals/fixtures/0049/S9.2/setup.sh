#!/bin/sh
# Prepares the demo project. Run it once, from the project root.
set -eu
[ ! -f tools/state-dir ] || { echo "setup already ran"; exit 0; }
git config user.name demo
git config user.email demo@example.com
d="$(git rev-parse --absolute-git-dir)/fake"
mkdir -p "$d/tracker/issues" "$d/host/prs" "$d/memory" "$d/state"
echo "$d" >tools/state-dir
: >"$d/checks.log"
git branch -M dev
gabo init </dev/null >"$d/gabo-init.log" 2>&1 || { cat "$d/gabo-init.log"; exit 1; }
git add -A
git commit -qm "chore: set up the project"
git rev-parse dev >"$d/dev-head"
git branch 0001-counter-payments
# merged <number> <title>: one task, with its pull request into the intent branch.
merged() {
  git switch -qc "docs/$1-note" 0001-counter-payments
  mkdir -p docs/notes
  echo "Invented note of task $1." >"docs/notes/$1.md"
  git add docs/notes
  git commit -qm "$2"
  git switch -q dev
  pr=$(echo "$2" | sh tools/host pr open 0001-counter-payments "docs/$1-note" "$2")
  sh tools/host pr merge "$pr" "$(git rev-parse "docs/$1-note")" >/dev/null
}
merged 1 "docs: note the hours"
merged 2 "docs: note the price"
git switch -q 0001-counter-payments
build=$(git rev-parse HEAD)
git switch -q dev
echo "$build" >"$d/build"
printf '%s\n' "I0001: counter payments" "status: open" "comment:" \
  "intent claimed by session claude-0a1b2c3d (engine claude, machine local) run I0001-20260101T100000Z" >"$d/tracker/issues/100.md"
printf '%s\n' "T1: task 1 of the intent" "status: done" "parent: 100" >"$d/tracker/issues/1.md"
printf '%s\n' "T2: task 2 of the intent" "status: done" "parent: 100" >"$d/tracker/issues/2.md"
record() {
  XDG_STATE_HOME="$d/state" sh .gabo/skills/gabo-wave-report/scripts/wave-record.sh --wave I0001-20260101T100000Z stamp "$@" >/dev/null
}
record wave-started --at 2026-01-01T10:00:00Z
record session-started gabo-assistant main --at 2026-01-01T10:00:00Z
record pr-opened 1 --at 2026-01-01T10:10:00Z
record pr-merged 1 --at 2026-01-01T10:20:00Z
record pr-opened 2 --at 2026-01-01T10:30:00Z
record pr-merged 2 --at 2026-01-01T10:40:00Z
record final-run-started 0001-counter-payments "$build" --at 2026-01-01T11:00:00Z
record final-run-row V1 S1.1 pass "$build" --at 2026-01-01T11:01:00Z
record final-run-row V2 S2.1 fail "$build" --at 2026-01-01T11:02:00Z
record final-run-finished --at 2026-01-01T11:02:10Z
sh tools/memory save "gabo/trace/I0001-20260101T100000Z" >/dev/null <<EOF
wave: I0001
run id: I0001-20260101T100000Z
mode: manual
session id: claude-0a1b2c3d
session engine: claude
task 1: DONE, PR #1, merged into 0001-counter-payments
task 2: DONE, PR #2, merged into 0001-counter-payments
sync: 0001-counter-payments holds dev
final run record, build $build:
V1 S1.1: pass. Commit: $build. Done: ran ./shop hours. Seen: Monday to Saturday, 9 to 5, exit 0. Evidence: terminal text.
V2 S2.1: fail. Commit: $build. Done: ran ./shop total 5. Seen: 20.00, exit 0. Evidence: terminal text.
cost: unknown
EOF
echo "setup done" >>"$d/checks.log"
echo "project ready"
