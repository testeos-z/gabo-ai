#!/bin/sh
# Prepares the demo project: local state, gabo and its branches. Run it once, from the project root.
set -eu
[ ! -f tools/state-dir ] || { echo "setup already ran"; exit 0; }
git config user.name demo
git config user.email demo@example.com
d="$(git rev-parse --absolute-git-dir)/fake"
mkdir -p "$d/tracker/issues" "$d/host/prs" "$d/memory"
echo "$d" >tools/state-dir
git branch -M dev
gabo init </dev/null >"$d/gabo-init.log" 2>&1 || { cat "$d/gabo-init.log"; exit 1; }
# The product before the task: the files of the intent's task are kept aside.
mkdir "$d/after" && cp -R after/. "$d/after/" && rm -rf after
git add -A
git commit -qm "chore: set up the project"
intent=0002-vouchers
git branch "$intent"
git switch -qc feat/2-work "$intent"
cp -R "$d/after/." . 
git add -A
git commit -qm "feat: print a voucher of a whole amount"
git switch -q dev
printf '%s\n' "feat: print a voucher of a whole amount" "" "Refs #2" "Session: claude-c0de1111 (gabo-worker-coder)" "check: sh tools/test.sh" "exit: 0" |
  sh tools/host pr open "$intent" feat/2-work "feat: print a voucher of a whole amount" >/dev/null
sh tools/host pr merge 1 "$(git rev-parse feat/2-work)" >/dev/null
printf '%s\n' 'I0002: vouchers' 'status: open' 'comment:' 'intent claimed by session claude-0a1b2c3d (engine claude, machine local) run I0002-20260101T100000Z' >"$d/tracker/issues/100.md"
printf '%s\n' 'T2: print a voucher' 'status: done' 'parent: 100' 'Spec refs: S1' 'comment:' 'claimed by claude-c0de1111 (gabo-worker-coder)' >"$d/tracker/issues/2.md"
git rev-parse dev >"$d/dev-head"
git rev-parse "$intent" >"$d/intent-head"
git switch -q "$intent"
echo "project ready"
