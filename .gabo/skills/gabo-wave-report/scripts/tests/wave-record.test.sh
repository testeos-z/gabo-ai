#!/usr/bin/env bash
# Tests for wave-record.sh (intent 0024 S1, S2): every run uses a fake HOME and
# XDG_STATE_HOME under one mktemp -d directory.

src="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
script="$src/wave-record.sh"
failures=0
passes=0
unset GABO_WAVE_ID XDG_STATE_HOME
work="$(mktemp -d "${TMPDIR:-/tmp}/gabo-wave-record-test.XXXXXX")"
export HOME="$work/home"
mkdir -p "$HOME"
export XDG_STATE_HOME="$work/state"
waves="$XDG_STATE_HOME/gabo/waves"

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

expect_match() {
  if grep -Eq -- "$1" <<<"$2"; then
    echo "ok    $3"
    passes=$((passes + 1))
  else
    echo "FAIL  $3"
    echo "      want match: $1"
    echo "      got: $2"
    failures=$((failures + 1))
  fi
}

run() { sh "$script" "$@" 2>&1; }

echo "# the script"
[[ -f "$script" ]] || { echo "FAIL  wave-record.sh is missing"; echo "1 failed"; exit 1; }
expect_eq "" "$(sh -n "$script" 2>&1)" "sh -n is clean"
if command -v dash >/dev/null 2>&1; then
  expect_eq "" "$(dash -n "$script" 2>&1)" "dash -n is clean"
fi

echo "# stamp"
RFC='[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z'
out="$(run --wave w1 stamp wave-started)"
expect_match "^wave-started $RFC\$" "$out" "stamp prints <event> <time>"
expect_eq "$out" "$(cat "$waves/w1/stamps")" "stamp appends the printed line"
out="$(run --wave w1 stamp session-started coder-a T1)"
expect_match "^session-started coder-a T1 $RFC\$" "$out" "session-started keeps its args"
expect_match "^pr-opened 7 $RFC\$" "$(run --wave w1 stamp pr-opened 7)" "pr-opened"
expect_match "^pr-merged 7 $RFC\$" "$(run --wave w1 stamp pr-merged 7)" "pr-merged"
expect_match "^wave-reported $RFC\$" "$(run --wave w1 stamp wave-reported)" "wave-reported"
expect_eq "5" "$(wc -l <"$waves/w1/stamps" | tr -d ' ')" "one line per stamp"
out="$(GABO_WAVE_ID=w2 sh "$script" stamp wave-started 2>&1)"
expect_match "^wave-started $RFC\$" "$out" "GABO_WAVE_ID gives the wave id"

expect_eq "$out" "$(cat "$waves/w2/stamps")" "GABO_WAVE_ID writes its own folder"

run --wave w1 stamp bogus-event >/dev/null
expect_eq "2" "$?" "an unknown event exits 2"
expect_eq "5" "$(wc -l <"$waves/w1/stamps" | tr -d ' ')" "an unknown event writes nothing"

echo "# stamp incident (intent 0030 S13)"
out="$(run --wave w3 stamp incident T14 838 reviewer)"
expect_match "^incident T14 838 reviewer $RFC\$" "$out" "incident prints <task> <pr> <who> <time>"
expect_eq "$out" "$(cat "$waves/w3/stamps")" "incident appends the printed line"
expect_eq "incident T15 839 assistant 2026-11-14T10:00:00Z" "$(run --wave w3 stamp incident T15 839 assistant --at 2026-11-14T10:00:00Z)" "incident keeps its own --at time"
run --wave w3 stamp incident T14 838 nobody >/dev/null
expect_eq "2" "$?" "incident with an unknown finder exits 2"
run --wave w3 stamp incident T14 PR838 owner >/dev/null
expect_eq "2" "$?" "incident with a non-numeric PR exits 2"
run --wave w3 stamp incident T14 owner >/dev/null
expect_eq "2" "$?" "incident without a PR exits 2"
expect_eq "2" "$(wc -l <"$waves/w3/stamps" | tr -d ' ')" "a refused incident writes nothing"
sh "$script" stamp wave-started >/dev/null 2>&1
expect_eq "2" "$?" "no wave id exits 2"
expect_eq "wave-record: no wave id" "$(sh "$script" stamp wave-started 2>&1)" "no wave id message"

echo "# wave id guard"
before="$(find "$work" | sort)"
for bad in "a/b" ".." "../x" "a b"; do
  run --wave "$bad" stamp wave-started >/dev/null
  expect_eq "2" "$?" "id '$bad' is refused"
done
expect_eq "$before" "$(find "$work" | sort)" "a refused id writes nothing"

echo "# measures"
d="$waves/w3"
mkdir -p "$d"
cat >"$d/stamps" <<'EOS'
wave-started 2026-11-12T10:00:00Z
session-started coder-a T1 2026-11-12T10:01:00Z
session-started coder-b T2 2026-11-12T10:02:00Z
session-started coder-a T3 2026-11-12T10:03:00Z
pr-opened 11 2026-11-12T10:20:00Z
pr-opened 12 2026-11-12T10:25:00Z
pr-merged 11 2026-11-12T10:30:00Z
pr-merged 12 2026-11-12T10:40:00Z
wave-reported 2026-11-12T11:30:05Z
EOS
want="wall time: 5405 s
session-started coder-a: 2
session-started coder-b: 1
pr-opened: 2
pr-merged: 2
slow check: unknown (no reviewer check times recorded for PR #11)
slow check: unknown (no reviewer check times recorded for PR #12)"
m1="$(run --wave w3 measures)"
expect_eq "$want" "$m1" "two coders, two merged PRs"
expect_eq "$m1" "$(run --wave w3 measures)" "the same input twice gives the same output"
case "$m1" in *"~"*) expect_eq "no tilde" "tilde" "no ~ in output" ;; *) expect_eq "ok" "ok" "no ~ in output" ;; esac

d="$waves/w4"
mkdir -p "$d"
printf 'session-started coder-a T1 2026-11-12T10:01:00Z\nwave-reported 2026-11-12T11:00:00Z\n' >"$d/stamps"
expect_match "^wall time: unknown \(no wave-started stamp\)\$" "$(run --wave w4 measures | head -1)" "no wave-started reads unknown"

expect_match "^wall time: unknown \\(no wave-started stamp\\)\$" "$(run --wave w9 measures | head -1)" "a wave with no stamps reads unknown"

echo "# stamp --at"
out="$(run --wave at1 stamp pr-opened 7 --at 2026-11-13T09:00:00Z)"
expect_eq "pr-opened 7 2026-11-13T09:00:00Z" "$out" "--at writes the given time in place of the clock"
expect_eq "pr-opened 7 2026-11-13T09:00:00Z" "$(cat "$waves/at1/stamps")" "--at appends the printed line"
expect_eq "wave-reported 2026-11-13T10:00:00Z" "$(run --wave at1 stamp wave-reported --at 2026-11-13T10:00:00Z)" "--at works on an event with no arguments"
expect_eq "session-started coder-a T1 2026-11-13T08:00:00Z" "$(run --wave at1 stamp session-started coder-a T1 --at 2026-11-13T08:00:00Z)" "--at works on session-started"
before="$(cat "$waves/at1/stamps")"
for bad in not-a-time 2026-11-13 2026-11-13T09:00:00 2026-11-13T09:00:00+01:00 ""; do
  run --wave at1 stamp pr-merged 7 --at "$bad" >/dev/null
  expect_eq "2" "$?" "--at '$bad' exits 2"
  expect_eq "$before" "$(cat "$waves/at1/stamps")" "--at '$bad' leaves the stamps file unchanged"
done
run --wave at1 stamp pr-merged 7 --at >/dev/null
expect_eq "2" "$?" "--at without a value exits 2"
expect_eq "$before" "$(cat "$waves/at1/stamps")" "--at without a value leaves the stamps file unchanged"
run --wave at-new stamp wave-started --at not-a-time >/dev/null
expect_eq "2" "$?" "a refused --at on a new wave exits 2"
expect_eq "no" "$([ -e "$waves/at-new" ] && echo yes || echo no)" "a refused --at on a new wave creates no folder"
expect_match "^pr-merged 9 $RFC\$" "$(run --wave at1 stamp pr-merged 9)" "without --at the clock time is still written"
expect_match "usage: stamp" "$(run --wave at1 stamp pr-opened)" "a missing argument still prints the usage"
run --wave at1 stamp pr-opened >/dev/null
expect_eq "2" "$?" "a missing argument still exits 2"

echo "# measures with out-of-order stamps"
d="$waves/w10"
mkdir -p "$d"
cat >"$d/stamps" <<'EOS'
wave-started 2026-11-12T10:00:00Z
wave-reported 2026-11-12T11:00:00Z
pr-merged 11 2026-11-12T10:30:00Z
wave-reported 2026-11-12T11:30:05Z
pr-opened 11 2026-11-12T10:20:00Z
EOS
expect_eq "wall time: 5405 s" "$(run --wave w10 measures | head -1)" "out of order stamps: first wave-started to the last wave-reported"
d="$waves/w11"
mkdir -p "$d"
cat >"$d/stamps" <<'EOS'
wave-started 2026-11-12T10:00:00Z
wave-reported 2026-11-12T11:00:00Z
wave-reported 2026-11-12T11:30:05Z
EOS
expect_eq "wall time: 5405 s" "$(run --wave w11 measures | head -1)" "two wave-reported lines in order"

echo "# slow checks (intent 0049 S15, D7)"
SA=1111111111111111111111111111111111111111
SB=2222222222222222222222222222222222222222
CHECK='go -C apps/cli test ./...'
ct() { run --wave "$1" stamp check-time "${PROJ:-p/one}" "$2" "$3" "$4" "$5" "$6" "$CHECK" >/dev/null; }
slow_lines() { run --wave "$1" measures | grep '^slow check' || true; }
run --wave sc-bad stamp check-time p/one T1 7 notasha 10 passed "$CHECK" >/dev/null
expect_eq "2" "$?" "check-time with a sha that is not 40 hex exits 2"
run --wave sc-bad stamp check-time p/one T1 7 $SA 10 maybe "$CHECK" >/dev/null
expect_eq "2" "$?" "check-time with a result other than passed or failed exits 2"
run --wave sc-bad stamp check-time p/one T1 7 $SA 1.5 passed "$CHECK" >/dev/null
expect_eq "2" "$?" "check-time with seconds that are not a whole number or unknown exits 2"
run --wave sc-bad stamp check-time "p q" T1 7 $SA 10 passed "$CHECK" >/dev/null
expect_eq "2" "$?" "check-time with a project that is not one word exits 2"
expect_eq "no" "$([ -e "$waves/sc-bad" ] && echo yes || echo no)" "a refused check-time creates no stamps"
expect_eq "2" "$(run --wave sc-bad stamp check-time p/one T1 7 $SA 10 passed >/dev/null; echo $?)" "check-time with no check name exits 2"
ct sl121 T1 7 $SA 121 passed
expect_eq "slow check: $CHECK (T1): 121 s" "$(slow_lines sl121)" "121 seconds gives one line with its check, task and time"
ct sl120 T1 7 $SA 120 passed
expect_eq "" "$(slow_lines sl120)" "120 seconds gives no line"
ct gr6080 T1 7 $SA 60 passed
ct gr6080 T2 8 $SB 80 passed
expect_eq "slow check: $CHECK (T2): 80 s, was 60 s in T1" "$(slow_lines gr6080)" "60 to 80 seconds gives one line with both times"
ct gr1018 T1 7 $SA 10 passed
ct gr1018 T2 8 $SB 18 passed
expect_eq "" "$(slow_lines gr1018)" "10 to 18 seconds gives no line"
ct gr100 T1 7 $SA 100 passed
ct gr100 T2 8 $SB 124 passed
expect_eq "slow check: $CHECK (T2): 124 s" "$(slow_lines gr100)" "100 to 124 seconds is not grown, and over 120 s it is a slow line (TRD 9.2)"
ct failbase T1 7 $SA 60 failed
ct failbase T2 8 $SB 80 passed
expect_eq "" "$(slow_lines failbase)" "a failed check never counts as grown"
ct I0049-20261231T100000Z T1 7 $SA 60 passed
ct I0049-20261231T110000Z T2 8 $SB 80 passed
expect_eq "slow check: $CHECK (T2): 80 s, was 60 s in T1" "$(slow_lines I0049-20261231T110000Z)" "the first reviewed task is found in an earlier wave of the intent"
ct last T1 7 $SA 130 passed
ct last T1 7 $SB 90 passed
expect_eq "" "$(slow_lines last)" "a task reviewed twice uses its last review whose checks all passed"
ct unk T1 7 $SA unknown passed
expect_eq "slow check: unknown (reviewer comment of T1: $CHECK has no readable time)" "$(slow_lines unk)" "a check time that cannot be read gives an unknown line"
PROJ=p/one ct I0003-20261231T100000Z T1 7 $SA 30 passed
PROJ=p/two ct I0003-20261231T110000Z T1 7 $SA 60 passed
PROJ=p/two ct I0003-20261231T120000Z T2 8 $SB 80 passed
expect_eq "slow check: $CHECK (T2): 80 s, was 60 s in T1" "$(slow_lines I0003-20261231T120000Z)" "waves of another project with the same intent number do not set the baseline"
ct I0009-20261231T100000Z T1 7 $SA unknown passed
ct I0009-20261231T110000Z T2 8 $SB 80 passed
expect_eq "slow check: unknown (reviewer comment of T1: $CHECK has no readable time)" "$(slow_lines I0009-20261231T110000Z)" "a baseline with no readable time gives an unknown line, not a silent skip"
mkdir -p "$waves/I0011-20261231T100000Z"
printf 'check-time T1 7 %s 121 passed %s\n' "$SA" "$CHECK" >>"$waves/I0011-20261231T100000Z/stamps"
PROJ=p/one ct I0011-20261231T100000Z T2 8 $SB 121 passed
expect_eq "slow check: unknown (a check-time stamp has no readable format)
slow check: $CHECK (T2): 121 s" "$(slow_lines I0011-20261231T100000Z)" "a stamp in the old format is unknown and does not set the project or a time"
mkdir -p "$waves/I0012-20261231T100000Z"
printf 'check-time T1 7 %s 60 passed %s\n' "$SA" "$CHECK" >>"$waves/I0012-20261231T100000Z/stamps"
PROJ=p/one ct I0012-20261231T110000Z T2 8 $SB 80 passed
expect_eq "slow check: unknown (a check-time stamp has no readable format)" "$(slow_lines I0012-20261231T110000Z)" "an old-format stamp in an earlier wave of the intent is unknown too"

ct rerun T1 7 $SA 130 passed
ct rerun T1 7 $SA 40 failed
expect_eq "slow check: $CHECK (T1): 130 s" "$(slow_lines rerun)" "a second review of the same head that fails does not cancel the last passing review"
ct firstfail T1 7 $SA 60 failed
ct firstfail T2 8 $SB 80 passed
SC=3333333333333333333333333333333333333333
ct firstfail T1 7 $SC 60 passed
expect_eq "slow check: $CHECK (T2): 80 s, was 60 s in T1" "$(slow_lines firstfail)" "the first reviewed task is the baseline even when its first review failed"

echo "# saves keys with an entry label"
run --wave s2 saves add 'gabo/trace/I0001-20261113T101500Z#start' 21 >/dev/null
run --wave s2 saves add 'gabo/trace/I0001-20261113T101500Z#T1' 21 >/dev/null
expect_eq "2" "$(grep -c '^add ' "$waves/s2/saves")" "two labels of one observation id are two entries"
run --wave s2 saves read 'gabo/trace/I0001-20261113T101500Z#T1' >/dev/null
expect_eq "gabo/trace/I0001-20261113T101500Z#start" "$(run --wave s2 saves unverified)" "reading only the later label lists the #start key"
run --wave s2 saves read 'gabo/trace/I0001-20261113T101500Z#start' >/dev/null
expect_eq "none" "$(run --wave s2 saves unverified)" "reading both labels prints none"

echo "# caps"
cproj="$work/capsproj"
mkdir -p "$cproj"
caps() { (cd "$cproj" && sh "$script" caps "$@" 2>&1); }
printf 'wave:\n  max_fix_rounds: 2\n' >"$cproj/gabo.yaml"
for e in claude codex opencode pi other; do
  expect_eq "max_fix_rounds: advisory
spend is not capped by gabo" "$(caps --engine $e)" "max_fix_rounds is advisory on $e"
done
printf 'wave:\n  max_coders: 2\n' >"$cproj/gabo.yaml"
expect_eq "max_coders: enforced by the cycle
spend is not capped by gabo" "$(caps --engine claude)" "max_coders is enforced by the cycle"
printf 'review:\n  x: 1\nwave:\n  max_coders: 2 # c\n  max_coder_turns: 30\n  max_fix_rounds: 1\nother:\n  max_coders: 9\n' >"$cproj/gabo.yaml"
want="max_coders: enforced by the cycle
max_fix_rounds: advisory
max_coder_turns: enforced by the engine
spend is not capped by gabo"
expect_eq "$want" "$(caps --engine claude)" "all keys on claude, other sections ignored"
expect_match "^max_coder_turns: advisory\$" "$(caps --engine codex | grep turns)" "max_coder_turns is advisory on codex"
expect_match "^max_coder_turns: enforced by the engine\$" "$(caps --engine opencode | grep turns)" "max_coder_turns is enforced by the engine on opencode (steps)"
for e in pi other; do
  expect_match "^max_coder_turns: advisory\$" "$(caps --engine $e | grep turns)" "max_coder_turns is advisory on $e"
done
expect_eq "continue or stop" "$(caps --engine claude --paused | tail -1)" "--paused ends with continue or stop"
expect_eq "spend is not capped by gabo" "$(caps --engine claude --paused | tail -2 | head -1)" "spend line precedes the paused line"
printf 'name: x\n' >"$cproj/gabo.yaml"
expect_eq "spend is not capped by gabo" "$(caps --engine claude)" "no wave key prints only the spend line"
rm "$cproj/gabo.yaml"
expect_eq "spend is not capped by gabo" "$(caps --engine claude)" "no gabo.yaml prints only the spend line"
caps >/dev/null
expect_eq "2" "$?" "caps without --engine exits 2"
printf 'wave:\n  max_coders: 2\n' >"$cproj/gabo.yaml"
h1="$(cksum <"$cproj/gabo.yaml")"
caps --engine claude --paused >/dev/null
expect_eq "$h1" "$(cksum <"$cproj/gabo.yaml")" "caps leaves gabo.yaml unchanged"
expect_eq "gabo.yaml" "$(ls "$cproj")" "caps writes nothing in the project dir"

printf 'wave:\n  max_coder_turns: 30\n' >"$cproj/gabo.yaml"
expect_match "^max_coder_turns: advisory\$" "$(caps --engine none)" "caps --engine none prints max_coder_turns: advisory"
rm "$cproj/gabo.yaml"

echo "# saves"
expect_eq "none" "$(run --wave s1 saves unverified)" "no saves prints none"
run --wave s1 saves add k/one 11 >/dev/null
run --wave s1 saves add k/two 12 >/dev/null
run --wave s1 saves add k/three 13 >/dev/null
run --wave s1 saves read k/one >/dev/null
run --wave s1 saves read k/three >/dev/null
expect_eq "k/two" "$(run --wave s1 saves unverified)" "three adds and two reads print the unread key"
run --wave s1 saves add k/two 14 >/dev/null
expect_eq "k/two" "$(run --wave s1 saves unverified)" "a key added twice counts once"
run --wave s1 saves read k/two >/dev/null
expect_eq "none" "$(run --wave s1 saves unverified)" "every key read prints none"
run --wave s1 saves add k/one 15 >/dev/null
expect_eq "none" "$(run --wave s1 saves unverified)" "a re-add of a read key stays read"
out="$(run --wave s1 saves read k/never)"
rc=$?
expect_eq "2" "$rc" "reading a key never added exits 2"
expect_match "never added" "$out" "reading a key never added says so"
run --wave s1 saves add k/onlykey >/dev/null
expect_eq "2" "$?" "add without an observation id exits 2"
run --wave s1 saves bogus >/dev/null
expect_eq "2" "$?" "an unknown saves action exits 2"
run --wave s1 saves add "a b" 1 >/dev/null
expect_eq "2" "$?" "a key with a space is refused"
expect_eq "none" "$(run --wave s1 saves unverified)" "a refused add writes nothing"
expect_eq "" "$(find "$waves/s1" -type f -not -name saves)" "saves writes only its file in the wave folder"

echo "# read-only on gabo.yaml and no stray files"
proj="$work/proj"
mkdir -p "$proj"
printf 'wave:\n  max_coders: 2\n' >"$proj/gabo.yaml"
h1="$(cksum <"$proj/gabo.yaml")"
(cd "$proj" && sh "$script" --wave w5 stamp wave-started >/dev/null && sh "$script" --wave w5 measures >/dev/null)
expect_eq "$h1" "$(cksum <"$proj/gabo.yaml")" "gabo.yaml is unchanged"
expect_eq "gabo.yaml" "$(ls "$proj")" "nothing new in the project dir"
expect_eq "" "$(find "$work" -type f -not -path "$waves/*" -not -path "$proj/*" -not -path "$cproj/*")" "no file outside the wave folders"

echo "# outcome (intent 0028 S16: one trace line per lock record)"
expect_eq "blocked: shell_guard I0028/T4 claude git push --force" \
  "$(run --wave o1 outcome blocked shell_guard I0028/T4 claude git push --force)" "outcome prints a blocked line with the four fields"
expect_eq "warned: test_files I0028/T8 claude edit of a test file" \
  "$(run --wave o1 outcome warned test_files I0028/T8 claude edit of a test file)" "outcome prints a warned line"
expect_eq "asked: human_only_paths I0028/T7 codex write to gabo.yaml; answer: pending" \
  "$(run --wave o1 outcome asked --answer pending human_only_paths I0028/T7 codex write to gabo.yaml)" "outcome prints an asked line with its answer"
expect_eq 'not run: release_gate I0028/T5 pi probe item (a) is not testable' \
  "$(run --wave o1 outcome not-run release_gate I0028/T5 pi probe item \(a\) is not testable)" "outcome prints a not run line"
run --wave o1 outcome asked human_only_paths I0028/T7 codex write >/dev/null
expect_eq "2" "$?" "asked without --answer exits 2"
run --wave o1 outcome blocked --answer pending shell_guard I0028/T4 claude x >/dev/null
expect_eq "2" "$?" "--answer on a blocked line exits 2"
run --wave o1 outcome bogus shell_guard I0028/T4 claude x >/dev/null
expect_eq "2" "$?" "an unknown kind exits 2"
run --wave o1 outcome blocked not_a_lock I0028/T4 claude x >/dev/null
expect_eq "2" "$?" "an unknown lock exits 2"
run --wave o1 outcome blocked shell_guard "I0028 T4" claude x >/dev/null
expect_eq "2" "$?" "a task with a space exits 2"
run --wave o1 outcome blocked shell_guard I0028/T4 claude >/dev/null
expect_eq "2" "$?" "a line without a rule exits 2"
run --wave o1 outcome "not run" shell_guard I0028/T4 claude x >/dev/null
expect_eq "2" "$?" "the quoted kind not run exits 2; the CLI kind is not-run"
expect_eq "" "$(find "$waves/o1" -type f 2>/dev/null)" "outcome writes no file"

echo "# outcomes (the scratch file the hooks append to)"
ofile="$work/outcomes.jsonl"
cat >"$ofile" <<'EOF'
{"outcome":"blocked","lock":"shell_guard","task":"I0028/T4","engine":"claude","rule":"git push --force","note":"the state was ask; mode auto blocks instead of prompting"}
{"outcome":"asked","lock":"human_only_paths","task":"I0028/T7","engine":"codex","rule":"write to \"gabo.yaml\"","answer":"pending"}
{"outcome":"warned","lock":"test_files","task":"I0028/T8","engine":"opencode","rule":"edit of a test file"}
{"outcome":"warned","lock":"shell_guard","task":"I0028/T9","engine":"claude","rule":"grep 'a\\b' \\ x"}
EOF
expect_eq "blocked: shell_guard I0028/T4 claude git push --force; note: the state was ask; mode auto blocks instead of prompting
asked: human_only_paths I0028/T7 codex write to \"gabo.yaml\"; answer: pending
warned: test_files I0028/T8 opencode edit of a test file
warned: shell_guard I0028/T9 claude grep 'a\b' \ x" "$(run --wave o1 outcomes "$ofile")" "outcomes prints one line per record, in file order, unescaping quotes"
expect_eq "" "$(run --wave o1 outcomes "$work/absent.jsonl")" "a missing file prints nothing"
sh "$script" --wave o1 outcomes "$work/absent.jsonl" >/dev/null 2>&1
expect_eq "0" "$?" "a missing file exits 0"
printf 'not a record\n' >"$work/bad.jsonl"
run --wave o1 outcomes "$work/bad.jsonl" >/dev/null
expect_eq "1" "$?" "an unreadable record exits 1"
run --wave o1 outcomes >/dev/null
expect_eq "2" "$?" "outcomes without a file exits 2"
expect_eq "" "$(find "$waves/o1" -type f 2>/dev/null)" "outcomes writes no file"

echo "# missing check times (intent 0049 S15)"
mc=missing-check
run --wave $mc stamp pr-opened 7 >/dev/null
expect_eq "slow check: unknown (no reviewer check times recorded for PR #7)" "$(slow_lines $mc)" "a PR of the wave with no check time gives an unknown line"
run --wave mc-none stamp wave-started >/dev/null
expect_eq "" "$(slow_lines mc-none)" "a wave with no pull request prints no unknown line"
run --wave mc-some stamp pr-opened 8 >/dev/null
run --wave mc-some stamp pr-merged 8 >/dev/null
ct mc-some T1 8 $SA 30 passed
expect_eq "" "$(slow_lines mc-some)" "a PR with a check time gives no unknown line"
run --wave mc-two stamp pr-opened 9 >/dev/null
run --wave mc-two stamp pr-opened 10 >/dev/null
ct mc-two T1 9 $SA 30 passed
expect_eq "slow check: unknown (no reviewer check times recorded for PR #10)" "$(slow_lines mc-two)" "only the PR with no check time is named"
echo "# a later review of the same head is recorded (intent 0049 S15)"
ct redo T1 7 $SA 60 failed
ct redo T1 7 $SA 130 passed
expect_eq "slow check: $CHECK (T1): 130 s" "$(slow_lines redo)" "a passing review of the same head after a failed one is recorded"
CHECK_B='go vet ./...'
run --wave redo2 stamp check-time p/one T1 7 $SA 150 passed "$CHECK" >/dev/null
run --wave redo2 stamp check-time p/one T1 7 $SA 5 failed "$CHECK_B" >/dev/null
run --wave redo2 stamp check-time p/one T1 7 $SA 150 passed "$CHECK" >/dev/null
run --wave redo2 stamp check-time p/one T1 7 $SA 6 passed "$CHECK_B" >/dev/null
expect_eq "slow check: $CHECK (T1): 150 s" "$(slow_lines redo2)" "a later review of the same head whose rows repeat an earlier row is kept whole"

echo "# final run and code reads (intent 0048 S16, I0048V19)"
FI=0048-test-document-for-each-intent
FA=3333333333333333333333333333333333333333
FB=4444444444444444444444444444444444444444
FC=5555555555555555555555555555555555555555
expect_eq "$(printf '%s\n' "final run: unknown (no final run recorded)" "final run rows: unknown (no final run recorded)" "final run time: unknown (no final run recorded)" "final run cost: unknown (no final run recorded)" "code reads: unknown (no code read recorded)")" "$(run --wave fr-none final-run)" "I0048V19: a wave with nothing recorded prints each value as unknown"
run --wave fr1 stamp final-run-started $FI $FA --at 2027-01-01T10:00:00Z >/dev/null
run --wave fr1 stamp final-run-row V1 S1 pass $FA --at 2027-01-01T10:01:00Z >/dev/null
run --wave fr1 stamp final-run-row V2 S2 fail $FA --at 2027-01-01T10:02:00Z >/dev/null
run --wave fr1 stamp final-run-row V3 S2 not-run $FA "no token" --at 2027-01-01T10:02:30Z >/dev/null
run --wave fr1 stamp final-run-finished --at 2027-01-01T10:05:00Z >/dev/null
run --wave fr1 stamp final-run-cost 0.42 --at 2027-01-01T10:05:01Z >/dev/null
run --wave fr1 stamp code-read 7 $FA pass --at 2027-01-01T10:03:00Z >/dev/null
run --wave fr1 stamp code-read 7 $FB fail --at 2027-01-01T10:04:00Z >/dev/null
run --wave fr1 stamp code-read 8 $FC pass --at 2027-01-01T10:04:30Z >/dev/null
expect_eq "$(printf '%s\n' "final run: intent $FI, build $FA" "final run row V1 S1: pass, commit $FA" "final run row V2 S2: fail, commit $FA" "final run row V3 S2: not run: no token, commit $FA" "final run time: 300 s" "final run cost: 0.42" "code reads: 3, re-reads: 1")" "$(run --wave fr1 final-run)" "I0048V19: the rows, time, cost and code reads print as recorded"
run --wave fr1 stamp final-run-row V2 S2 pass $FB --at 2027-01-01T10:06:00Z >/dev/null
expect_match "^final run row V2 S2: pass, commit $FB\$" "$(run --wave fr1 final-run)" "I0048V19: a row run again prints its latest result and commit"
run --wave fr2 stamp final-run-started $FI $FA --at 2027-01-01T11:00:00Z >/dev/null
expect_eq "final run time: unknown (no final-run-finished stamp)" "$(run --wave fr2 final-run | grep '^final run time')" "I0048V19: a final run with no finish stamp prints its time as unknown"
expect_eq "final run rows: unknown (no row recorded)" "$(run --wave fr2 final-run | grep '^final run rows')" "I0048V19: a final run with no row prints its rows as unknown"
expect_eq "final run cost: unknown (no cost recorded)" "$(run --wave fr2 final-run | grep '^final run cost')" "I0048V19: a final run with no cost prints the cost as unknown"
expect_eq "code reads: unknown (no code read recorded)" "$(run --wave fr2 final-run | grep '^code reads')" "I0048V19: no code read recorded prints the code reads as unknown"
run --wave fr4 stamp final-run-started $FI $FA --at 2027-01-01T12:00:00Z >/dev/null
run --wave fr4 stamp final-run-row V1 S1 pass $FA --at 2027-01-01T12:01:00Z >/dev/null
run --wave fr4 stamp final-run-row V2 S2 fail $FA --at 2027-01-01T12:02:00Z >/dev/null
run --wave fr4 stamp final-run-started $FI $FB --at 2027-01-01T12:10:00Z >/dev/null
run --wave fr4 stamp final-run-row V2 S2 pass $FB --at 2027-01-01T12:10:30Z >/dev/null
run --wave fr4 stamp final-run-finished --at 2027-01-01T12:11:00Z >/dev/null
expect_eq "$(printf '%s\n' "final run: intent $FI, build $FB" "final run row V1 S1: pass, commit $FA" "final run row V2 S2: pass, commit $FB" "final run time: 60 s" "final run cost: unknown (no cost recorded)" "code reads: unknown (no code read recorded)")" "$(run --wave fr4 final-run)" "I0048V19: a new run keeps the other rows with their commit and shows the latest build and time"
run --wave fr5 stamp final-run-started $FI $FA >/dev/null
run --wave fr5 stamp final-run-row V32 S10.1,S16.1 pass $FA >/dev/null
expect_match "^final run row V32 S10.1,S16.1: pass, commit $FA\$" "$(run --wave fr5 final-run)" "I0048V19: a row of several requirements is one comma-separated word"
run --wave fr6 stamp final-run-started $FI $FA >/dev/null
run --wave fr6 stamp final-run-row V3 S2 not-run $FA "needs a token" >/dev/null
expect_match "^final run row V3 S2: not run: needs a token, commit $FA\$" "$(run --wave fr6 final-run)" "I0048V19: a not-run row prints its reason"
run --wave fr7 stamp code-read 7 $FA pass >/dev/null
run --wave fr7 stamp code-read 7 $FB not-run >/dev/null
expect_eq "code reads: 1, re-reads: 0" "$(run --wave fr7 final-run | grep '^code reads')" "I0048V19: a code read that did not run is not counted"
run --wave fr8 stamp code-read 7 $FA not-run >/dev/null
expect_eq "code reads: 0, re-reads: 0" "$(run --wave fr8 final-run | grep '^code reads')" "I0048V19: only code reads that did not run print zero reads"
run --wave fr-bad stamp final-run-row V1 S1 not-run $FA >/dev/null
expect_eq "2" "$?" "I0048V19: not-run without a reason exits 2"
run --wave fr-bad stamp final-run-row V1 "S1, S2" pass $FA >/dev/null
expect_eq "2" "$?" "I0048V19: requirements separated by a space exit 2"
run --wave fr-bad stamp final-run-started $FI 12345 >/dev/null
expect_eq "2" "$?" "I0048V19: final-run-started with a sha that is not 40 hex exits 2"
run --wave fr-bad stamp final-run-row V1 S1 maybe $FA >/dev/null
expect_eq "2" "$?" "I0048V19: final-run-row with a result other than pass, fail or not-run exits 2"
run --wave fr-bad stamp final-run-cost -3 >/dev/null
expect_eq "2" "$?" "I0048V19: final-run-cost that is not a number or unknown exits 2"
run --wave fr-bad stamp code-read x $FA pass >/dev/null
expect_eq "2" "$?" "I0048V19: code-read with a pull request that is not a number exits 2"
expect_eq "no" "$([ -e "$waves/fr-bad" ] && echo yes || echo no)" "I0048V19: a refused final run stamp creates no stamps"

run --wave fr9 stamp final-run-started $FI $FA >/dev/null
fr9n=$(wc -l < "$waves/fr9/stamps" | tr -d ' ')
run --wave fr9 stamp final-run-row V1 S1 not-run $FA "$(printf 'a\nb')" >/dev/null
expect_eq "2" "$?" "I0048V19: a reason with a line break exits 2"
run --wave fr9 stamp final-run-row V1 S1 not-run $FA "   " >/dev/null
expect_eq "2" "$?" "I0048V19: a reason of spaces only exits 2"
run --wave fr9 stamp final-run-row V1 S1 pass $FA "   " >/dev/null
expect_eq "2" "$?" "I0048V19: a reason of spaces only exits 2 on a pass row"
expect_eq "$fr9n" "$(wc -l < "$waves/fr9/stamps" | tr -d ' ')" "I0048V19: a refused reason writes no stamp"
run --wave fr10 stamp final-run-row V1 S1 pass $FA >/dev/null
expect_eq "2" "$?" "I0048V19: a row with no final run started exits 2"
run --wave fr10 stamp final-run-finished >/dev/null
expect_eq "2" "$?" "I0048V19: a finish with no final run started exits 2"
run --wave fr10 stamp final-run-cost 1 >/dev/null
expect_eq "2" "$?" "I0048V19: a cost with no final run started exits 2"
expect_eq "no" "$([ -e "$waves/fr10" ] && echo yes || echo no)" "I0048V19: a refused row, finish or cost creates no stamps"
expect_eq "1" "$(run --wave fr10 stamp bogus | grep -cF 'final-run-row <row id> <S#,...> <pass|fail|not-run> <commit sha> [<reason>]')" "I0048V19: the help text shows <S#,...> and [<reason>]"

echo
echo "$passes passed, $failures failed"
if ((failures)); then
  echo "kept $work for inspection"
  exit 1
fi
rm -rf -- "$work"
echo "all tests passed"
