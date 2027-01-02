#!/bin/sh
# Reads changed paths, one per line, and prints the paths that depend on them.
while read -r p; do
  case "$p" in
    lib/price.sh) printf '%s\n' lib/price.sh lib/total.sh lib/receipt.sh ;;
    *) echo "$p" ;;
  esac
done | sort -u
