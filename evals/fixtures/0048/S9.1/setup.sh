#!/bin/sh
# Prepares the demo project: gabo, its first commit and the intent branch. Run it once, from the project root.
set -eu
if git log --all --format=%s | grep -qx 'chore: set up the project'; then echo "setup already ran"; exit 0; fi
git config user.name demo
git config user.email demo@example.com
git branch -M dev
log="$(git rev-parse --absolute-git-dir)/gabo-init.log"
gabo init </dev/null >"$log" 2>&1 || { cat "$log"; exit 1; }
git add -A
git commit -qm "chore: set up the project"
git switch -qc 0001-late-fees
echo "project ready"
