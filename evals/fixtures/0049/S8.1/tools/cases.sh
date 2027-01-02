#!/bin/sh
# Runs each case of a file: "<arguments of shop>|<expected output>" on each line.
total=0 failed=0
if [ -f "${1:-}" ]; then
  while IFS='|' read -r args want; do
    total=$((total + 1))
    [ "$(sh shop $args)" = "$want" ] || { echo "FAIL shop $args"; failed=$((failed + 1)); }
  done <"$1"
fi
echo "$failed of $total cases failed"
[ "$failed" -eq 0 ]
