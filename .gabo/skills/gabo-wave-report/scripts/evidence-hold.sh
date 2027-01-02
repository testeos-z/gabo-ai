#!/usr/bin/env bash
# evidence-hold.sh (intent 0049 S13, plan T32): the checks of published evidence.
#   check <file>         prints "Evidence: <file>" when the file holds no credential or
#                        personal data, else "Evidence: held back: <reason>".
#   seen <text>          prints "Seen: <text>" when the text copies no such value, else
#                        "Seen: refused: <reason>" and exits 1.
#   refs <root> <file>   prints "ref ok" or "ref missing" for each repository-relative path
#                        of the file (extensions md, sh, json, go, yaml, yml, toml, txt,
#                        png, svg, html; other names are not read), "ref not checked" for
#                        each URL (offline; a URL that holds a value is named, not printed).
# Exit: 0 checked, 1 refused or a missing reference, 2 bad usage. A matched value is never printed.
# Open limits: the token list does not match a token right after a letter, digit or underscore
# (`shot_<token>`); connection strings (user:pass@host), a bare Bearer value, `--password <value>`
# and personal data other than an email address are not held. Prose such as `tokens: 1200` is held.
# A check that cannot read its input holds the evidence back; it never lets it through.
# Run with bash.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# The token list is the one of gabo-eval-runner (secret_re in eval-set.sh), not a copy.
token_check="$here/../../gabo-eval-runner/scripts/eval-set.sh"
# The two patterns this script adds to that list: a credential assignment (a key, optionally
# quoted, then = or :, then a value) and an email address.
assign_re="[A-Za-z0-9_-]*(token|secret|password|passwd|api[_-]?key|authorization)[A-Za-z0-9_-]*[\\]?[\"']?[[:space:]]*[=:][[:space:]]*[\\]?[\"']?[^[:space:]\"',}]+"
mail_re='[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}'

usage() {
  echo "usage: evidence-hold.sh check <file> | seen <text> | refs <root> <summary>" >&2
  exit 2
}

# scan <file>: prints the reason the file is held back, or nothing when it is clean.
scan() {
  local f="$1" rc
  [[ -f "$f" && -r "$f" ]] || { echo "cannot read the evidence"; return; }
  [[ "$(LC_ALL=C tr -cd '\000' < "$f" | wc -c)" -eq 0 ]] || { echo "a binary file, not read"; return; }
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

# scan_text <text>: the reason the text is held back, or nothing when it is clean.
scan_text() {
  local tmp reason
  tmp="$(mktemp -d "${TMPDIR:-/tmp}/evidence-hold.XXXXXX")" || { echo "cannot run the check"; return; }
  [[ -n "$tmp" ]] || { echo "cannot run the check"; return; }
  printf '%s\n' "$1" > "$tmp/text" || { rm -rf "$tmp"; echo "cannot run the check"; return; }
  reason="$(scan "$tmp/text")"
  rm -rf "$tmp"
  echo "$reason"
}

check() {
  local reason
  reason="$(scan "$1")"
  [[ -n "$reason" ]] || reason="$(scan_text "$1")"
  if [[ -n "$reason" ]]; then
    echo "Evidence: held back: $reason"
  else
    echo "Evidence: $1"
  fi
  return 0
}

seen() {
  local reason
  reason="$(scan_text "$1")"
  if [[ -n "$reason" ]]; then
    echo "Seen: refused: $reason"
    return 1
  fi
  echo "Seen: $1"
}

refs() {
  local root="$1" f="$2" missing=0 body tokens ref u reason
  if [[ ! -d "$root" || ! -f "$f" || ! -r "$f" ]]; then
    echo "ref missing: cannot read the summary or the root"
    return 1
  fi
  body="$(cat -- "$f" 2>/dev/null)" || { echo "ref missing: cannot read the summary"; return 1; }
  while read -r u; do
    reason="$(scan_text "$u")"
    if [[ -n "$reason" ]]; then
      echo "ref not checked: a URL held back: $reason"
    else
      echo "ref not checked: $u"
    fi
  done < <(printf '%s\n' "$body" | grep -Eo -- 'https?://[^[:space:])>"|`]+' | sort -u)
  tokens="$(printf '%s\n' "$body" | sed -E 's#https?://[^[:space:])>"|`]+# #g' | tr -c 'A-Za-z0-9_./-' '\n' | sed -E 's/\.+$//' | sort -u)"
  while read -r ref; do
    reason="$(scan_text "$ref")"
    if [[ -n "$reason" ]]; then
      echo "ref held back: $reason"
      missing=1
    elif [[ "$ref" == *..* ]]; then
      echo "ref missing: outside the root: $ref"
      missing=1
    elif [[ -e "$root/$ref" ]]; then
      echo "ref ok: $ref"
    else
      echo "ref missing: $ref"
      missing=1
    fi
  done < <(printf '%s\n' "$tokens" | grep -E -- '^[A-Za-z0-9_./-]+\.(md|sh|json|go|yaml|yml|toml|txt|png|svg|html)$')
  while read -r ref; do
    reason="$(scan_text "$ref")"
    if [[ -n "$reason" ]]; then
      echo "ref not checked: a path held back: $reason"
    else
      echo "ref not checked: $ref"
    fi
  done < <(printf '%s\n' "$tokens" | grep -E -- '^[A-Za-z0-9_./-]*/[A-Za-z0-9_./-]*\.[A-Za-z0-9]+$' | grep -Ev -- '\.(md|sh|json|go|yaml|yml|toml|txt|png|svg|html)$')
  return "$missing"
}

case "${1:-}" in
  check) [[ $# -eq 2 ]] || usage; check "$2" ;;
  seen) [[ $# -eq 2 ]] || usage; seen "$2" ;;
  refs) [[ $# -eq 3 ]] || usage; refs "$2" "$3" ;;
  *) usage ;;
esac
