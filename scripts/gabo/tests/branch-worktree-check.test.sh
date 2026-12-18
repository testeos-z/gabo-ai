#!/usr/bin/env bash
# Tests for branch-worktree-check.sh (intent 0040 S24 (c), T34): a disposable
# repository with a bare remote; the check reports merged branches, prunable
# worktrees and worktrees outside <repo>-worktrees, exits non-zero only with
# --strict, and deletes nothing.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
check="$here/../branch-worktree-check.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.com GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.com
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1

fail=0
pass() { echo "ok - $1"; }
bad() { echo "not ok - $1"; fail=1; }
has() { if grep -qxF -- "$2" <<<"$out"; then pass "$1"; else bad "$1: missing line [$2] in:"; echo "$out"; fi; }
hasnt() { if grep -qF -- "$2" <<<"$out"; then bad "$1: unexpected [$2] in:"; echo "$out"; else pass "$1"; fi; }

# snapshot prints every ref and worktree, to prove the check deletes nothing.
snapshot() { git -C "$1" for-each-ref --format='%(refname) %(objectname)'; git -C "$1" worktree list --porcelain; }

repo() { # repo <dir>: a project on dev pushed to a bare remote
  git init -q --bare "$1.git"
  git init -q -b dev "$1"
  git -C "$1" commit -q --allow-empty -m init
  git -C "$1" remote add origin "$1.git"
  git -C "$1" push -q -u origin dev
}

# Clean project: nothing to report, --strict exits 0.
repo "$tmp/clean"
set +e
out=$(cd "$tmp/clean" && bash "$check" --base dev --strict 2>&1); code=$?
set -e
[ "$code" -eq 0 ] && pass "clean repo: --strict exits 0" || bad "clean repo: --strict exited $code: $out"
has "clean repo: clean line" "clean: no merged branches, prunable worktrees or worktrees outside $(cd -P "$tmp" && pwd)/clean-worktrees"

# Dirty project.
p="$tmp/proj"
repo "$p"
git -C "$p" switch -q -c feat/merged
git -C "$p" commit -q --allow-empty -m merged
git -C "$p" push -q origin feat/merged
git -C "$p" switch -q dev
git -C "$p" merge -q --no-ff -m "merge feat/merged" feat/merged
git -C "$p" push -q origin dev
git -C "$p" switch -q -c feat/open
git -C "$p" commit -q --allow-empty -m open
git -C "$p" push -q origin feat/open
git -C "$p" switch -q dev
mkdir -p "$tmp/proj-worktrees" "$tmp/elsewhere"
git -C "$p" worktree add -q --detach "$tmp/proj-worktrees/inside"
git -C "$p" worktree add -q --detach "$tmp/elsewhere/outside"
git -C "$p" worktree add -q --detach "$tmp/proj-worktrees/gone"
rm -rf "$tmp/proj-worktrees/gone"
real=$(cd -P "$tmp" && pwd)

before=$(snapshot "$p")
set +e
out=$(cd "$p" && bash "$check" --base dev 2>&1); code=$?
set -e
[ "$code" -eq 0 ] && pass "findings without --strict exit 0" || bad "findings without --strict exited $code"
has "merged local branch" "merged branch (local): feat/merged"
has "merged remote branch" "merged branch (remote): origin/feat/merged"
hasnt "unmerged branch not reported" "feat/open"
hasnt "base not reported" "): dev"
has "prunable worktree" "prunable worktree: $real/proj-worktrees/gone (gitdir file points to non-existent location)"
has "outside worktree" "worktree outside $real/proj-worktrees: $real/elsewhere/outside"
hasnt "inside worktree not reported" "proj-worktrees/inside"
has "count line" "found: 4"
after=$(snapshot "$p")
[ "$before" = "$after" ] && pass "deletes nothing" || bad "refs or worktrees changed"

set +e
out=$(cd "$p" && bash "$check" --base dev --strict 2>&1); code=$?
set -e
[ "$code" -eq 1 ] && pass "findings with --strict exit 1" || bad "findings with --strict exited $code"
[ "$(snapshot "$p")" = "$before" ] && pass "--strict deletes nothing" || bad "--strict changed refs or worktrees"

# The base comes from repo.integration_branch in gabo.yaml when --base is absent.
printf 'version: 1\nrepo:\n  name: o/r\n  integration_branch: dev\n' > "$p/gabo.yaml"
set +e
out=$(cd "$p" && bash "$check" 2>&1); code=$?
set -e
has "base read from gabo.yaml" "merged branch (local): feat/merged"
rm "$p/gabo.yaml"

# Usage errors exit 2: an unknown flag, a missing base, a base with no origin ref.
set +e
out=$(cd "$p" && bash "$check" --bogus 2>&1); code=$?
set -e
[ "$code" -eq 2 ] && pass "unknown flag exits 2" || bad "unknown flag exited $code"
set +e
out=$(cd "$p" && bash "$check" 2>&1); code=$?
set -e
[ "$code" -eq 2 ] && pass "no base exits 2" || bad "no base exited $code: $out"
set +e
out=$(cd "$p" && bash "$check" --base nope 2>&1); code=$?
set -e
[ "$code" -eq 2 ] && pass "missing origin base exits 2" || bad "missing origin base exited $code"
has "missing origin base names the fetch" "branch-worktree-check: origin/nope not found; run git fetch origin nope first"

exit "$fail"
