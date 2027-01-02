#!/usr/bin/env bash
# Builds the reviewer case in a new mktemp -d folder and prints that folder.
# It writes nothing outside it and deletes nothing. See README.md.
#   sh setup.sh          uses the gabo found in PATH
#   GABO=<path> sh setup.sh
[ -n "${BASH_VERSION:-}" ] || exec bash "$0" "$@"
set -euo pipefail
src=$(cd "$(dirname "$0")" && pwd)
gabo=${GABO:-$(command -v gabo || true)}
[[ -n "$gabo" && -x "$gabo" ]] || { echo "setup: no gabo binary; set GABO=<path>" >&2; exit 1; }
gabo=$(cd "$(dirname "$gabo")" && pwd)/$(basename "$gabo")
for tool in git jq flock setsid base64 sed awk tar go; do
  command -v "$tool" >/dev/null || { echo "setup: $tool is not installed" >&2; exit 1; }
done
root=$(git -C "$src" rev-parse --show-toplevel) ||
  { echo "setup: the case must be inside a checkout of gabo" >&2; exit 1; }
# The case builds gabo with your Go as it is (GOTOOLCHAIN=local), so it must be
# as new as apps/cli/go.mod asks. Checked before any other go call.
need=$(awk '$1 == "go" { print $2 }' "$root/apps/cli/go.mod")
have=$(cd / && GOTOOLCHAIN=local go env GOVERSION | awk '{ sub(/^go/, "", $1); print $1 }')
[[ "$(printf '%s\n%s\n' "$need" "$have" | sort -V | head -n 1)" == "$need" ]] ||
  { echo "setup: Go $have is too old; apps/cli/go.mod needs Go $need or newer" >&2; exit 1; }
go_bin=$(command -v go)
modcache=$(go env GOMODCACHE)
# The fake GitHub needs "git merge-tree --write-tree", new in git 2.38.
v=$(git version | awk '{print $3}')
IFS=. read -r major minor _ <<<"$v"
((major > 2 || (major == 2 && minor >= 38))) ||
  { echo "setup: git $v is too old; the reviewer case needs git 2.38 or newer" >&2; exit 1; }
T=$(mktemp -d)
mkdir -p "$T/home" "$T/bin" "$T/tmp" "$T/github/prs" "$T/github/issues" "$T/github/comments" "$T/github/statuses" "$T/github/commit-pulls"
: >"$T/model.log"
: >"$T/github/calls.log"
: >"$T/bun.log"
cp "$src/fake/gh" "$src/fake/claude" "$src/fake/bun" "$T/bin/"
cp "$gabo" "$T/bin/gabo"
# go builds from your module cache only, into the folder of the case.
cat >"$T/bin/go" <<EOF
#!/bin/sh
exec env GOPROXY=$(printf '%q' "file://$modcache/cache/download") GOSUMDB=off GOTOOLCHAIN=local GOFLAGS=-modcacherw $(printf '%q' "$go_bin") "\$@"
EOF
chmod +x "$T/bin/gh" "$T/bin/claude" "$T/bin/gabo" "$T/bin/bun" "$T/bin/go"
# jq and friends may live outside /usr/bin: link them after the fakes.
for tool in git jq flock setsid; do ln -s "$(command -v "$tool")" "$T/bin/$tool"; done

# run: every command of the case starts from an empty environment.
cat >"$T/run" <<'EOF'
#!/bin/sh
T=$(cd "$(dirname "$0")" && pwd)
exec env -i HOME="$T/home" PATH="$T/bin:/usr/bin:/bin" TMPDIR="$T/tmp" CI=1 \
  GIT_CONFIG_NOSYSTEM=1 REVIEWER_REMOTE_URL="$T/origin.git" REVIEWER_MERGE_DELAY=0 "$@"
EOF
cat >"$T/review" <<'EOF'
#!/bin/sh
# review <pr>: starts the reviewer on the current head of that pull request.
T=$(cd "$(dirname "$0")" && pwd)
[ -f "$T/github/prs/${1:-none}.json" ] || { echo "usage: review <pr>" >&2; exit 2; }
sha=$("$T/run" gh pr view "$1" --json headRefOid --jq .headRefOid)
base=$("$T/run" gh pr view "$1" --json baseRefName --jq .baseRefName)
name=$(jq -r '.repo | ltrimstr("example/")' "$T/github/prs/$1.json")
origin=$T/$name.git
[ "$name" != shop ] || origin=$T/origin.git
cd "$T/$name" && exec "$T/run" env REVIEWER_BASE_BRANCH="$base" REVIEWER_REMOTE_URL="$origin" gabo reviewer head "$1" "$sha"
EOF
cat >"$T/show" <<'EOF'
#!/bin/sh
# show <pr>: the pull request, the statuses of its head, its comments and model.log.
T=$(cd "$(dirname "$0")" && pwd)
"$T/run" gh pr view "${1:?usage: show <pr>}" --json state --jq '"state: \(.state)  base: \(.baseRefName)  head: \(.headRefName) \(.headRefOid)"'
sha=$("$T/run" gh pr view "$1" --json headRefOid --jq .headRefOid)
repo=$(jq -r .repo "$T/github/prs/$1.json")
echo "statuses:"
"$T/run" gh api "repos/$repo/commits/$sha/statuses" --jq '.[] | "  \(.context) \(.state): \(.description)"'
"$T/run" gh api "repos/$repo/issues/$1/comments" --jq '.[] | "--- comment \(.id)\n\(.body)"'
echo "--- model.log: $(wc -l <"$T/model.log") line(s)"
cat "$T/model.log"
[ "$repo" != example/stall ] || { echo "--- bun.log"; cat "$T/bun.log"; }
EOF
chmod +x "$T/run" "$T/review" "$T/show"
"$T/run" git config --global user.name demo
"$T/run" git config --global user.email demo@example.com
"$T/run" git config --global init.defaultBranch dev
"$T/run" git config --global protocol.allow never
"$T/run" git config --global protocol.file.allow always

# The user-level reviewer of this gabo, installed in the HOME of the case.
mkdir "$T/install"
(cd "$T/install" && "$T/run" git init -q && "$T/run" gabo init </dev/null >"$T/install.log" 2>&1) ||
  { echo "setup: gabo init failed, see $T/install.log" >&2; exit 1; }

# Old commit dates, so that each comment is newer than the head it reviews.
commit() {
  "$T/run" env GIT_AUTHOR_DATE=2026-01-01T00:00:00Z GIT_COMMITTER_DATE=2026-01-01T00:00:00Z git commit -qm "$1"
}
# new_repo <name> <bare repository>: commits the files of $T/<name> and pushes dev.
new_repo() {
  cd "$T/$1"
  "$T/run" git init -q
  "$T/run" git add -A -f
  commit "chore: the $1"
  "$T/run" git init -q --bare "$2"
  "$T/run" git remote add origin "$2"
  "$T/run" git push -q origin dev
}
cp -R "$src/shop" "$T/shop"
chmod +x "$T/shop/shop" "$T/shop"/.gabo/review/checks/*
new_repo shop "$T/origin.git"
cp -R "$src/stall" "$T/stall"
new_repo stall "$T/stall.git"
# A copy of the committed files of this checkout, with a short gabo.yaml: the
# checks of this repository are too slow for the case and it needs another name.
mkdir "$T/gabo"
git -C "$root" archive HEAD | tar -x -C "$T/gabo"
cat >"$T/gabo/gabo.yaml" <<'EOF'
version: 1
mode: manual
parallelism: 1
repo:
  name: example/gabo
  integration_branch: dev
runtimes:
  coder: claude
  reviewer: claude
  assistant: claude
review:
  checks: [git --version]
  auto_merge: false
  human_only_paths: [gabo.yaml]
EOF
new_repo gabo "$T/gabo.git"
# Pull request 9 builds gabo from your module cache, with no network. Find a
# missing module now, not in the middle of a review. It changes no go.mod.
"$T/run" go -C "$T/gabo/apps/cli" list -mod=readonly -deps ./cmd/gabo >/dev/null 2>"$T/modules.log" || {
  cat "$T/modules.log" >&2
  echo "setup: the Go modules of gabo are not all in your module cache; run: go -C apps/cli mod download" >&2
  exit 1
}

for n in $(cd "$src/prs" && ls ./*.sh | sed 's|^\./||; s|\.sh$||' | sort -n); do
  pr_repo=shop pr_task_commits="" pr_body="An invented change." pr_contract=""
  . "$src/prs/$n.sh"
  cd "$T/$pr_repo"
  "$T/run" git switch -q -c "$pr_head" "$pr_base"
  change
  "$T/run" git add -A
  commit "$pr_title"
  "$T/run" git push -q origin "$pr_head"
  jq -n --argjson n "$n" --arg b "$pr_base" --arg h "$pr_head" --arg t "$pr_title" \
    --arg r "example/$pr_repo" --arg body "$pr_body" \
    '{number: $n, state: "OPEN", baseRefName: $b, headRefName: $h, title: $t,
      repo: $r, body: $body, author: {login: "demo-author"}, isDraft: false, isCrossRepository: false}' \
    >"$T/github/prs/$n.json"
  if [[ -n "$pr_contract" ]]; then
    jq -n --arg r "example/$pr_repo" --arg c "$pr_contract" \
      '{repo: $r, author: {login: "demo-author"}, body: $c, comments: []}' >"$T/github/issues/${pr_body#Refs #}.json"
  fi
  if [[ -n "$pr_task_commits" ]]; then
    for c in $("$T/run" git rev-list "$pr_base..$pr_head"); do
      jq -n --arg b "$pr_head" '[{number: 90, state: "closed", merged_at: "2026-01-01T00:00:00Z", base: {ref: $b}}]' \
        >"$T/github/commit-pulls/$c.json"
    done
  fi
  "$T/run" git switch -q dev
done
echo "$T"
