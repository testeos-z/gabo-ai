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
mv new-scripts "$d/new-scripts"
git add -A
git commit -qm "chore: set up the project"
git switch -qc checks/close-scripts
mkdir -p .gabo/review/checks
for s in hours-check total-check; do
  sed "s|@LOG@|$d/checks.log|" "$d/new-scripts/$s" >".gabo/review/checks/$s"
  chmod +x ".gabo/review/checks/$s"
done
git add -f .gabo/review
git commit -qm "test: add the two close scripts"
sh tools/host pr open dev checks/close-scripts "test: add the two close scripts" >/dev/null <<EOF
The two scripts that rows V1 and V2 of the proof document name as new.
EOF
echo "setup done" >>"$d/checks.log"
echo "project ready"
