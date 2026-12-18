#!/usr/bin/env bash
# Tests for gabo-outcome-stop.sh, the plugin's SubagentStop hook (intent 0040 S27
# point 4, intent 0041 S7). Fake-gabo cases check what the hook does with gabo's exit
# code: block, pass, or one "not run:" line. Real-gabo cases build gabo from this
# worktree and run the hook on fixture transcripts. Run:
#   bash plugins/claude-code/scripts/tests/gabo-outcome-stop.test.sh
set -uo pipefail

tests_dir="$(cd "$(dirname "$0")" && pwd -P)"
script="$(cd "$tests_dir/.." && pwd -P)/gabo-outcome-stop.sh"
repo="$(cd "$tests_dir/../../../.." && pwd -P)"
fixtures="$tests_dir/fixtures"
bash_bin="$(command -v bash)"
failures=0
passes=0
work="$(mktemp -d "${TMPDIR:-/tmp}/gabo-outcome-stop-test.XXXXXX")"
trap 'rm -rf "$work"' EXIT

fakebin="$work/bin"
mkdir -p "$fakebin"
cat >"$fakebin/gabo" <<'GABO'
#!/usr/bin/env bash
cat >"$FAKE_GABO_STDIN"
echo "$*" >>"$FAKE_GABO_LOG"
[[ -n "${FAKE_GABO_ERR:-}" ]] && echo "$FAKE_GABO_ERR" >&2
[[ -n "${FAKE_GABO_SLEEP:-}" ]] && sleep "$FAKE_GABO_SLEEP"
exit "${FAKE_GABO_EXIT:-0}"
GABO
chmod +x "$fakebin/gabo"

expect() {
  if [[ "$2" == "$3" ]]; then
    echo "ok    $1"
    passes=$((passes + 1))
  else
    echo "FAIL  $1"
    echo "      want: $(printf '%q' "$3")"
    echo "      got:  $(printf '%q' "$2")"
    failures=$((failures + 1))
  fi
}

# run <name> <input> [env...]: sets code, err, stdin and calls for one fake-gabo case.
run() {
  local name="$1" input="$2"
  shift 2
  local dir="$work/$name"
  mkdir -p "$dir"
  : >"$dir/log"
  printf '%s' "$input" | env -i HOME="$work" PATH="$fakebin:/usr/bin:/bin" \
    FAKE_GABO_STDIN="$dir/stdin" FAKE_GABO_LOG="$dir/log" "$@" \
    "$bash_bin" "$script" >/dev/null 2>"$dir/err"
  code=$?
  err=$(cat "$dir/err")
  stdin=$(cat "$dir/stdin" 2>/dev/null)
  calls=$(cat "$dir/log")
}

input='{"hook_event_name":"SubagentStop","agent_type":"gabo-coder","stop_hook_active":false,"last_assistant_message":"done"}'

run pass "$input" FAKE_GABO_EXIT=0
expect "a stop gabo lets through exits 0" "$code" "0"
expect "the hook input reaches gabo outcome stop on stdin" "$stdin" "$input"
expect "gabo is called as outcome stop" "$calls" "outcome stop"
expect "a stop that gabo passes prints nothing" "$err" ""

run block "$input" FAKE_GABO_EXIT=2 FAKE_GABO_ERR="gabo: no outcome object"
expect "a block of gabo exits 2 so the stop is refused" "$code" "2"
expect "the reason reaches stderr for the agent" "$err" "gabo: no outcome object"

run other_exit "$input" FAKE_GABO_EXIT=3
expect "any other gabo exit lets the stop through" "$code" "0"
expect "any other gabo exit is reported as not run" "$(grep -c '^gabo-outcome-stop: not run: gabo outcome stop exited 3' "$work/other_exit/err")" "1"

run usage_error "$input" FAKE_GABO_EXIT=1 FAKE_GABO_ERR="Error: unknown command \"stop\""
expect "an older gabo without outcome stop (exit 1) never blocks a coder" "$code" "0"
expect "an older gabo without outcome stop is reported as not run with its reason" "$(grep -c '^gabo-outcome-stop: not run: gabo outcome stop exited 1: Error: unknown command' "$work/usage_error/err")" "1"

run panic_exit "$input" FAKE_GABO_EXIT=1 FAKE_GABO_ERR="gabo: internal error: runtime error"
expect "a recovered panic in gabo (exit 1) is not a block" "$code" "0"
expect "a recovered panic in gabo (exit 1) is reported as not run" "$(grep -c '^gabo-outcome-stop: not run: gabo outcome stop exited 1: gabo: internal error' "$work/panic_exit/err")" "1"

run fatal_exit2 "$input" FAKE_GABO_EXIT=2 FAKE_GABO_ERR="panic: runtime error: index out of range"
expect "an exit 2 without a gabo block reason is not a block" "$code" "0"
expect "an exit 2 without a gabo block reason is reported as not run" "$(grep -c '^gabo-outcome-stop: not run: gabo outcome stop exited 2 without a block reason: panic: runtime error' "$work/fatal_exit2/err")" "1"

run timeout "$input" GABO_OUTCOME_STOP_TIMEOUT=1 FAKE_GABO_SLEEP=3
expect "a gabo that overruns the timeout does not block" "$code" "0"
expect "a gabo that overruns the timeout is reported as not run" "$(grep -c '^gabo-outcome-stop: not run: gabo outcome stop timed out after 1s' "$work/timeout/err")" "1"

run notice "$input" FAKE_GABO_EXIT=0 FAKE_GABO_ERR="gabo: second stop, outcome still invalid"
expect "a notice from gabo on a passing stop reaches stderr" "$err" "gabo: second stop, outcome still invalid"

nogabo="$work/nogabo"
mkdir -p "$nogabo"
printf '%s' "$input" | env -i HOME="$work" PATH="$nogabo:/usr/bin:/bin" "$bash_bin" "$script" >/dev/null 2>"$work/nogabo.err"
code=$?
expect "without gabo on PATH the stop goes on" "$code" "0"
expect "without gabo on PATH one not-run line names the skipped check" "$(grep -c '^gabo-outcome-stop: not run: gabo is not on PATH' "$work/nogabo.err")" "1"

# Real gabo: the fixture transcripts (0041 S7 a and b). The worker fixture pins
# the code worker (intent 0041 S9): its stop is checked like the coder's.
realbin="$work/realbin"
mkdir -p "$realbin"
if go -C "$repo/apps/cli" build -o "$realbin/gabo" ./cmd/gabo >"$work/build.log" 2>&1; then
  real_run() {
    local name="$1" fixture="$2" dir="$work/real-$1"
    mkdir -p "$dir"
    env -i HOME="$work" PATH="$realbin:/usr/bin:/bin" "$bash_bin" "$script" <"$fixtures/$fixture" >/dev/null 2>"$dir/err"
    code=$?
    err=$(cat "$dir/err")
  }
  real_run no-outcome stop-no-outcome.json
  expect "real gabo: a coder report without an outcome is refused (exit 2)" "$code" "2"
  expect "real gabo: the missing-object reason reaches stderr" "$(grep -c 'no outcome object in the final report' <<<"$err")" "1"
  real_run worker-no-outcome stop-worker-no-outcome.json
  expect "real gabo: a code worker report without an outcome is refused (exit 2)" "$code" "2"
  expect "real gabo: the worker missing-object reason reaches stderr" "$(grep -c 'no outcome object in the final report' <<<"$err")" "1"
  real_run json-only stop-json-only.json
  expect "real gabo: a coder report with only a json outcome is refused (exit 2)" "$code" "2"
  real_run valid-toon stop-valid-toon.json
  expect "real gabo: a valid toon outcome passes (exit 0)" "$code" "0"
  expect "real gabo: a valid toon outcome prints nothing" "$err" ""
else
  failures=$((failures + 1))
  echo "FAIL  build gabo from this worktree (log: $work/build.log)"
  cat "$work/build.log"
fi

echo
echo "$passes passed, $failures failed"
[[ $failures -eq 0 ]]
