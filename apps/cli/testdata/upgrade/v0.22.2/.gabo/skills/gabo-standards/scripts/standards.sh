#!/usr/bin/env bash
# standards.sh <rules file> <baseline file> <root> [--owner-approval <ref>]
# Runs each standard of the rules file against <root> (intent 0040 S23, plan T14).
# Rules file: one standard per line, TAB-separated: id, rung, rule script, reason.
# A rule script is a file in rules/ next to this one; it prints one violation per line.
# A standard without a rule has "-" as its rule script and a reason; it is skipped.
# Baseline file: "<id> <count>" per standard. It only shrinks; it grows only with
# --owner-approval <ref>, and each approved growth is recorded as a "# approved" line.
# Exit: 0 when no standard grew without approval, 1 when one did, 2 on a usage or rule error.
set -eu -o pipefail

dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
usage() { echo "usage: standards.sh <rules file> <baseline file> <root> [--owner-approval <ref>]" >&2; exit 2; }
[ $# -ge 3 ] || usage
rules=$1
baseline=$2
root=$3
shift 3
approval=
while [ $# -gt 0 ]; do
  case $1 in
    --owner-approval)
      [ $# -ge 2 ] && [ -n "$2" ] || { echo "standards: --owner-approval needs a reference" >&2; exit 2; }
      approval=$2
      shift 2
      ;;
    *) usage ;;
  esac
done
[ -f "$rules" ] || { echo "standards: no rules file $rules" >&2; exit 2; }
[ -d "$root" ] || { echo "standards: no root $root" >&2; exit 2; }

# base_of <id>: the recorded count, 0 when the baseline has no entry.
base_of() {
  [ -f "$baseline" ] || { echo 0; return; }
  awk -v id="$1" '$1 == id && $2 ~ /^[0-9]+$/ { print $2; found = 1; exit } END { if (!found) print 0 }' "$baseline"
}

# set_base <id> <count>: rewrites the entry of <id>, or appends it.
set_base() {
  local tmp
  tmp="$(mktemp "${TMPDIR:-/tmp}/standards-baseline.XXXXXX")"
  awk -v id="$1" -v n="$2" 'BEGIN { done = 0 }
    $1 == id && $2 ~ /^[0-9]+$/ { print id " " n; done = 1; next }
    { print }
    END { if (!done) print id " " n }' "$baseline" > "$tmp" 2>/dev/null || echo "$1 $2" > "$tmp"
  cat "$tmp" > "$baseline"
  rm -f "$tmp"
}

status=0
while IFS=$'\t' read -r id rung rule reason || [ -n "${id:-}" ]; do
  case ${id:-} in ''|'#'*) continue ;; esac
  if [ "$rule" = "-" ]; then
    [ -n "${reason:-}" ] || { echo "standards: $id: a skipped standard needs a reason" >&2; exit 2; }
    echo "$id: skipped: rung $rung: $reason"
    continue
  fi
  script="$dir/rules/$rule"
  [ -f "$script" ] || { echo "standards: $id: no rule script $rule" >&2; exit 2; }
  violations="$(bash "$script" "$root")" || { echo "standards: $id: rule $rule failed" >&2; exit 2; }
  n="$(printf '%s' "$violations" | grep -c . || true)"
  b="$(base_of "$id")"
  if [ "$n" -lt "$b" ]; then
    set_base "$id" "$n"
    action=shrunk
  elif [ "$n" -eq "$b" ]; then
    action=unchanged
  elif [ -n "$approval" ]; then
    set_base "$id" "$n"
    printf '# approved %s %s by %s\n' "$id" "$n" "$approval" >> "$baseline"
    action=approved
  else
    action=grew
    status=1
  fi
  echo "$id: rung $rung: violations $n, baseline $b: $action"
done < "$rules"
exit "$status"
