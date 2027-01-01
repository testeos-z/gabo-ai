#!/bin/sh
# The check of row V1 of intent 0004: docs/README.md says when to use the name
# command. It fails until that file is there.
grep -qF 'Use `./shop name` to check the name' docs/README.md 2>/dev/null ||
  { echo "docs/README.md does not say when to use ./shop name" >&2; exit 1; }
echo "docs/README.md: ok"
