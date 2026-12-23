#!/usr/bin/env bash
# Tests for standards.sh (intent 0040 S23, plan T14): the violations baseline
# shrinks when a run finds fewer violations, grows only with an owner approval that
# is recorded in the baseline, and a standard with no rule is skipped with its
# reason. Every run uses one mktemp -d directory.
set -u

src="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
runner="$src/standards.sh"
work="$(mktemp -d "${TMPDIR:-/tmp}/gabo-standards-runner.XXXXXX")"
trap 'rm -rf "$work"' EXIT
failures=0
passes=0
ok() { echo "ok    $1"; passes=$((passes + 1)); }
bad() { echo "FAIL  $1"; failures=$((failures + 1)); }

mkdir -p "$work/green/a" "$work/red/a" "$work/red/c"
printf '// Package a does A.\npackage a\n' > "$work/green/a/a.go"
printf 'package a\n' > "$work/red/a/a.go"
printf '// Package c does C.\n\npackage c\n' > "$work/red/c/c.go"
rules="$work/rules.tsv"
baseline="$work/baseline"
ruled() { printf 'go-package-comment\tlocal custom rule\tgo-package-comment.sh\t-\n' > "$rules"; }
skipped() { printf 'go-tool-x\tbuilt-in rule\t-\tno built-in rule checks this\n' > "$rules"; }
run() { out="$(bash "$runner" "$rules" "$baseline" "$@" 2>&1)"; code=$?; }
expect_code() { if [ "$code" -eq "$1" ]; then ok "$2"; else bad "$2: exit want $1, got $code: $out"; fi; }
expect_out() { if printf '%s' "$out" | grep -qF -- "$1"; then ok "$2"; else bad "$2: want [$1], got [$out]"; fi; }
expect_base() { if [ "$(cat "$baseline" 2>/dev/null)" = "$1" ]; then ok "$2"; else bad "$2: baseline want [$1], got [$(cat "$baseline" 2>/dev/null)]"; fi; }

echo "# the runner"
if [ ! -f "$runner" ]; then
  bad "standards.sh is missing"
else
  ok "standards.sh exists"
  if bash -n "$runner"; then ok "bash -n is clean"; else bad "bash -n reports errors"; fi
  ruled; rm -f "$baseline"
  run "$work/green"
  expect_code 0 "a clean run exits 0"
  expect_out "go-package-comment: rung local custom rule: violations 0, baseline 0: unchanged" "a clean run reports its rung and counts"
  [ ! -e "$baseline" ] && ok "a clean run with no baseline writes none" || bad "a clean run wrote a baseline"

  echo "# growth needs an owner approval"
  ruled; rm -f "$baseline"
  run "$work/red"
  expect_code 1 "violations above an absent baseline fail"
  expect_out "violations 2, baseline 0: grew" "growth is named"
  [ ! -e "$baseline" ] && ok "a refused growth writes no baseline" || bad "a refused growth wrote a baseline"
  printf 'go-package-comment 1\n' > "$baseline"
  run "$work/red"
  expect_code 1 "growth above a recorded baseline fails"
  expect_base "go-package-comment 1" "a refused growth keeps the baseline"
  run "$work/red" --owner-approval ORG-1
  expect_code 0 "an owner approval allows the growth"
  expect_out "violations 2, baseline 1: approved" "the approved growth is named"
  expect_base "$(printf 'go-package-comment 2\n# approved go-package-comment 2 by ORG-1')" "the approval is recorded in the baseline"

  echo "# the baseline only shrinks"
  printf 'go-package-comment 2\n' > "$baseline"
  run "$work/red"
  expect_code 0 "the same count passes"
  expect_out "violations 2, baseline 2: unchanged" "an unchanged count is named"
  run "$work/green"
  expect_code 0 "fewer violations pass"
  expect_out "violations 0, baseline 2: shrunk" "a shrink is named"
  expect_base "go-package-comment 0" "the baseline shrinks to the new count"

  echo "# standards without a rule"
  skipped; rm -f "$baseline"
  run "$work/green"
  expect_code 0 "a skipped standard passes"
  expect_out "go-tool-x: skipped: rung built-in rule: no built-in rule checks this" "a skip records its rung and reason"
  [ ! -e "$baseline" ] && ok "a skip writes no baseline" || bad "a skip wrote a baseline"
  printf 'go-tool-x\tbuilt-in rule\t-\t\n' > "$rules"
  run "$work/green"
  expect_code 2 "a skip without a reason is refused"

  echo "# refusals"
  ruled
  printf 'go-missing\tlocal custom rule\tno-such-rule.sh\t-\n' > "$rules"
  run "$work/green"
  expect_code 2 "a rule script that is not shipped is refused"
  ruled
  run "$work/green" --owner-approval
  expect_code 2 "an owner approval without a reference is refused"
  run
  expect_code 2 "no arguments print the usage and exit 2"
fi

echo
echo "$passes passed, $failures failed"
[ "$failures" -eq 0 ]
