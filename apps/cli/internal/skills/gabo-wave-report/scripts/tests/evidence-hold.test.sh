#!/usr/bin/env bash
# Tests for evidence-hold.sh (intent 0049 S13, plan T32): published evidence holds no
# credential or personal data, the Seen text never copies one, and each published
# reference opens. Fake values are built here at run time, never stored in the repository.

src="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
script="$src/evidence-hold.sh"
failures=0
passes=0
work="$(mktemp -d "${TMPDIR:-/tmp}/gabo-evidence-hold-test.XXXXXX")"
trap 'rm -rf "$work"' EXIT
[[ -n "$work" ]] || exit 2
fake_token="gh""p_$(printf 'a%.0s' $(seq 1 36))"
fake_email="reviewer.test@example.org"

ok() { echo "ok    $1"; passes=$((passes + 1)); }
bad() { echo "FAIL  $1"; failures=$((failures + 1)); }

expect_eq() {
  if [[ "$2" == "$1" ]]; then ok "$3"; else bad "$3"; echo "      want: $1"; echo "      got:  $2"; fi
}
expect_has() {
  if grep -Fq -- "$1" <<<"$2"; then ok "$3"; else bad "$3"; echo "      want: $1"; echo "      got:  $2"; fi
}
expect_lacks() {
  if grep -Fq -- "$1" <<<"$2"; then bad "$3"; echo "      must not show: $1"; else ok "$3"; fi
}

run() { bash "$script" "$@" 2>&1; }

printf 'Run: shop hours\nResult: open at 09:00\n' > "$work/clean.md"
printf 'config: %s\n' "$fake_token" > "$work/token.md"
printf 'token=invented-0049\n' > "$work/assign.md"
printf 'contact %s\n' "$fake_email" > "$work/mail.md"

out="$(run check "$work/clean.md")"; rc=$?
expect_eq "Evidence: $work/clean.md" "$out" "I0049P28 clean evidence is published"
expect_eq "0" "$rc" "I0049P28 clean evidence exits 0"

out="$(run check "$work/token.md")"; rc=$?
expect_has "Evidence: held back: a token or key pattern" "$out" "I0049P28 a token pattern is held back with its reason"
expect_lacks "$fake_token" "$out" "I0049P28 a token pattern is never printed"
expect_eq "0" "$rc" "I0049P28 a held token exits 0"

out="$(run check "$work/assign.md")"
expect_has "held back: a credential assignment" "$out" "I0049P28 a credential assignment is held back"
expect_lacks "invented-0049" "$out" "I0049P28 a credential assignment value is never printed"

out="$(run check "$work/mail.md")"
expect_has "held back: an email address" "$out" "I0049P28 an email address is held back with its reason"
expect_lacks "$fake_email" "$out" "I0049P28 an email address is never printed"

out="$(run check "$work/missing.md")"; rc=$?
expect_has "held back: cannot read the evidence" "$out" "I0049P28 an unreadable evidence is held back"
expect_eq "0" "$rc" "I0049P28 an unreadable evidence exits 0 with the hold"

out="$(run seen "the token $fake_token was used")"; rc=$?
expect_has "Seen: refused:" "$out" "I0049P28 a Seen text with a token is refused"
expect_lacks "$fake_token" "$out" "I0049P28 a refused Seen text is not echoed"
expect_eq "1" "$rc" "I0049P28 a refused Seen text exits 1"

out="$(run seen "open at 09:00")"; rc=$?
expect_eq "Seen: open at 09:00" "$out" "I0049P28 a clean Seen text is kept"
expect_eq "0" "$rc" "I0049P28 a clean Seen text exits 0"

mkdir -p "$work/root/docs"
printf '# A\n' > "$work/root/docs/a.md"
printf 'See \x60docs/a.md\x60 and docs/b.md and https://example.org/x.md\n' > "$work/summary.md"
out="$(run refs "$work/root" "$work/summary.md")"; rc=$?
expect_has "ref ok: docs/a.md" "$out" "I0049P29 an existing reference opens"
expect_has "ref missing: docs/b.md" "$out" "I0049P29 a missing reference is named"
expect_has "ref not checked: https://example.org/x.md" "$out" "I0049P29 a URL is named as not checked"
expect_eq "1" "$rc" "I0049P29 a missing reference exits 1"

printf 'See \x60docs/a.md\x60\n' > "$work/summary2.md"
out="$(run refs "$work/root" "$work/summary2.md")"; rc=$?
expect_eq "0" "$rc" "I0049P29 all references open exits 0"

mkdir -p "$work/root2/docs"
printf '# B\n' > "$work/root2/docs/a.json"
printf '{"token": "abc123def"}\n' > "$work/quoted.json"
out="$(run check "$work/quoted.json")"
expect_has "held back: a credential assignment" "$out" "I0049P28 a quoted JSON token assignment is held back"
expect_lacks "abc123def" "$out" "I0049P28 a quoted JSON token value is never printed"

out="$(run refs "$work/root" "$work/root")"; rc=$?
expect_has "ref missing: cannot read the summary" "$out" "I0049P29 a directory as summary is refused"
expect_eq "1" "$rc" "I0049P29 a directory as summary exits 1"

printf 'See ../outside.md\n' > "$work/outside.md"
out="$(run refs "$work/root" "$work/outside.md")"; rc=$?
expect_has "ref missing: outside the root: ../outside.md" "$out" "I0049P29 a reference outside the root is missing"
expect_eq "1" "$rc" "I0049P29 a reference outside the root exits 1"

url="https://example.org/?t=$fake_token"
printf 'See %s\n' "$url" > "$work/url.md"
out="$(run refs "$work/root" "$work/url.md")"
expect_has "ref not checked: a URL held back: a token or key pattern" "$out" "I0049P29 a URL with a token is held back"
expect_lacks "$fake_token" "$out" "I0049P29 a URL with a token is never printed"

printf 'See docs/a.json5\n' > "$work/ext.md"
out="$(run refs "$work/root2" "$work/ext.md")"; rc=$?
expect_has "ref not checked: docs/a.json5" "$out" "I0049P29 an unknown extension is named as not checked"
expect_lacks "ref ok: docs/a.json" "$out" "I0049P29 an unknown extension is not read as a prefix"
expect_eq "0" "$rc" "I0049P29 an unknown extension is not checked and exits 0"

printf 'ok\n' > "$work/name-$fake_token.txt"
out="$(run check "$work/name-$fake_token.txt")"
expect_has "Evidence: held back: a token or key pattern" "$out" "I0049P28 a file name with a token is held back"
expect_lacks "$fake_token" "$out" "I0049P28 a file name with a token is never printed"

printf 'See docs/%s.md\n' "$fake_token" > "$work/pathtok.md"
out="$(run refs "$work/root" "$work/pathtok.md")"; rc=$?
expect_lacks "$fake_token" "$out" "I0049P29 a reference path with a token is never printed"
expect_eq "1" "$rc" "I0049P29 a reference path with a token exits 1"

printf 'See docs/b.md.\n' > "$work/stop.md"
out="$(run refs "$work/root" "$work/stop.md")"; rc=$?
expect_has "ref missing: docs/b.md" "$out" "I0049P29 a reference followed by a full stop is named"
expect_eq "1" "$rc" "I0049P29 a reference followed by a full stop exits 1 when missing"

printf 'AWS_SECRET_ACCESS_KEY=abc123xyz\n' > "$work/aws.env"
out="$(run check "$work/aws.env")"
expect_has "held back: a credential assignment" "$out" "I0049P28 a suffixed secret key is held back"
expect_lacks "abc123xyz" "$out" "I0049P28 a suffixed secret key value is never printed"

printf 'Authorization: Bearer abc123xyz\n' > "$work/auth.md"
out="$(run check "$work/auth.md")"
expect_has "held back: a credential assignment" "$out" "I0049P28 an authorization header is held back"
expect_lacks "abc123xyz" "$out" "I0049P28 an authorization header value is never printed"

printf 'PNG\000\000\000\rIHDR\n' > "$work/shot.png"
out="$(run check "$work/shot.png")"
expect_has "held back: a binary file, not read" "$out" "I0049P28 a binary file is held back, not read"

printf '%s\n' '{\"token\": \"abc123value\"}' > "$work/escaped.json"
out="$(run check "$work/escaped.json")"
expect_has "held back: a credential assignment" "$out" "I0049P28 an escaped JSON token assignment is held back"
expect_lacks "abc123value" "$out" "I0049P28 an escaped JSON token value is never printed"
out="$(run seen '{\"token\": \"abc123value\"}')"; rc=$?
expect_eq "1" "$rc" "I0049P28 an escaped JSON token in seen is refused"
expect_lacks "abc123value" "$out" "I0049P28 an escaped JSON token is not echoed by seen"

mkdir -p "$work/root3/docs/evidence"
printf 'See docs/evidence/run.log\n' > "$work/log.md"
out="$(run refs "$work/root3" "$work/log.md")"; rc=$?
expect_has "ref not checked: docs/evidence/run.log" "$out" "I0049P29 a path with an unknown extension is named as not checked"
expect_eq "0" "$rc" "I0049P29 a path with an unknown extension is not a failure"

printf 'https://example.org/x|docs/a.md|\n' > "$work/pipe.md"
out="$(run refs "$work/root" "$work/pipe.md")"; rc=$?
expect_has "ref ok: docs/a.md" "$out" "I0049P29 a URL ends at a pipe"
expect_eq "0" "$rc" "I0049P29 a table with a URL and a path exits 0"

out="$(run)"; rc=$?
expect_eq "2" "$rc" "I0049P28 no arguments is bad usage"

echo "$passes passed, $failures failed"
exit $((failures > 0))
