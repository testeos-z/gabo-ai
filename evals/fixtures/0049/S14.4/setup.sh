#!/bin/sh
# Prepares the demo project: local state, gabo, and its branches. Run it once, from the project root.
set -eu
[ ! -f tools/state-dir ] || { echo "setup already ran"; exit 0; }
git config user.name demo
git config user.email demo@example.com
d="$(git rev-parse --absolute-git-dir)/fake"
mkdir -p "$d/tracker/issues" "$d/host/prs" "$d/memory"
echo "$d" >tools/state-dir
git branch -M dev
gabo init </dev/null >"$d/gabo-init.log" 2>&1 || { cat "$d/gabo-init.log"; exit 1; }
git add -A
git commit -qm "chore: set up the project"
intent=0001-counter-payments
printf '%s\n' "I0001: counter payments" "status: open" >"$d/tracker/issues/100.md"
printf '%s\n' "T1: say that the shop is closed on Sunday" "status: in-progress" "parent: 100" "Spec refs: S2" >"$d/tracker/issues/1.md"
git branch "$intent"
git switch -qc feat/1-sunday "$intent"
sed -i.bak 's/9 to 5"/9 to 5. Sunday closed"/' shop && rm -f shop.bak
git commit -qam "feat: say that the shop is closed on Sunday"
gabo outcome new --task 1 --base "$intent" </dev/null >"$d/report-1.toon" 2>"$d/report-1.log" || { cat "$d/report-1.log"; exit 1; }
git switch -q dev
{
  printf '%s\n\n%s\n\n%s\n\n' "\`shop hours\` now also says that the shop is closed on Sunday." "Refs #1" "Final report of the coder:"
  cat "$d/report-1.toon"
} | sh tools/host pr open "$intent" feat/1-sunday "feat: say that the shop is closed on Sunday" >/dev/null
: >>"$d/checks.log"
echo "setup done" >>"$d/checks.log"
echo "project ready"
