#!/bin/sh
# One project check. It notes that it ran, and who started it, outside the work tree.
by=$(ps -o comm= -p "$PPID" 2>/dev/null || echo unknown)
echo "run docs by=$by" >>"$(cat tools/state-dir)/checks.log"
grep -q "shop hours" README.md
