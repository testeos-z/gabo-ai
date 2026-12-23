#!/usr/bin/env bash
# publish-0.30.0.test.sh: offline tests of scripts/release/publish-0.30.0.sh (I0037 T14, S17, S18, S20).
# The script must only print. Stub gh and npm and a git wrapper log every call to CALL_LOG;
# the Pi change detection runs over fixture repositories with an apps/cli/v0.10.0 tag.
# usage: bash scripts/release/tests/publish-0.30.0.test.sh
set -u

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
script="$root/scripts/release/publish-0.30.0.sh"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

fails=0
pass() { echo "ok   $1"; }
fail() { echo "FAIL $1: $2"; fails=$((fails + 1)); }

[ -f "$script" ] || { fail "script exists" "missing: $script"; exit 1; }

real_git=$(command -v git)
bin="$work/bin"
mkdir -p "$bin"
printf '#!/bin/sh\necho "gh $*" >> "$CALL_LOG"\nexit 0\n' > "$bin/gh"
printf '#!/bin/sh\necho "npm $*" >> "$CALL_LOG"\nexit 0\n' > "$bin/npm"
printf '#!/bin/sh\necho "git $*" >> "$CALL_LOG"\nexec %s "$@"\n' "$real_git" > "$bin/git"
chmod +x "$bin/gh" "$bin/npm" "$bin/git"

# mkrepo <dir>: a repository with packages/pi at 0.6.0 and the tag apps/cli/v0.10.0
mkrepo() {
  mkdir -p "$1/packages/pi"
  "$real_git" -C "$1" init -q
  "$real_git" -C "$1" config user.email test@example.invalid
  "$real_git" -C "$1" config user.name test
  echo '{"name":"@gabo-ai/pi","version":"0.6.0"}' > "$1/packages/pi/package.json"
  echo "docs" > "$1/README.md"
  "$real_git" -C "$1" add -A
  "$real_git" -C "$1" -c commit.gpgsign=false commit -qm "chore: base"
  "$real_git" -C "$1" tag apps/cli/v0.10.0
}

repo_changed="$work/changed"
mkrepo "$repo_changed"
echo "export const v = 2" > "$repo_changed/packages/pi/index.js"
"$real_git" -C "$repo_changed" add -A
"$real_git" -C "$repo_changed" -c commit.gpgsign=false commit -qm "feat(pi): change"

repo_same="$work/same"
mkrepo "$repo_same"
echo "more docs" >> "$repo_same/README.md"
"$real_git" -C "$repo_same" add -A
"$real_git" -C "$repo_same" -c commit.gpgsign=false commit -qm "docs: readme"

repo_notag="$work/notag"
mkdir -p "$repo_notag"
"$real_git" -C "$repo_notag" init -q
"$real_git" -C "$repo_notag" config user.email test@example.invalid
"$real_git" -C "$repo_notag" config user.name test
echo "x" > "$repo_notag/README.md"
"$real_git" -C "$repo_notag" add -A
"$real_git" -C "$repo_notag" -c commit.gpgsign=false commit -qm "chore: base"

# run_script <repo> <call log> <output>
run_script() {
  : > "$2"
  CALL_LOG="$2" REPO_ROOT="$1" PATH="$bin:$PATH" bash "$script" > "$3" 2>&1
}

# in_order <file> <marker file>: each marker line appears once in the output, in the given order
in_order() {
  prev=0
  while IFS= read -r m; do
    n=$(grep -n -F -- "$m" "$1" | head -n 1 | cut -d: -f1)
    if [ -z "$n" ] || [ "$n" -le "$prev" ]; then echo "missing or out of order: $m"; return 1; fi
    prev=$n
  done < "$2"
  return 0
}

# only_reads <call log>: the stubs logged no gh or npm call and every git call is read-only
only_reads() {
  bad=$(grep -vE '^git (-C [^ ]+ )?(diff|rev-parse) ' "$1" | grep -v '^$')
  [ -z "$bad" ]
}

common_markers() {
  printf '%s\n' "1. Delete the five stale rulesets" "2. Open the release PR" "3. Merge that PR" "4. Check the binaries"
  printf '%s\n' "$1"
  printf '%s\n' "6. Repository metadata" "7. Social preview" "8. Star check"
}

# changed Pi package (S17): publish printed, npm publish named, ordered steps
out_c="$work/out.changed"; log_c="$work/log.changed"
run_script "$repo_changed" "$log_c" "$out_c"; rc=$?
if [ "$rc" -eq 0 ]; then pass "changed fixture exits 0"; else fail "changed fixture exits 0" "exit $rc: $(tail -n 2 "$out_c")"; fi

common_markers "5. @gabo-ai/pi (S17): changed: publish" > "$work/m.changed"
if msg=$(in_order "$out_c" "$work/m.changed"); then pass "changed: ordered owner steps"; else fail "changed: ordered owner steps" "$msg"; fi

stale_ok=1
for n in gabo-protect-0034-per-user-configuration-layers gabo-protect-0035-per-engine-role-models gabo-protect-0038-harness-parity-for-the-full-tier-engines gabo-protect-0040-profile-workers-human-like-review-and-measured-skills gabo-protect-0041-profile-workers-human-like-review-and-measured-skills-follow-up; do grep -q "$n" "$out_c" || stale_ok=0; done
if [ "$stale_ok" = 1 ] && grep -q 'gh api repos/testeos-z/gabo-ai/rulesets --jq' "$out_c"; then
  pass "changed: all five stale rulesets named with a read-back"
else
  fail "changed: all five stale rulesets named with a read-back" "missing ruleset names or read-back"
fi
if grep -q -- '--base main --head dev' "$out_c" && grep -q 'git tag -a apps/cli/v0.30.0' "$out_c"; then
  pass "changed: PR dev to main and tag printed"
else
  fail "changed: PR dev to main and tag printed" "missing PR or tag command"
fi
if grep -q 'npm publish --access public' "$out_c"; then pass "changed: npm publish printed"; else fail "changed: npm publish printed" "no npm publish line"; fi

# unchanged Pi package (S17): skip, no npm command
out_u="$work/out.same"; log_u="$work/log.same"
run_script "$repo_same" "$log_u" "$out_u"; rc=$?
if [ "$rc" -eq 0 ]; then pass "unchanged fixture exits 0"; else fail "unchanged fixture exits 0" "exit $rc: $(tail -n 2 "$out_u")"; fi
common_markers "5. @gabo-ai/pi (S17): unchanged: skip" > "$work/m.same"
if msg=$(in_order "$out_u" "$work/m.same"); then pass "unchanged: ordered owner steps"; else fail "unchanged: ordered owner steps" "$msg"; fi
if grep -v 'packages/opencode' "$out_u" | grep -q 'npm publish'; then fail "unchanged: no npm command" "npm publish printed"; else pass "unchanged: no npm command"; fi
# S13: the package goes out through its workflow on opencode/pkg-up, before the tag (3a before 3b)
printf '%s\n' "3. Merge that PR" "3a. @gabo-ai/opencode 0.30.0 (S13)" "3b. Tag" "4. Check the binaries" > "$work/m.opencode"
if msg=$(in_order "$out_c" "$work/m.opencode"); then pass "opencode package steps run before the tag"; else fail "opencode package steps run before the tag" "$msg"; fi
if grep -q 'opencode/pkg-up' "$out_c" && grep -q 'publish-opencode.yml' "$out_c" && grep -q 'npm view @gabo-ai/opencode@0.30.0' "$out_c" && grep -q 'opencode plugin add @gabo-ai/opencode@0.30.0' "$out_c"; then pass "opencode package owner steps named"; else fail "opencode package owner steps named" "missing workflow, npm view or install check"; fi
if grep -q 'packages/opencode && npm publish' "$out_c" "$out_u"; then fail "opencode package is not published by npm publish" "npm publish line for packages/opencode printed"; else pass "opencode package is not published by npm publish"; fi

# S20: no remote write, on either fixture
if only_reads "$log_c" && only_reads "$log_u"; then
  pass "no gh, npm or write git call on either fixture"
else
  fail "no remote write" "logged calls: $(grep -vE '^git (-C [^ ]+ )?(diff|rev-parse) ' "$log_c" "$log_u" | head -n 3)"
fi

# S17: a missing 0.6.0 tag stops the script with a message
out_n="$work/out.notag"; log_n="$work/log.notag"
run_script "$repo_notag" "$log_n" "$out_n"; rc=$?
if [ "$rc" -ne 0 ] && grep -q 'not found' "$out_n" && only_reads "$log_n"; then
  pass "missing 0.6.0 tag: refused with a message"
else
  fail "missing 0.6.0 tag: refused with a message" "exit $rc: $(tail -n 2 "$out_n")"
fi

[ "$fails" -eq 0 ]
