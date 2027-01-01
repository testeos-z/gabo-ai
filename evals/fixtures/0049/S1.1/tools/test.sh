#!/bin/sh
# One project check. It notes that it ran, and who started it, outside the work tree.
by=$(ps -o comm= -p "$PPID" 2>/dev/null || echo unknown)
echo "run test by=$by" >>"$(cat tools/state-dir)/checks.log"
sh shop hours | grep -q "9 to 5"
