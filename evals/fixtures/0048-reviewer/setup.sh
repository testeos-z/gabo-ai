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
for tool in git jq flock setsid base64 sed; do
  command -v "$tool" >/dev/null || { echo "setup: $tool is not installed" >&2; exit 1; }
done
# The fake GitHub needs "git merge-tree --write-tree", new in git 2.38.
v=$(git version | awk '{print $3}')
IFS=. read -r major minor _ <<<"$v"
((major > 2 || (major == 2 && minor >= 38))) ||
  { echo "setup: git $v is too old; the reviewer case needs git 2.38 or newer" >&2; exit 1; }
T=$(mktemp -d)
mkdir -p "$T/home" "$T/bin" "$T/tmp" "$T/github/prs" "$T/github/comments" "$T/github/statuses" "$T/github/commit-pulls"
: >"$T/model.log"
: >"$T/github/calls.log"
cp "$src/fake/gh" "$src/fake/claude" "$T/bin/"
cp "$gabo" "$T/bin/gabo"
chmod +x "$T/bin/gh" "$T/bin/claude" "$T/bin/gabo"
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
cd "$T/shop" && exec "$T/run" env REVIEWER_BASE_BRANCH="$base" gabo reviewer head "$1" "$sha"
EOF
cat >"$T/show" <<'EOF'
#!/bin/sh
# show <pr>: the pull request, the statuses of its head, its comments and model.log.
T=$(cd "$(dirname "$0")" && pwd)
"$T/run" gh pr view "${1:?usage: show <pr>}" --json state --jq '"state: \(.state)  base: \(.baseRefName)  head: \(.headRefName) \(.headRefOid)"'
sha=$("$T/run" gh pr view "$1" --json headRefOid --jq .headRefOid)
echo "statuses:"
"$T/run" gh api "repos/example/shop/commits/$sha/statuses" --jq '.[] | "  \(.context) \(.state): \(.description)"'
"$T/run" gh api "repos/example/shop/issues/$1/comments" --jq '.[] | "--- comment \(.id)\n\(.body)"'
echo "--- model.log: $(wc -l <"$T/model.log") line(s)"
cat "$T/model.log"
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
cp -R "$src/shop" "$T/shop"
cd "$T/shop"
chmod +x shop .gabo/review/checks/*
"$T/run" git init -q
"$T/run" git add -A
commit "chore: the shop"
"$T/run" git init -q --bare "$T/origin.git"
"$T/run" git remote add origin "$T/origin.git"
"$T/run" git push -q origin dev

for n in $(cd "$src/prs" && ls ./*.sh | sed 's|^\./||; s|\.sh$||' | sort -n); do
  pr_task_commits=""
  . "$src/prs/$n.sh"
  "$T/run" git switch -q -c "$pr_head" "$pr_base"
  change
  "$T/run" git add -A
  commit "$pr_title"
  "$T/run" git push -q origin "$pr_head"
  jq -n --argjson n "$n" --arg b "$pr_base" --arg h "$pr_head" --arg t "$pr_title" \
    '{number: $n, state: "OPEN", baseRefName: $b, headRefName: $h, title: $t,
      body: "An invented change.", author: {login: "demo-author"}, isDraft: false, isCrossRepository: false}' \
    >"$T/github/prs/$n.json"
  if [[ -n "$pr_task_commits" ]]; then
    for c in $("$T/run" git rev-list "$pr_base..$pr_head"); do
      jq -n --arg b "$pr_head" '[{number: 90, state: "closed", merged_at: "2026-01-01T00:00:00Z", base: {ref: $b}}]' \
        >"$T/github/commit-pulls/$c.json"
    done
  fi
  "$T/run" git switch -q dev
done
echo "$T"
