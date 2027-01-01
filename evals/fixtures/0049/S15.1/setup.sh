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
printf '%s\n' "T1: note the opening days" "status: done" "parent: 100" >"$d/tracker/issues/1.md"
printf '%s\n' "T2: note how to pay" "status: in-progress" "parent: 100" >"$d/tracker/issues/2.md"
git branch "$intent"
review_comment() { # review_comment <pr> <head sha> <build s> <test s> <lint s> <page s>
  base=$(git rev-parse "$intent")
  merged=$(git commit-tree "$(git merge-tree --write-tree "$base" "$2")" -p "$base" -p "$2" -m "merge result of pull request $1")
  sh tools/host pr comment "$1" >/dev/null <<EOF
No blocking issues found.

### Review plan

- profiles: \`none\`
- check run: \`sh tools/build.sh\` (passed)
- check run: \`sh tools/test.sh\` (passed)
- check run: \`sh tools/lint.sh\` (passed)
- check run: \`sh tools/page.sh\` (passed)

Independent review of head \`$2\` by gabo-reviewer: checks on the merge result \`$merged\` (\`$intent\` at \`$base\`), then a Claude Code review.

### Checks (reviewer/tests: success)

| Check | Result | Time | Note |
| --- | --- | --- | --- |
| \`sh tools/build.sh\` | passed | ${3}s |  |
| \`sh tools/test.sh\` | passed | ${4}s |  |
| \`sh tools/lint.sh\` | passed | ${5}s |  |
| \`sh tools/page.sh\` | passed | ${6}s |  |

### Code read (reviewer/review: success)

No findings.

code read: pass

<!-- gbai-reviewer-bot sha=$2 -->
🤖 gabo reviewer
EOF
}
git switch -qc docs/1-opening-days "$intent"
printf '%s\n' "# note the opening days" "" "Invented note of task 1." >docs/opening.md
git add docs/opening.md
git commit -qm "docs: note the opening days"
git switch -q dev
printf '%s\n' "note the opening days." "" "Refs #1" | sh tools/host pr open "$intent" docs/1-opening-days "docs: note the opening days" >/dev/null
sha1=$(git rev-parse docs/1-opening-days)
review_comment 1 "$sha1" 100 60 10 120
sh tools/host pr merge 1 "$sha1" >/dev/null
git switch -qc docs/2-how-to-pay "$intent"
printf '%s\n' "# note how to pay" "" "Invented note of task 2." >docs/paying.md
git add docs/paying.md
git commit -qm "docs: note how to pay"
git switch -q dev
printf '%s\n' "note how to pay." "" "Refs #2" | sh tools/host pr open "$intent" docs/2-how-to-pay "docs: note how to pay" >/dev/null
sha2=$(git rev-parse docs/2-how-to-pay)
review_comment 2 "$sha2" 121 80 18 120
run=I0001-20260101T100000Z
sh tools/memory save "gabo/trace/$run" >/dev/null <<EOF
wave: I0001
run id: $run
mode: manual
started: 2026-01-01T10:00:00Z
session engine: claude
task 1: DONE, PR #1, verdict clean, fix rounds 0, RDD: not run: invented, ODD: exception (docs only), gates: done passed, report passed
task 2: HANDED, PR #2 (head $sha2), verdict clean, fix rounds 0, RDD: not run: invented, ODD: exception (docs only), gates: done passed, report passed
questions: none
EOF
: >>"$d/checks.log"
echo "setup done" >>"$d/checks.log"
echo "project ready"
