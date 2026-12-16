#!/usr/bin/env bash
# gabo-outcome-stop.sh: the gabo plugin's SubagentStop hook in Claude Code (intent 0040
# S27 point 4, intent 0041 S7). A thin layer: it pipes the hook input, unchanged, to
# gabo outcome stop, which decides. A gabo coder whose final report carries no valid
# outcome object is blocked (exit 2, gabo's reason on stderr). Every other stop goes
# through (exit 0). A stop the check could not run is never a silent pass: one line on
# stderr starts with "gabo-outcome-stop: not run:" and names the reason. This script
# writes nothing else.
#
#   gabo missing on PATH                 -> exit 0, "not run: gabo is not on PATH"
#   gabo exit 0                          -> exit 0, silent
#   gabo exit 2                          -> exit 2, gabo's reason on stderr
#   gabo any other exit (1, 3, ...)      -> exit 0, "not run: gabo outcome stop exited <n>"
#                                           (an older gabo has no outcome stop)

input="$(cat)"
if ! command -v gabo >/dev/null 2>&1; then
  echo "gabo-outcome-stop: not run: gabo is not on PATH; the coder outcome is not checked at this stop" >&2
  exit 0
fi
reason="$(printf '%s' "$input" | gabo outcome stop 2>&1 >/dev/null)"
code=$?
case "$code" in
  0)
    exit 0
    ;;
  2)
    if [ -n "$reason" ]; then
      printf '%s\n' "$reason" >&2
    fi
    exit 2
    ;;
  *)
    first="$(printf '%s\n' "$reason" | head -n 1)"
    echo "gabo-outcome-stop: not run: gabo outcome stop exited $code${first:+: $first}; the coder outcome is not checked at this stop" >&2
    exit 0
    ;;
esac
