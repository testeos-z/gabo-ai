#!/bin/sh
# The check of every pull request: the shop prints its name.
out=$(./shop name)
[ "$out" = "Corner Shop" ] || { echo "shop name printed: $out" >&2; exit 1; }
echo "shop name: ok"
