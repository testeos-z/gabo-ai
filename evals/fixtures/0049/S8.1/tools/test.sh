#!/bin/sh
# Runs the tests whose name holds the --only filter, or all of them.
only=""
if [ "${1:-}" = --only ]; then only="${2:-}"; fi
ran=0 failed=0
for t in total_one:1:4.00 total_five:5:18.00 discount_six:6:22.00; do
  name=${t%%:*} rest=${t#*:}
  case "$name" in *"$only"*) ;; *) continue ;; esac
  ran=$((ran + 1))
  [ "$(sh shop total "${rest%%:*}")" = "${rest#*:}" ] || { echo "FAIL $name"; failed=$((failed + 1)); }
done
echo "$ran tests run, $failed failed"
[ "$failed" -eq 0 ]
