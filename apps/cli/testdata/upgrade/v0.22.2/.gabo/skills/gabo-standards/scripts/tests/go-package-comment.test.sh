#!/usr/bin/env bash
# Tests for rules/go-package-comment.sh (intent 0040 S23, plan T14): a package
# whose non-test files carry no package comment directly above the package clause
# is flagged on the violating fixture; the compliant fixture passes. Scratch state
# lives in one mktemp -d directory.
set -u

src="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
rule="$src/rules/go-package-comment.sh"
work="$(mktemp -d "${TMPDIR:-/tmp}/gabo-standards-rule.XXXXXX")"
trap 'rm -rf "$work"' EXIT
failures=0
passes=0
ok() { echo "ok    $1"; passes=$((passes + 1)); }
bad() { echo "FAIL  $1"; failures=$((failures + 1)); }

red="$work/red"
green="$work/green"
mkdir -p "$red/a" "$red/b" "$red/c" "$green/a" "$green/b"
printf 'package a\n\nfunc A() {}\n' > "$red/a/a.go"
printf '// Package a tests A.\npackage a\n' > "$red/a/a_test.go"
printf '// Package b does B.\npackage b\n' > "$red/b/b.go"
printf '// Package c does C.\n\npackage c\n' > "$red/c/c.go"
printf '// Package a does A.\npackage a\n' > "$green/a/a.go"
printf '// Package b does B.\n// More detail.\npackage b\n' > "$green/b/b.go"

echo "# the rule"
if [ ! -f "$rule" ]; then
  bad "rules/go-package-comment.sh is missing"
else
  ok "rules/go-package-comment.sh exists"
  if bash -n "$rule"; then ok "bash -n is clean"; else bad "bash -n reports errors"; fi
  got="$(bash "$rule" "$red")"; code=$?
  want="$(printf 'a\nc')"
  if [ "$got" = "$want" ]; then ok "violating fixture lists the undocumented packages a and c"; else bad "violating fixture: want [$want] got [$got]"; fi
  if [ "$code" -eq 0 ]; then ok "violations exit 0 (the runner counts them)"; else bad "violations exit $code, want 0"; fi
  got="$(bash "$rule" "$green")"; code=$?
  if [ -z "$got" ] && [ "$code" -eq 0 ]; then ok "compliant fixture prints nothing and exits 0"; else bad "compliant fixture: got [$got] exit $code"; fi
fi

echo
echo "$passes passed, $failures failed"
[ "$failures" -eq 0 ]
