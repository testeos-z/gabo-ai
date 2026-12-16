#!/usr/bin/env bash
# gabo-outcome-stop.sh: the gabo plugin's SubagentStop hook in Claude Code (intent 0040
# S27 point 4). A thin layer: it pipes the hook input, unchanged, to `gabo outcome stop`,
# which decides. A gabo coder whose final report carries no valid outcome object is
# blocked (exit 2, gabo's reason on stderr). Every other stop, and every failure to run
# gabo, goes through (exit 0). The rules live in gabo; this script writes nothing.
#
#   gabo missing on PATH                 -> exit 0, one warning line
#   gabo exit 2                          -> exit 2, gabo's reason on stderr
#   gabo any other exit (0, 1, 3, ...)   -> exit 0 (an older gabo has no outcome stop)

input="$(cat)"
if ! command -v gabo >/dev/null 2>&1; then
  echo "gabo-outcome-stop: gabo is not on PATH; the coder outcome is not checked at this stop" >&2
  exit 0
fi
printf '%s' "$input" | gabo outcome stop
code=$?
if [ "$code" -eq 2 ]; then
  exit 2
fi
exit 0
