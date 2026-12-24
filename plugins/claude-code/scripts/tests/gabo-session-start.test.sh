#!/usr/bin/env bash
# Tests for gabo-session-start.sh, the plugin's SessionStart hook (intent 0047
# S31). A fake gabo stands on PATH and records its argv and working directory.
# Run: bash plugins/claude-code/scripts/tests/gabo-session-start.test.sh
set -uo pipefail

script="$(cd "$(dirname "$0")/.." && pwd -P)/gabo-session-start.sh"
bash_bin="$(command -v bash)"
failures=0
work="$(mktemp -d "${TMPDIR:-/tmp}/gabo-plugin-session-test.XXXXXX")"
trap 'rm -rf "$work"' EXIT

expect() {
  if [[ "$2" == "$3" ]]; then
    echo "ok    $1"
  else
    printf 'FAIL  %s\n      want: %q\n      got:  %q\n' "$1" "$3" "$2"
    failures=$((failures + 1))
  fi
}

mkdir -p "$work/bin" "$work/empty" "$work/project/.gabo" "$work/other"
echo 0.30.0 >"$work/project/.gabo/VERSION"
cat >"$work/bin/gabo" <<'GABO'
#!/bin/bash
echo "$PWD $*" >>"$FAKE_GABO_LOG"
[[ -n "${FAKE_GABO_OUT:-}" ]] && printf '%s\n' "$FAKE_GABO_OUT"
exit "${FAKE_GABO_EXIT:-0}"
GABO
chmod +x "$work/bin/gabo"
export FAKE_GABO_LOG="$work/log"

# run <project> <path> [VAR=value...] prints the hook's output and exit.
run() {
  local project="$1" path="$2"
  shift 2
  : >"$FAKE_GABO_LOG"
  (cd "$project" && env -u CLAUDE_PLUGIN_OPTION_CHECKS CLAUDE_PROJECT_DIR="$project" PATH="$path" "$@" "$bash_bin" "$script" </dev/null 2>&1)
  echo "exit $?"
}

note='gabo notice: this project is on gabo 0.30.0 and the installed gabo is 0.32.0; run: gabo init'
json='{"systemMessage":"'"$note"'","hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"'"$note"'"}}'
expect "a notice is shown to the user and the model" "$(run "$work/project" "$work/bin" FAKE_GABO_OUT="$note")" "$json"$'\n'"exit 0"
expect "gabo runs once in the project" "$(cat "$FAKE_GABO_LOG")" "$work/project check --session-start"
expect "equal versions are silent" "$(run "$work/project" "$work/bin")" "exit 0"
expect "a gabo without the mode is silent" "$(run "$work/project" "$work/bin" FAKE_GABO_OUT="unknown flag" FAKE_GABO_EXIT=2)" "exit 0"
expect "any other text is silent" "$(run "$work/project" "$work/bin" FAKE_GABO_OUT="hello")" "exit 0"
expect "no gabo on PATH is silent" "$(run "$work/project" "$work/empty")" "exit 0"
expect "checks off is silent" "$(run "$work/project" "$work/bin" FAKE_GABO_OUT="$note" CLAUDE_PLUGIN_OPTION_CHECKS=false)" "exit 0"
expect "outside a gabo project is silent" "$(run "$work/other" "$work/bin" FAKE_GABO_OUT="$note")" "exit 0"
expect "gabo does not run outside a project" "$(cat "$FAKE_GABO_LOG")" ""

exit $((failures > 0))
