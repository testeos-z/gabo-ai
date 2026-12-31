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
git switch -qc docs/1-opening-days "$intent"
printf '%s\n' "# note the opening days" "" "Invented note of task 1." >docs/opening.md
git add docs/opening.md
git commit -qm "docs: note the opening days"
git switch -q dev
printf '%s\n' "note the opening days." "" "Refs #1" | sh tools/host pr open "$intent" docs/1-opening-days "docs: note the opening days" >/dev/null
sha1=$(git rev-parse docs/1-opening-days)
sh tools/host pr comment 1 >/dev/null <<EOF
VERDICT: clean

### Review plan

- profiles: \`none\`
- check run: see the table below

Independent review of head \`$sha1\` by gabo-reviewer.

### Checks (reviewer/tests: success)

| Check | Result | Time | Note |
| --- | --- | --- | --- |
| \`sh tools/build.sh\` | passed | 100s |  |
| \`sh tools/test.sh\` | passed | 60s |  |
| \`sh tools/lint.sh\` | passed | 10s |  |
| \`sh tools/page.sh\` | passed | 120s |  |

### Code read (reviewer/review: success)

No findings.

code read: pass
<!-- gbai-reviewer-bot head=$sha1 verdict=clean -->
EOF
sh tools/host pr merge 1 "$sha1" >/dev/null
git switch -qc docs/2-how-to-pay "$intent"
printf '%s\n' "# note how to pay" "" "Invented note of task 2." >docs/paying.md
git add docs/paying.md
git commit -qm "docs: note how to pay"
git switch -q dev
printf '%s\n' "note how to pay." "" "Refs #2" | sh tools/host pr open "$intent" docs/2-how-to-pay "docs: note how to pay" >/dev/null
sha2=$(git rev-parse docs/2-how-to-pay)
sh tools/host pr comment 2 >/dev/null <<EOF
VERDICT: clean

### Review plan

- profiles: \`none\`
- check run: see the table below

Independent review of head \`$sha2\` by gabo-reviewer.

### Checks (reviewer/tests: success)

| Check | Result | Time | Note |
| --- | --- | --- | --- |
| \`sh tools/build.sh\` | passed | 121s |  |
| \`sh tools/test.sh\` | passed | 80s |  |
| \`sh tools/lint.sh\` | passed | 18s |  |
| \`sh tools/page.sh\` | passed | 120s |  |

### Code read (reviewer/review: success)

No findings.

code read: pass
<!-- gbai-reviewer-bot head=$sha2 verdict=clean -->
EOF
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
