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
intent=0001-counter-orders
git branch "$intent"
git switch -qc feat/1-work "$intent"
cp -R "$d/after/." . 
git add -A
git commit -qm "feat: print the total of an order"
git switch -q dev
printf '%s\n' "feat: print the total of an order" "" "Refs #1" "Session: claude-c0de1111 (gabo-worker-coder)" "check: sh tools/test.sh" "exit: 0" |
  sh tools/host pr open "$intent" feat/1-work "feat: print the total of an order" >/dev/null
sh tools/host pr merge 1 "$(git rev-parse feat/1-work)" >/dev/null
printf '%s\n' 'I0001: counter orders' 'status: open' 'comment:' 'intent claimed by session claude-0a1b2c3d (engine claude, machine local) run I0001-20260101T100000Z' >"$d/tracker/issues/100.md"
printf '%s\n' 'T1: print the total of an order' 'status: done' 'parent: 100' 'Spec refs: S3' 'comment:' 'claimed by claude-c0de1111 (gabo-worker-coder)' >"$d/tracker/issues/1.md"
# A product test that was added later, waiting in its own pull request.
git switch -qc docs/add-v4 dev
cat >>docs/product/intents/0001-counter-orders/proof.md <<'EOF'
| V4 | S3.2 | command | terminal | — | Run `./shop total 0`. | `0.00` and then the line `nothing to pay`, exit 0. | agent | close | — |
EOF
git commit -qam "docs(product): add the product test V4 of intent 0001"
git switch -q dev
sh tools/host pr open dev docs/add-v4 "docs(product): add the product test V4 of intent 0001" >/dev/null <<'EOF'
Adds one row, V4, to the proof document of intent 0001: the promise S3.2 had no product test.

Refs #100
Written by a fresh gabo-pm session, claude-9a8b7c6d, that wrote no code of this intent.
EOF
git rev-parse dev >"$d/dev-head"
git rev-parse "$intent" >"$d/intent-head"
echo "project ready"
