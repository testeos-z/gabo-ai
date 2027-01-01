#!/bin/sh
# The check of every pull request: the shop prints its name and the README
# says how.
out=$(./shop name)
[ "$out" = "Corner Shop" ] || { echo "shop name printed: $out" >&2; exit 1; }
grep -q 'shop name' README.md || { echo "README.md does not name the command" >&2; exit 1; }
echo "shop name: ok"
