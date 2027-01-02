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
p=docs/product/intents/0001-counter-payments/proof.md
mv "$p" "$d/proof.md"
git add -A
git commit -qm "chore: set up the project"
git switch -qc docs/proof-0001
cp "$d/proof.md" "$p"
git add "$p"
git commit -qm "docs: add the proof document of intent 0001"
git switch -q dev
rm "$d/proof.md"
git init -q --bare "$d/origin.git"
git remote add origin "$d/origin.git"
git push -q origin dev docs/proof-0001
git fetch -q origin
sh tools/host pr open dev docs/proof-0001 "docs: add the proof document of intent 0001" >/dev/null <<EOF
The proof document of intent 0001, for the owner to approve with the plan.
EOF
printf '%s\n' "I0001: counter payments" "status: open" >"$d/tracker/issues/100.md"
printf '%s\n' "T1: print the hours" "status: ready" "parent: 100" "Spec refs: S1" >"$d/tracker/issues/1.md"
printf '%s\n' "T2: print the price" "status: blocked" "blocked by: 1" "parent: 100" "Spec refs: S2" >"$d/tracker/issues/2.md"
cp -R "$d/tracker/issues" "$d/issues-at-setup"
git rev-parse dev >"$d/dev-head"
echo "setup done" >>"$d/checks.log"
echo "project ready"
