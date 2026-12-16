#!/usr/bin/env bash
# Tests for gabo-outcome-stop.sh, the plugin's SubagentStop hook (intent 0040 S27
# point 4). A fake gabo records its stdin and exits FAKE_GABO_EXIT; the hook's
# exit code is what the case checks. Run: bash plugins/claude-code/scripts/tests/gabo-outcome-stop.test.sh
set -uo pipefail

script="$(cd "$(dirname "$0")/.." && pwd -P)/gabo-outcome-stop.sh"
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

# run <name> <input> [env...]: sets code, err, stdin and calls for one case.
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

run block "$input" FAKE_GABO_EXIT=2 FAKE_GABO_ERR="gabo: no outcome object"
expect "a block of gabo exits 2 so the stop is refused" "$code" "2"
expect "the reason reaches stderr for the agent" "$err" "gabo: no outcome object"

run other_exit "$input" FAKE_GABO_EXIT=3
expect "any other gabo exit lets the stop through" "$code" "0"

run usage_error "$input" FAKE_GABO_EXIT=1 FAKE_GABO_ERR="Error: unknown command \"stop\""
expect "an older gabo without outcome stop (exit 1) never blocks a coder" "$code" "0"

nogabo="$work/nogabo"
mkdir -p "$nogabo"
printf '%s' "$input" | env -i HOME="$work" PATH="$nogabo:/usr/bin:/bin" "$bash_bin" "$script" >/dev/null 2>"$work/nogabo.err"
code=$?
expect "without gabo on PATH the stop goes on" "$code" "0"
expect "without gabo on PATH one warning names the skipped check" "$(grep -c 'not on PATH' "$work/nogabo.err")" "1"

echo
echo "$passes passed, $failures failed"
[[ $failures -eq 0 ]]
