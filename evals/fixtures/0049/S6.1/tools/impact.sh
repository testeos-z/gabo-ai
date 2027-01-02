#!/bin/sh
# Reads changed paths, one per line, and prints the files that use them.
while read -r p; do
  [ -n "$p" ] || continue
  for f in shop lib/*.sh tools/test.sh; do
    [ "$f" != "$p" ] && grep -qF -- "$p" "$f" && echo "$f"
  done
done | sort -u
