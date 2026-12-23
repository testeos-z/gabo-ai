#!/usr/bin/env bash
# Tests for the skill and profile usage records of wave-record.sh (intent 0040
# S5, task 1172): every run uses a fake HOME and XDG_STATE_HOME under one
# mktemp -d directory.

src="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
script="$src/wave-record.sh"
failures=0
passes=0
unset GABO_WAVE_ID XDG_STATE_HOME
work="$(mktemp -d "${TMPDIR:-/tmp}/gabo-skill-usage-test.XXXXXX")"
export HOME="$work/home"
mkdir -p "$HOME"
export XDG_STATE_HOME="$work/state"

expect_eq() {
  if [[ "$2" == "$1" ]]; then
    echo "ok    $3"
    passes=$((passes + 1))
  else
    echo "FAIL  $3"
    echo "      want: $1"
    echo "      got:  $2"
    failures=$((failures + 1))
  fi
}

run() { sh "$script" "$@" 2>&1; }

echo "# skill and profile usage"
[[ -f "$script" ]] || { echo "FAIL  wave-record.sh is missing"; echo "1 failed"; exit 1; }

# Six waves, in time order. w1 loads gabo-a and gabo-c and uses prof-old;
# w2 loads gabo-b (cost unknown) and uses prof-x; w3 loads gabo-a again;
# w4 uses prof-x; w5 and w6 record no usage.
for i in 1 2 3 4 5 6; do
  run --wave "w$i" stamp wave-started --at "2026-01-0${i}T00:00:00Z" >/dev/null
done
run --wave w1 stamp skill-loaded gabo-a 1.5 --at 2026-01-01T01:00:00Z >/dev/null
run --wave w1 stamp skill-loaded gabo-c 1 --at 2026-01-01T02:00:00Z >/dev/null
run --wave w1 stamp profile-used prof-old --at 2026-01-01T03:00:00Z >/dev/null
run --wave w2 stamp skill-loaded gabo-b unknown --at 2026-01-02T01:00:00Z >/dev/null
run --wave w2 stamp profile-used prof-x --at 2026-01-02T02:00:00Z >/dev/null
run --wave w3 stamp skill-loaded gabo-a 2 --at 2026-01-03T01:00:00Z >/dev/null
run --wave w4 stamp profile-used prof-x --at 2026-01-04T01:00:00Z >/dev/null

out="$(run usage)"
expect_eq "skill gabo-a: loads 2, cost 3.5" "$(grep '^skill gabo-a:' <<<"$out")" "a skill lists its loads and summed cost"
expect_eq "skill gabo-b: loads 1, cost unknown" "$(grep '^skill gabo-b:' <<<"$out")" "a skill with no known cost reads unknown"
expect_eq "skill gabo-c: loads 1, cost 1" "$(grep '^skill gabo-c:' <<<"$out")" "a skill loaded once lists it"
expect_eq "removal candidate: skill gabo-c (not loaded in the last 5 waves)" "$(grep '^removal candidate: skill gabo-c' <<<"$out")" "a skill not loaded in 5 consecutive waves is a removal candidate"
expect_eq "" "$(grep '^removal candidate: skill gabo-a' <<<"$out")" "a skill loaded recently is not a candidate"
expect_eq "profile prof-x: uses 2" "$(grep '^profile prof-x:' <<<"$out")" "a profile lists its uses"
expect_eq "removal candidate: profile prof-old (not used in the last 5 waves)" "$(grep '^removal candidate: profile prof-old' <<<"$out")" "a profile not used in 5 consecutive waves is a retirement candidate"
expect_eq "" "$(grep '^removal candidate: profile prof-x' <<<"$out")" "a profile used recently is not a candidate"

rc=0; run --wave w7 stamp skill-loaded gabo-a abc >/dev/null || rc=$?
expect_eq 2 "$rc" "a skill cost that is neither a number nor unknown is refused"
rc=0; run --wave w7 stamp skill-loaded 'Bad Name' 1 >/dev/null || rc=$?
expect_eq 2 "$rc" "a skill name with spaces is refused"
rc=0; run --wave w7 stamp profile-used >/dev/null || rc=$?
expect_eq 2 "$rc" "a profile stamp needs its name"

echo
echo "$passes passed, $failures failed"
[[ "$failures" -eq 0 ]]
