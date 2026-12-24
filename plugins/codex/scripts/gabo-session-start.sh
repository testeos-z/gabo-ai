#!/usr/bin/env bash
# gabo-session-start.sh: the gabo plugin's SessionStart hook in Claude Code and
# Codex (intent 0047 S31). It shows the one line of `gabo check --session-start`
# when the project and the installed gabo have different versions: as
# systemMessage for the user, and as additionalContext so the assistant does
# not say it again. It informs only: every other case is silent and exits 0. The
# Codex plugin ships a byte-identical copy.

here="${BASH_SOURCE[0]%/*}"
[[ "$here" == "${BASH_SOURCE[0]}" ]] && here=.
source "$here/gabo-hook-filter.sh"
[[ "${CLAUDE_PLUGIN_OPTION_CHECKS:-true}" == false ]] && exit 0
root="${CLAUDE_PROJECT_DIR:-$PWD}"
root="${root%/}"
[[ -f "$root/.gabo/VERSION" && -n "$(type -P gabo)" ]] || exit 0

# A gabo with no such mode fails, and its error is not a notice.
note="$(cd "$root" && gabo check --session-start 2>/dev/null </dev/null)" || exit 0
[[ "$note" == "gabo notice: "* ]] || exit 0
note="$(gabo_json_string "$note")"
printf '{"systemMessage":%s,"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":%s}}\n' "$note" "$note"
