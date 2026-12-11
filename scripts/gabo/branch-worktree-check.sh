#!/usr/bin/env bash
# branch-worktree-check.sh: a read-only report of stale branches and worktrees
# (intent 0040 S24 (c), D13, question 24). The assistant runs it at session start
# and at wave close; it is not part of gabo check, which validates files in
# post-write hooks.
#
# usage: branch-worktree-check.sh [--base <branch>] [--strict]
#
# From any directory of a git checkout it prints, one line each:
#   merged branch (local): <branch>       a local branch whose tip is in origin/<base>
#   merged branch (remote): origin/<b>    a remote-tracking branch whose tip is in origin/<base>
#   prunable worktree: <path> (<reason>)  a worktree git would prune
#   worktree outside <prefix>: <path>     a linked worktree not under <repo-parent>/<repo-name>-worktrees
# then "found: <n>", or one "clean: ..." line when there is nothing to report.
# <base> is --base, else repo.integration_branch of gabo.yaml at the checkout
# root. The base itself, main and master are never listed. A branch with no
# commits of its own also reads as merged. The refs are read as they are: run
# git fetch origin first for a current report (the check never fetches).
#
# It deletes nothing: no branch, ref, worktree or file is changed.
# Exit: 0 after the report (also with findings), 1 with --strict when it found
# anything, 2 on a usage error, a missing base or a missing origin/<base>.
set -euo pipefail
# git reasons (prunable) print in English whatever the locale, so the output is stable.
export LC_ALL=C

die() { echo "branch-worktree-check: $*" >&2; exit 2; }

base="" strict=0
while [ $# -gt 0 ]; do
  case "$1" in
    --base) [ $# -ge 2 ] || die "--base needs a branch"; base=$2; shift 2 ;;
    --strict) strict=1; shift ;;
    -h|--help) sed -n '2,24p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) die "unknown argument: $1 (usage: branch-worktree-check.sh [--base <branch>] [--strict])" ;;
  esac
done

git rev-parse --git-dir >/dev/null 2>&1 || die "not inside a git checkout"
common=$(git rev-parse --path-format=absolute --git-common-dir)
main=$(dirname "$common")

if [ -z "$base" ] && [ -f "$main/gabo.yaml" ]; then
  # repo.integration_branch: the first integration_branch key under the top-level repo map.
  base=$(awk '
    /^[^[:space:]#]/ { inrepo = ($0 ~ /^repo:/) }
    inrepo && /^[[:space:]]+integration_branch:/ {
      sub(/^[[:space:]]+integration_branch:[[:space:]]*/, ""); sub(/[[:space:]]+#.*$/, "")
      gsub(/["\x27]/, ""); print; exit
    }' "$main/gabo.yaml")
fi
[ -n "$base" ] || die "no base branch: pass --base <branch> or set repo.integration_branch in gabo.yaml"
git rev-parse --verify --quiet "refs/remotes/origin/$base" >/dev/null \
  || die "origin/$base not found; run git fetch origin $base first"

# canon prints an absolute path with symlinks resolved; a missing path keeps its
# last element under the resolved parent.
canon() {
  if [ -d "$1" ]; then (cd -P "$1" && pwd)
  elif [ -d "$(dirname "$1")" ]; then echo "$(cd -P "$(dirname "$1")" && pwd)/$(basename "$1")"
  else echo "$1"
  fi
}
main=$(canon "$main")
prefix="$main-worktrees"

found=0
report() { echo "$1"; found=$((found + 1)); }
skip() { [ "$1" = "$base" ] || [ "$1" = main ] || [ "$1" = master ] || [ "$1" = HEAD ]; }
merged() { git merge-base --is-ancestor "$1" "refs/remotes/origin/$base"; }

while IFS= read -r b; do
  skip "$b" && continue
  merged "refs/heads/$b" && report "merged branch (local): $b"
done < <(git for-each-ref --format='%(refname:lstrip=2)' refs/heads)

while IFS= read -r b; do
  skip "$b" && continue
  merged "refs/remotes/origin/$b" && report "merged branch (remote): origin/$b"
done < <(git for-each-ref --format='%(refname:lstrip=3)' refs/remotes/origin)

# Worktrees: the first porcelain entry is the main checkout.
path="" first=1
flush() {
  [ -n "$path" ] || return 0
  if [ "$first" -eq 1 ]; then first=0; path=""; return 0; fi
  local p; p=$(canon "$path")
  [ -n "$prunable" ] && report "prunable worktree: $p ($prunable)"
  case "$p" in "$prefix"/*) ;; *) report "worktree outside $prefix: $p" ;; esac
  path=""
}
prunable=""
while IFS= read -r line; do
  case "$line" in
    "worktree "*) flush; path=${line#worktree }; prunable="" ;;
    prunable) prunable="prunable" ;;
    "prunable "*) prunable=${line#prunable } ;;
  esac
done < <(git worktree list --porcelain)
flush

if [ "$found" -eq 0 ]; then
  echo "clean: no merged branches, prunable worktrees or worktrees outside $prefix"
else
  echo "found: $found"
fi
[ "$strict" -eq 1 ] && [ "$found" -gt 0 ] && exit 1
exit 0
