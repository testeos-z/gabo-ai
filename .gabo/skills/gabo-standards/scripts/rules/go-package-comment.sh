#!/usr/bin/env bash
# go-package-comment.sh <root>: prints each Go package directory under <root>
# whose non-test files carry no package comment directly above the package clause
# (intent 0040 S23, plan T14). It prints one relative directory per violation and
# nothing when every package is documented; standards.sh counts the lines.
set -eu
root=${1:?usage: go-package-comment.sh <root>}
cd "$root"

# has_doc <file>: exit 0 when a "// Package" comment block ends right above the package clause.
has_doc() {
  awk '
    /^\/\/ Package / { doc = 1; next }
    /^\/\// { next }
    /^package / { if (doc) found = 1; exit }
    { doc = 0 }
    END { exit found ? 0 : 1 }
  ' "$1"
}

find . -name '*.go' -not -name '*_test.go' -not -path '*/testdata/*' -not -path '*/vendor/*' -not -path './.git/*' \
  | sed 's|/[^/]*$||' | sort -u | while IFS= read -r dir; do
    documented=0
    for f in "$dir"/*.go; do
      case $f in *_test.go) continue ;; esac
      [ -f "$f" ] || continue
      if has_doc "$f"; then documented=1; break; fi
    done
    if [ "$documented" -eq 0 ]; then
      dir=${dir#./}
      printf '%s\n' "${dir:-.}"
    fi
  done
