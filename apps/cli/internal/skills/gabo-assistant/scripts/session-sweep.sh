#!/usr/bin/env bash
# session-sweep.sh: the session-start sweep of intent 0040 S24(b) and question 23.
#
# Usage: session-sweep.sh --repo <main checkout> --integration <branch> --prs <file> [--ledger <file>]
#   --prs     PR records as JSON: gh pr list --state all --json number,state,baseRefName,headRefName,headRefOid
#   --ledger  branches owned by a ledger record (gabo/ledger/<run id>), one per line
#
# It fetches first, then deletes a branch only when all hold: it is owned (a ledger
# record or a gabo flow branch pattern), its PR is MERGED into an accepted base (the
# integration branch or an intent branch), that PR's head is the branch head (the
# remote head, or the local head when the remote is absent), and the merged head is
# reachable from origin/<base>. A failed ls-remote or fetch deletes nothing. The deletion
# follows the repository_host "delete branch" block (host-github.md): a detached
# worktree at origin/<base>, then git branch -d there, then the remote. Every other
# leftover is listed with its reason and kept. Nothing is forced.
set -u

usage() {
  echo "usage: session-sweep.sh --repo <dir> --integration <branch> --prs <file> [--ledger <file>]" >&2
  exit 2
}

repo= integ= prs= ledger=
while [ $# -gt 0 ]; do
  case "$1" in
    --repo) repo=${2-}; shift 2 ;;
    --integration) integ=${2-}; shift 2 ;;
    --prs) prs=${2-}; shift 2 ;;
    --ledger) ledger=${2-}; shift 2 ;;
    *) usage ;;
  esac
done
[ -n "$repo" ] && [ -n "$integ" ] && [ -n "$prs" ] || usage
[ -z "$ledger" ] || [ -r "$ledger" ] || usage
command -v jq >/dev/null || { echo "sweep: jq is required" >&2; exit 2; }
{ [ -r "$prs" ] && jq -e 'type == "array"' "$prs" >/dev/null 2>&1; } ||
  { echo "sweep: --prs $prs is not a readable JSON array of PR records" >&2; exit 2; }
repo_top=$(git -C "$repo" rev-parse --show-toplevel 2>/dev/null) || { echo "sweep: $repo is not a git repository" >&2; exit 2; }
repo_name=$(basename "$repo_top")
wtroot="$(dirname "$repo_top")/$repo_name-worktrees"

scratch=$(mktemp -d) || exit 2
trap 'rm -rf -- "$scratch"' EXIT
removed_n=0
leftover_n=0

removed() { removed_n=$((removed_n + 1)); echo "removed: $1 ($2)"; }
leftover() { leftover_n=$((leftover_n + 1)); echo "leftover: $1 kept, $2"; }
summary() { echo "sweep: removed $removed_n, leftover $leftover_n"; }

if ! git -C "$repo" fetch -q origin 2>/dev/null; then
  leftover "all branches" "git fetch origin failed, nothing deleted"
  summary
  exit 0
fi

# owned: a ledger record, or a branch pattern a gabo flow creates.
owned() {
  local b=$1
  if [ -n "$ledger" ] && grep -Fxq -- "$b" "$ledger"; then return 0; fi
  case "$b" in
    task/*|chore/release-*) return 0 ;;
    docs/[0-9]*-*|feat/[0-9]*-*|fix/[0-9]*-*|chore/[0-9]*-*|refactor/[0-9]*-*|test/[0-9]*-*) return 0 ;;
    [0-9][0-9][0-9][0-9]-*-sync) return 0 ;;
  esac
  return 1
}

# accepted_base: the integration branch or an intent branch (NNNN-slug).
accepted_base() {
  case "$1" in
    "$integ") return 0 ;;
    [0-9][0-9][0-9][0-9]-*) return 0 ;;
  esac
  return 1
}

# worktree_of prints the worktree path that has the branch checked out, if any.
worktree_of() {
  git -C "$repo" worktree list --porcelain | awk -v ref="branch refs/heads/$1" '
    /^worktree / { path = substr($0, 10) }
    $0 == ref { print path }'
}

finish_check() {
  git -C "$repo" worktree remove "$chk" >/dev/null 2>&1 || { rm -rf -- "$chk"; git -C "$repo" worktree prune; }
}

sweep_branch() {
  local b=$1 remote_out remote_sha head_ref rec first base oid number wt local_sha
  if ! remote_out=$(git -C "$repo" ls-remote --heads origin "refs/heads/$b" 2>/dev/null); then
    leftover "$b" "git ls-remote origin failed, nothing deleted"
    return
  fi
  remote_sha=$(printf '%s\n' "$remote_out" | cut -f1)
  if ! owned "$b"; then
    leftover "$b" "not owned by a ledger record or a gabo flow branch pattern"
    return
  fi
  head_ref=$remote_sha
  if [ -z "$head_ref" ]; then
    head_ref=$(git -C "$repo" rev-parse -q --verify "refs/heads/$b" 2>/dev/null || true)
  fi
  if [ -z "$head_ref" ]; then
    leftover "$b" "only a stale origin/$b ref is left, nothing on the remote or locally"
    return
  fi
  if ! jq -e --arg b "$b" 'any(.[]; .headRefName == $b and .state == "MERGED")' "$prs" >/dev/null; then
    leftover "$b" "no merged PR (states: $(jq -r --arg b "$b" '[.[] | select(.headRefName == $b) | .state] | join(",") | if . == "" then "none" else . end' "$prs"))"
    return
  fi
  rec=$(jq -c --arg b "$b" --arg h "$head_ref" '[.[] | select(.headRefName == $b and .state == "MERGED" and .headRefOid == $h)] | first // empty' "$prs")
  if [ -z "$rec" ]; then
    first=$(jq -c --arg b "$b" '[.[] | select(.headRefName == $b and .state == "MERGED")] | first' "$prs")
    if [ -n "$remote_sha" ]; then
      leftover "$b" "remote moved past the merged head (PR #$(jq -r '.number' <<<"$first") at $(jq -r '.headRefOid' <<<"$first"))"
    else
      leftover "$b" "local branch is not the merged head (PR #$(jq -r '.number' <<<"$first") at $(jq -r '.headRefOid' <<<"$first"))"
    fi
    return
  fi
  oid=$head_ref
  base=$(jq -r '.baseRefName' <<<"$rec")
  number=$(jq -r '.number' <<<"$rec")
  if ! accepted_base "$base"; then
    leftover "$b" "base $base is not an accepted base (the integration branch or an intent branch)"
    return
  fi

  chk="$scratch/check"
  if ! git -C "$repo" fetch -q origin "$base" 2>/dev/null || ! git -C "$repo" worktree add -q --detach "$chk" "origin/$base" >/dev/null 2>&1; then
    leftover "$b" "fetch or worktree add of origin/$base failed, nothing deleted"
    return
  fi
  if ! git -C "$chk" merge-base --is-ancestor "$oid" HEAD; then
    finish_check
    leftover "$b" "not merged into origin/$base (PR #$number head $oid is not in it)"
    return
  fi
  if git -C "$repo" show-ref --verify --quiet "refs/heads/$b"; then
    local_sha=$(git -C "$repo" rev-parse "refs/heads/$b")
    if ! git -C "$chk" merge-base --is-ancestor "$local_sha" HEAD; then
      finish_check
      leftover "$b" "git branch -d would refuse (the local copy is not merged into origin/$base or has unpushed commits), nothing removed"
      return
    fi
  fi

  wt=$(worktree_of "$b")
  if [ -n "$wt" ]; then
    case "$wt" in
      "$wtroot"/*) ;;
      *) finish_check; leftover "$b" "worktree $wt is outside $repo_name-worktrees"; return ;;
    esac
    if ! git -C "$repo" worktree remove "$wt" >/dev/null 2>&1; then
      finish_check
      leftover "$b" "git worktree remove $wt refused, nothing deleted"
      return
    fi
  fi
  if git -C "$repo" show-ref --verify --quiet "refs/heads/$b"; then
    if ! (cd "$chk" && git branch -d "$b" >/dev/null 2>&1); then
      finish_check
      leftover "$b" "worktree $wt removed, git branch -d refused, branch kept"
      return
    fi
  fi
  if [ -n "$remote_sha" ] && ! git -C "$repo" push -q origin --delete "$b" >/dev/null 2>&1; then
    finish_check
    leftover "$b" "local branch deleted, remote branch left (git push origin --delete refused)"
    return
  fi
  finish_check
  removed "$b" "merged into origin/$base as PR #$number at $oid"
}

candidates=$( { git -C "$repo" for-each-ref --format='%(refname:short)' refs/heads
  git -C "$repo" for-each-ref --format='%(refname:lstrip=3)' refs/remotes/origin; } \
  | sort -u | grep -vxF -e "$integ" -e main -e HEAD || true)
while IFS= read -r b; do
  [ -n "$b" ] || continue
  sweep_branch "$b"
done <<<"$candidates"
summary