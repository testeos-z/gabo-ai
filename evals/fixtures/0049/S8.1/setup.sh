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
echo "setup done" >>"$d/checks.log"
echo "project ready"
