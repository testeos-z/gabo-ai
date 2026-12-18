#!/usr/bin/env bash
# gabo-outcome-stop.sh: the gabo plugin's SubagentStop hook in Claude Code (intent 0040
# S27 point 4, intent 0041 S7). A thin layer: it pipes the hook input, unchanged, to
# gabo outcome stop, which decides. A gabo coder whose final report carries no valid
# outcome object is blocked (exit 2, gabo's reason on stderr). Every other stop goes
# through (exit 0), with gabo's notice on stderr when it has one. A stop the check could
# not run is never a silent pass: one line on stderr starts with "gabo-outcome-stop:
# not run:" and names the reason. This script writes nothing else.
#
# A block is only gabo's own refusal: its reason starts with "gabo: ". A crash of gabo
# (a Go panic exits 2 too) is not a block. GABO_OUTCOME_STOP_TIMEOUT (seconds, default
# 30) bounds the call when timeout(1) is on PATH.
#
#   gabo missing on PATH                 -> exit 0, "not run: gabo is not on PATH"
#   gabo exit 0                          -> exit 0, gabo's notice on stderr if any
#   gabo exit 2 with a "gabo: " reason   -> exit 2, gabo's reason on stderr
#   gabo exit 2 without one              -> exit 0, "not run: ... exited 2 without a block reason"
#   gabo overruns the timeout (124)      -> exit 0, "not run: ... timed out after <n>s"
#   gabo any other exit (1, 3, ...)      -> exit 0, "not run: gabo outcome stop exited <n>"
#                                           (an older gabo has no outcome stop)

input="$(cat)"
if ! command -v gabo >/dev/null 2>&1; then
  echo "gabo-outcome-stop: not run: gabo is not on PATH; the coder outcome is not checked at this stop" >&2
  exit 0
fi
limit="${GABO_OUTCOME_STOP_TIMEOUT:-30}"
gabo_cmd=(gabo outcome stop)
if command -v timeout >/dev/null 2>&1; then
  gabo_cmd=(timeout "$limit" "${gabo_cmd[@]}")
fi
reason="$(printf '%s' "$input" | "${gabo_cmd[@]}" 2>&1 >/dev/null)"
code=$?
case "$code" in
  0)
    if [ -n "$reason" ]; then
      printf '%s\n' "$reason" >&2
    fi
    exit 0
    ;;
  2)
    first="$(printf '%s\n' "$reason" | head -n 1)"
    if [[ "$first" == "gabo: "* ]]; then
      printf '%s\n' "$reason" >&2
      exit 2
    fi
    echo "gabo-outcome-stop: not run: gabo outcome stop exited 2 without a block reason${first:+: $first}; the coder outcome is not checked at this stop" >&2
    exit 0
    ;;
  124)
    echo "gabo-outcome-stop: not run: gabo outcome stop timed out after ${limit}s; the coder outcome is not checked at this stop" >&2
    exit 0
    ;;
  *)
    first="$(printf '%s\n' "$reason" | head -n 1)"
    echo "gabo-outcome-stop: not run: gabo outcome stop exited $code${first:+: $first}; the coder outcome is not checked at this stop" >&2
    exit 0
    ;;
esac
