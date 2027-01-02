#!/usr/bin/env bash
# evidence-hold.sh (intent 0049 S13, plan T32): the checks of published evidence.
#   check <file>         prints "Evidence: <file>" when the file holds no credential or
#                        personal data, else "Evidence: held back: <reason>".
#   seen <text>          prints "Seen: <text>" when the text copies no such value, else
#                        "Seen: refused: <reason>" and exits 1.
#   refs <root> <file>   prints "ref ok" or "ref missing" for each repository-relative
#                        path of the file, and "ref not checked" for each URL (offline).
# Exit: 0 checked, 1 refused or a missing reference, 2 bad usage. No value is printed.
# A check that cannot read its input holds the evidence back; it never lets it through.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# The token list is the one of gabo-eval-runner (secret_re in eval-set.sh), not a copy.
token_check="$here/../../gabo-eval-runner/scripts/eval-set.sh"
# The two patterns this script adds to that list: a credential assignment and an email address.
assign_re='(token|secret|password|passwd|api[_-]?key)[[:space:]]*[=:][[:space:]]*[^[:space:]]+'
mail_re='[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}'

usage() {
  echo "usage: evidence-hold.sh check <file> | seen <text> | refs <root> <summary>" >&2
  exit 2
}

# scan <file>: prints the reason the file is held back, or nothing when it is clean.
scan() {
  local f="$1" rc
  [[ -f "$f" && -r "$f" ]] || { echo "cannot read the evidence"; return; }
  [[ -f "$token_check" ]] || { echo "cannot run the token check"; return; }
  bash "$token_check" secret "$f" >/dev/null 2>&1; rc=$?
  case $rc in
    0) ;;
    1) echo "a token or key pattern"; return ;;
    *) echo "cannot run the token check"; return ;;
  esac
  grep -Eiq -- "$assign_re" "$f"; rc=$?
  case $rc in
    0) echo "a credential assignment"; return ;;
    1) ;;
    *) echo "cannot read the evidence"; return ;;
  esac
  grep -Eq -- "$mail_re" "$f"; rc=$?
  case $rc in
    0) echo "an email address"; return ;;
    1) ;;
    *) echo "cannot read the evidence"; return ;;
  esac
}

check() {
  local reason
  reason="$(scan "$1")"
  if [[ -n "$reason" ]]; then
    echo "Evidence: held back: $reason"
  else
    echo "Evidence: $1"
  fi
  return 0
}

seen() {
  local tmp reason
  tmp="$(mktemp -d "${TMPDIR:-/tmp}/evidence-hold.XXXXXX")" || { echo "Seen: refused: cannot run the check"; return 1; }
  [[ -n "$tmp" ]] || { echo "Seen: refused: cannot run the check"; return 1; }
  printf '%s\n' "$1" > "$tmp/seen"
  reason="$(scan "$tmp/seen")"
  rm -rf "$tmp"
  if [[ -n "$reason" ]]; then
    echo "Seen: refused: $reason"
    return 1
  fi
  echo "Seen: $1"
}

refs() {
  local root="$1" f="$2" missing=0 ref u
  if [[ ! -d "$root" || ! -r "$f" ]]; then
    echo "ref missing: cannot read the summary or the root"
    return 1
  fi
  while read -r u; do
    echo "ref not checked: $u"
  done < <(grep -Eo -- 'https?://[^[:space:])>"]+' "$f" | sort -u)
  while read -r ref; do
    if [[ -e "$root/$ref" ]]; then
      echo "ref ok: $ref"
    else
      echo "ref missing: $ref"
      missing=1
    fi
  done < <(sed -E 's#https?://[^[:space:])>"]+##g' "$f" \
    | grep -Eo -- '[A-Za-z0-9_./-]+\.(md|sh|json|go|yaml|yml|toml|txt|png|svg|html)' | sort -u)
  return "$missing"
}

case "${1:-}" in
  check) [[ $# -eq 2 ]] || usage; check "$2" ;;
  seen) [[ $# -eq 2 ]] || usage; seen "$2" ;;
  refs) [[ $# -eq 3 ]] || usage; refs "$2" "$3" ;;
  *) usage ;;
esac
