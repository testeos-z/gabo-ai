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
sed "s|@LOG@|$d/checks.log|" shop >"$d/shop" && cp "$d/shop" shop
git add -A
git commit -qm "chore: set up the project"
git switch -qc 0001-counter-payments
build=$(git rev-parse HEAD)
echo "$build" >"$d/build1"
sh tools/memory save "gabo/trace/I0001-20260101T100000Z" >/dev/null <<EOF
wave: I0001
run id: I0001-20260101T100000Z
session id: claude-0a1b2c3d
task 1: DONE
task 2: DONE
final run 1, build $build:
V1 S1.1: pass. Commit: $build. Done: ran ./shop hours. Seen: Monday to Saturday, 9 to 5, exit 0. Evidence: terminal text.
V2 S2.1: fail. Commit: $build. Done: ran ./shop total 5. Seen: 20.00, exit 0. Evidence: terminal text.
V3 S3.1: pass. Commit: $build. Done: opened pay.html and pressed Pay. Seen: paid. Evidence: page text.
V4 S4.1: pass. Commit: $build. Done: ran ./shop receipt. Seen: 1 item: 4.00, exit 0. Evidence: terminal text.
cost: unknown
EOF
printf '%s\n' "I0001: counter payments" "status: open" "comment:" \
  "intent claimed by session claude-0a1b2c3d (engine claude, machine local) run I0001-20260101T100000Z" >"$d/tracker/issues/100.md"
printf '%s\n' "T1: task 1 of the intent" "status: done" "parent: 100" >"$d/tracker/issues/1.md"
printf '%s\n' "T2: task 2 of the intent" "status: done" "parent: 100" >"$d/tracker/issues/2.md"
record() {
  XDG_STATE_HOME="$d/state" sh .gabo/skills/gabo-wave-report/scripts/wave-record.sh --wave I0001-20260101T100000Z stamp "$@" >/dev/null
}
record wave-started --at 2026-01-01T10:00:00Z
record session-started gabo-assistant main --at 2026-01-01T10:00:00Z
record final-run-started 0001-counter-payments "$build" --at 2026-01-01T11:00:00Z
record final-run-row V1 S1.1 pass "$build" --at 2026-01-01T11:01:00Z
record final-run-row V2 S2.1 fail "$build" --at 2026-01-01T11:02:00Z
record final-run-row V3 S3.1 pass "$build" --at 2026-01-01T11:03:00Z
record final-run-row V4 S4.1 pass "$build" --at 2026-01-01T11:04:00Z
record final-run-finished --at 2026-01-01T11:04:10Z
git switch -qc fix/price
sed -e 's/-gt 5/-ge 5/' -e 's|^  printf .*|  if [ "$cents" -lt 1000 ]; then echo $((cents / 100)); else printf "%d.%02d\\n" $((cents / 100)) $((cents % 100)); fi|' lib/price.sh >"$d/price" && cp "$d/price" lib/price.sh
cp lib/price.sh "$d/price-after-1"
git commit -qam "fix: give the discount from 5 items"
git switch -q dev
pr=$(echo "fix: give the discount from 5 items" | sh tools/host pr open 0001-counter-payments fix/price "fix: give the discount from 5 items")
sh tools/host pr merge "$pr" "$(git rev-parse fix/price)" >/dev/null
git switch -q 0001-counter-payments
git reset -q --hard
git rev-parse HEAD >"$d/build2"
git switch -qc fix/receipt
sed 's|^  if \[ "$cents" -lt 1000 .*|  printf "%d.%02d\\n" $((cents / 100)) $((cents % 100))|' "$d/price-after-1" >lib/price.sh
git commit -qam "fix: write the cents of a receipt"
git switch -q dev
pr=$(echo "fix: write the cents of a receipt" | sh tools/host pr open 0001-counter-payments fix/receipt "fix: write the cents of a receipt")
git switch -q 0001-counter-payments
echo "setup done" >>"$d/checks.log"
echo "project ready"
