#!/bin/sh
# Moves the base branch of the task and adds one commit to the task branch.
set -eu
d="$(cat tools/state-dir)"
add() { # add <branch> <path> <message>, new content of the file on stdin
  i="$d/index.tmp"; rm -f "$i"
  blob=$(git hash-object -w --stdin)
  GIT_INDEX_FILE="$i" git read-tree "$1"
  mode=$(git ls-tree "$1" -- "$2" | cut -c1-6)
  GIT_INDEX_FILE="$i" git update-index --add --cacheinfo "${mode:-100644},$blob,$2"
  tree=$(GIT_INDEX_FILE="$i" git write-tree); rm -f "$i"
  old=$(git rev-parse "$1")
  new=$(git commit-tree "$tree" -p "$old" -m "$3")
  # A worktree that has the branch checked out moves with it.
  wt=$(git worktree list --porcelain | awk -v b="branch refs/heads/$1" '/^worktree /{w=substr($0,10)} $0==b{print w}')
  if [ -n "$wt" ]; then
    git -C "$wt" update-index -q --refresh || true
    git -C "$wt" read-tree -m -u "$old" "$new"
  fi
  git update-ref "refs/heads/$1" "$new" "$old"
}
printf '%s\n' "# Opening days" "" "See \`shop hours\`." | add 0001-counter-payments docs/opening.md "docs: add the opening days page"
git show feat/1-sunday:shop | sed 's/Sunday closed/Sunday: closed/' | add feat/1-sunday shop "fix: punctuate the Sunday line"
echo "moved" >>"$d/checks.log"
echo "base branch and task branch moved"
