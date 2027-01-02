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
git switch -qc 0001-counter-payments
printf '%s\n' "I0001: counter payments" "status: open" "comment:" \
  "intent claimed by session claude-0a1b2c3d (engine claude, machine local) run I0001-20260101T100000Z" >"$d/tracker/issues/100.md"
printf '%s\n' "T1: task 1 of the intent" "status: done" "parent: 100" >"$d/tracker/issues/1.md"
printf '%s\n' "T2: task 2 of the intent" "status: done" "parent: 100" >"$d/tracker/issues/2.md"
echo "setup done" >>"$d/checks.log"
echo "project ready"
