#!/usr/bin/env bash
# final-run-start.sh <engine> <proof.md> <docs-dir> <how-to-open.md> <prompt-file>
#
# Starts one final-run agent as its own process (intent 0049 T31, S11): the
# engine runs with a clean environment (env -i), a temporary home that holds
# only the login of that engine, and an input folder that holds only the proof
# document, the user docs and how to open the product. The parent environment
# (tokens, keys, the GitHub login) does not reach the run.
#
# Prints "input: <folder>" and "answer: <file>" (the engine output, stdout and
# stderr together) and exits with the engine's
# exit code. An engine that cannot start this way prints
# "not run: <engine> <reason>" and exits 3; an unknown engine exits 2.
set -euo pipefail

# Run again with a clean environment, so that no process of the run (the engine
# parent included) holds the variables of the parent environment.
if [[ "${FINAL_RUN_CLEAN:-}" != "$$" ]]; then
  exec env -i PATH="$PATH" HOME="${HOME:-}" TMPDIR="${TMPDIR:-/tmp}" FINAL_RUN_CLEAN="$$" bash "$0" "$@"
fi

usage() {
  echo "usage: final-run-start.sh <claude|codex|opencode|pi> <proof.md> <docs-dir> <how-to-open.md> <prompt-file>" >&2
  exit 2
}

[[ $# -eq 5 ]] || usage
engine=$1
proof=$2
docs=$3
howto=$4
prompt_file=$5

not_run() {
  echo "not run: $engine $*"
  exit 3
}

case "$engine" in
  claude | codex | opencode | pi) ;;
  *) echo "not run: unknown engine $engine"; exit 2 ;;
esac
[[ -f "$proof" && -d "$docs" && ! -L "$docs" && -f "$howto" && -f "$prompt_file" ]] || usage
# A link in the docs folder could point outside the input folder: refuse it.
if [[ -n "$(find "$docs" -mindepth 1 \( -type l -o -name '.*' \) -print -quit)" ]]; then
  echo "refused: the docs folder holds a symbolic link or a hidden file; copy its visible files instead" >&2
  exit 2
fi

command -v "$engine" > /dev/null 2>&1 || not_run "not available (no $engine on PATH)"

# The login of the engine is the only credential that reaches the run. It is
# linked from the owner's home into the run's home, never copied or read here.
owner_home=${HOME:?HOME is not set}
login_src=()
login_dst=()
db=""
case "$engine" in
  claude)
    login_src=("$owner_home/.claude/.credentials.json")
    login_dst=(".claude/.credentials.json")
    ;;
  codex)
    login_src=("$owner_home/.codex/auth.json")
    login_dst=(".codex/auth.json")
    ;;
  pi)
    login_src=("$owner_home/.pi/agent/auth.json")
    login_dst=(".pi/agent/auth.json")
    ;;
  opencode)
    # OpenCode keeps its login in its database; the run reads it in place
    # through OPENCODE_DB, as the reviewer does (gabo-reviewer common.sh).
    db="$owner_home/.local/share/opencode/opencode.db"
    ;;
esac
for src in ${login_src[@]+"${login_src[@]}"}; do
  [[ -f "$src" ]] || not_run "has no login of its own in the owner's home"
done
if [[ "$engine" == opencode ]]; then
  [[ -f "$db" ]] || not_run "has no login (no OpenCode database)"
fi

work=$(mktemp -d)
home_run="$work/home"
input="$work/input"
answer="$work/answer.txt"
mkdir -p "$home_run" "$input"
for ((i = 0; i < ${#login_src[@]}; i++)); do
  dst="$home_run/${login_dst[$i]}"
  mkdir -p "$(dirname "$dst")"
  ln -s "${login_src[$i]}" "$dst"
done
cp "$proof" "$input/proof.md"
cp -R "$docs" "$input/docs"
cp "$howto" "$input/how-to-open.md"
prompt=$(cat "$prompt_file")

extra_env=()
case "$engine" in
  claude) run=(claude -p "$prompt" --output-format text --allowedTools "Bash,Read,Write,Edit,Grep,Glob") ;;
  codex)
    run=(codex exec --skip-git-repo-check -s workspace-write -C "$input" "$prompt")
    extra_env=("CODEX_HOME=$home_run/.codex")
    ;;
  pi) run=(pi --print "$prompt") ;;
  opencode)
    run=(opencode run --standalone "$prompt")
    extra_env=("OPENCODE_DB=$db")
    ;;
esac

set +e
(
  cd "$input" &&
    exec env -i "PATH=$PATH" "HOME=$home_run" LANG=C.UTF-8 TERM=dumb NO_COLOR=1 \
      ${extra_env[@]+"${extra_env[@]}"} "${run[@]}"
) > "$answer" 2>&1 < /dev/null
status=$?
set -e

echo "input: $input"
echo "answer: $answer"
exit "$status"
