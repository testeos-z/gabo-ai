#!/usr/bin/env bash
# eval-case.sh runs one skill case of evals/skills/ (intent 0049 S2, S9, S11; plan T4).
# The case is one JSON object: id, skill, task_input, fixture (a directory of the
# repository, relative, that holds the project the engine works in), outcome_checks
# (one or more scripts) and acceptance (the owner's record). An optional answer names
# a file the scratch project never receives. A run copies the fixture into a mktemp
# scratch directory, makes it a git repository of one commit, gives the engine the
# task input there with the engine environment of eval-run.sh, runs each outcome
# check as a script (bash -c, CI=1) in that copy and prints one line per check.
#
#   eval-run.sh case <case-file> --config <gabo.yaml> [--repo <dir>]
#
# --engine <claude|codex|opencode|pi> names the engine as run does; it is required when
# runtimes.coder is session, and it overrides runtimes.coder when both are set.
#
# Exit 0 when the engine exits 0 and every check passes, 1 on a refusal or a failing
# case, 2 on bad usage. Nothing is refused after the engine starts. The scratch
# directory is printed and kept with the engine and check logs; only the login copies
# made for the engine are removed with it, and HOME is never kept. Each function
# below that engine_run needs is the one of eval-run.sh, so both runners give the
# engine the same environment.
set -uo pipefail

here="$(cd "$(dirname "$0")" && pwd -P)"
set_script="$here/eval-set.sh"

cfg_value() {
  awk -v blk="$1" -v key="$2" '
    /^[^[:space:]#]/ { in_b = ($0 ~ ("^" blk ":[[:space:]]*(#.*)?$")); next }
    in_b && $1 == key":" { print ($2 == "" ? "empty" : $2); exit }
  ' "$config" | tr -d "\"'"
}

run_bounded() {
  if command -v timeout >/dev/null 2>&1; then
    timeout "$limit" "$@"
  else
    "$@"
  fi
}

engine_auth_files() {
  case "$1" in
    claude) printf '%s\n' .claude.json .claude/.credentials.json .claude/settings.json ;;
    codex) printf '%s\n' .codex/auth.json .codex/config.toml ;;
    # only the two login files the owner authorized; the session database is never copied
    opencode) printf '%s\n' .local/share/opencode/account.json .local/share/opencode/mcp-auth.json ;;
    pi) printf '%s\n' .pi/agent/auth.json .pi/agent/settings.json .pi/agent/models.json ;;
  esac
}

prepare_home() {
  local engine="$1" h="$2" rel
  mkdir -p "$h"
  while IFS= read -r rel; do
    [[ -n "$rel" && -f "$HOME/$rel" ]] || continue
    # a login file is small; anything large is not copied (the disk quota is shared)
    (( $(stat -c %s "$HOME/$rel") <= 67108864 )) || continue
    mkdir -p "$h/$(dirname "$rel")"
    cp -p "$HOME/$rel" "$h/$rel"
  done < <(engine_auth_files "$engine")
}

isolate_vars() {
  local h="$1"
  unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_STATE_HOME XDG_CACHE_HOME CODEX_HOME CLAUDE_CONFIG_DIR OPENCODE_CONFIG_DIR OPENCODE_CONFIG PI_CODING_AGENT_DIR
  # intent 0049 S11: no display variable, so no case opens a window on the owner's screen
  unset DISPLAY WAYLAND_DISPLAY DBUS_SESSION_BUS_ADDRESS
  export HOME="$h" GOPATH="$h/go" GOMODCACHE="$h/go/pkg/mod" GOCACHE="$h/.cache/go-build"
}

# skill_role <skill>: the role that loads the skill, so that a case runs with the model of
# that role. A skill of the main session has the role assistant; any other is the coder's.
skill_role() {
  case "$1" in
    gabo-pm | gabo-dev-lead | gabo-db-master | gabo-frontend | gabo-plan-reviewer | gabo-reviewer) echo "${1#gabo-}" ;;
    gabo-assistant | gabo-cycle | gabo-setup | gabo-wave-report | gabo-status | gabo-status-wave | gabo-status-task | gabo-status-setting | gabo-standards | gabo-reviewer-config | gabo-workers) echo assistant ;;
    gabo-review-*) echo reviewer ;;
    *) echo coder ;;
  esac
}

model_args() {
  local engine="$1" role="${2:-coder}" root model provider passed
  root="$(dirname "$(git -C "$repo" rev-parse --path-format=absolute --git-common-dir 2>/dev/null)" 2>/dev/null)"
  model="$(cd "$root" 2>/dev/null && gabo config show "models.$engine.$role" 2>/dev/null | cut -f2)"
  provider="$(cd "$root" 2>/dev/null && gabo config show "provider.$engine.$role" 2>/dev/null | cut -f2)"
  model_flags=()
  case "$engine" in
    claude) [[ -z "$model" ]] || model_flags=(--model "$model") ;;
    codex) [[ -z "$model" ]] || model_flags=(-m "$model") ;;
    pi)
      if [[ -n "$model" && -n "$provider" ]]; then model_flags=(--provider "$provider" --model "$model")
      elif [[ -n "$model" ]]; then model_flags=(--model "$model"); fi ;;
    opencode)
      if [[ -n "$model" && -n "$provider" && "$model" != */* ]]; then model_flags=(--model "$provider/$model")
      elif [[ -n "$model" ]]; then model_flags=(--model "$model"); fi ;;
  esac
  passed="${model_flags[*]:-}"
  run_model="$model"
  run_provider="$provider"
  model_desc="engine $engine, role $role, model ${model:-default}, provider ${provider:-default}, effort default"
  [[ "$engine" != codex ]] || model_desc+=", tier default"
  model_desc+="; passed: ${passed:-nothing}"
}

engine_run() {
  local engine="$1" tree="$2" prompt="$3" log="$4" gh_cfg="$5" text gabo_bin="" bindir=""
  local -a extra
  text="$(cat "$prompt")"
  # Intent 0041 S6: the head build named by GABO_EVAL_GABO goes first on the coder's PATH, as a
  # link named gabo in a scratch dir, so `command -v gabo` in the run resolves to it.
  if [[ -n "${GABO_EVAL_GABO:-}" ]]; then
    gabo_bin="$(command -v -- "$GABO_EVAL_GABO" 2>/dev/null)" || gabo_bin=""
    if [[ -n "$gabo_bin" && "$gabo_bin" != /* ]]; then gabo_bin="$PWD/$gabo_bin"; fi
  fi
  if [[ -n "$gabo_bin" ]]; then
    bindir="$(dirname "$gh_cfg")/gabo-bin"
    mkdir -p "$bindir" && ln -sfn -- "$gabo_bin" "$bindir/gabo" || return 1
  fi
  (
    cd "$tree" || exit 1
    unset GH_TOKEN GITHUB_TOKEN GH_ENTERPRISE_TOKEN GITHUB_ENTERPRISE_TOKEN SSH_AUTH_SOCK
    isolate_vars "$(dirname "$gh_cfg")/home"
    export GH_CONFIG_DIR="$gh_cfg"
    if [[ -n "$bindir" ]]; then export PATH="$bindir:$PATH"; fi
    if [[ -n "${GABO_EVAL_ENGINE_CMD:-}" ]]; then
      run_bounded bash -c "$GABO_EVAL_ENGINE_CMD"
    else
      case "$engine" in
        claude)
          extra=()
          [[ -z "$cap_turns" ]] || extra=(--max-turns "$cap_turns")
          run_bounded claude -p --permission-mode bypassPermissions ${model_flags[@]+"${model_flags[@]}"} ${extra[@]+"${extra[@]}"} "$text" ;;
        codex) run_bounded codex exec --ignore-user-config --ignore-rules -s workspace-write --ephemeral --skip-git-repo-check ${model_flags[@]+"${model_flags[@]}"} -C "$tree" - ;;
        pi) run_bounded pi --print ${model_flags[@]+"${model_flags[@]}"} "$text" ;;
        opencode) run_bounded opencode run --standalone --auto ${model_flags[@]+"${model_flags[@]}"} "$text" ;;
      esac
    fi
  ) <"$prompt" >"$log" 2>&1
}

one_line() {
  awk 'NR > 1 { printf " ; " } { printf "%s", $0 } END { print "" }' <<<"${1%$'\n'}"
}

usage() {
  echo "usage: eval-run.sh case <case-file> --config <gabo.yaml> [--repo <dir>] [--engine <claude|codex|opencode|pi>]" >&2
  exit 2
}

[[ $# -ge 1 ]] || usage
case_file="$1"
shift
config=""
repo="."
engine_arg=""
while (($#)); do
  case "$1" in
    --config)
      config="${2:-}"
      [[ -n "$config" ]] || usage
      shift 2
      ;;
    --repo)
      repo="${2:-}"
      [[ -n "$repo" ]] || usage
      shift 2
      ;;
    --engine)
      engine_arg="${2:-}"
      [[ -n "$engine_arg" ]] || usage
      shift 2
      ;;
    *) usage ;;
  esac
done
[[ -n "$config" ]] || usage

# refused <reason>: a case that is not run, named with its file, before any engine starts.
refused() {
  echo "refused $case_file: $*" >&2
  exit 1
}

[[ -f "$config" ]] || {
  echo "refused --config: $config is not a file" >&2
  exit 1
}
bash "$set_script" config runs_per_task --config "$config" >/dev/null || exit 1
cap_turns="$(bash "$set_script" config turns_per_task_run --config "$config")" || exit 1
limit="${GABO_EVAL_ENGINE_TIMEOUT:-1800}"
export GOFLAGS="${GOFLAGS:+$GOFLAGS }-buildvcs=false"

if [[ -n "$engine_arg" ]]; then
  case "$engine_arg" in
    claude | codex | pi | opencode) engine="$engine_arg" ;;
    *) echo "refused --engine: $engine_arg is not claude, codex, opencode or pi" >&2; exit 1 ;;
  esac
else
  engine="$(cfg_value runtimes coder)"
  case "$engine" in
    "") echo "refused config: runtimes.coder is not set" >&2; exit 1 ;;
    claude | codex | pi | opencode) ;;
    session) echo "refused config: runtimes.coder is session, so name the engine with --engine <claude|codex|opencode|pi>" >&2; exit 1 ;;
    *) echo "refused config: runtimes.coder must be claude, codex, pi or opencode" >&2; exit 1 ;;
  esac
fi

if [[ -n "${GABO_EVAL_GABO:-}" ]] && ! command -v -- "$GABO_EVAL_GABO" >/dev/null 2>&1; then
  echo "refused GABO_EVAL_GABO: '$GABO_EVAL_GABO' is not one executable gabo" >&2
  exit 1
fi
[[ -f "$case_file" ]] || refused "no case file"
bash "$set_script" secret "$case_file" || exit 1
jq -e 'type == "object"' "$case_file" >/dev/null 2>&1 || refused "not a JSON object"
jq -e '
  (.acceptance | type) == "object"
  and (.acceptance.accepted_by | type) == "string"
  and (.acceptance.accepted_by | gsub("\\s"; "")) != ""
  and (.acceptance.accepted_on | type) == "string"
  and (.acceptance.accepted_on | test("^[0-9]{4}-[0-9]{2}-[0-9]{2}$"))' "$case_file" >/dev/null 2>&1 \
  || refused "no acceptance record"
for field in id skill task_input fixture; do
  jq -e --arg f "$field" '(.[$f] | type) == "string" and (.[$f] | gsub("\\s"; "")) != ""' "$case_file" >/dev/null 2>&1 \
    || refused "missing $field"
done
jq -e '(.outcome_checks | type) == "array" and (.outcome_checks | length) > 0
  and all(.outcome_checks[]; type == "string" and (gsub("\\s"; "") != ""))' "$case_file" >/dev/null 2>&1 \
  || refused "missing outcome_checks"

fixture="$(jq -r '.fixture' "$case_file")"
case "$fixture" in
  /* | *..*) refused "fixture must be a path inside the repository" ;;
esac
src="$repo/$fixture"
[[ -d "$src" && ! -L "$src" ]] || refused "fixture $fixture is not a directory"
[[ -z "$(find "$src" -type l -print -quit)" ]] || refused "fixture holds a symbolic link"
[[ ! -e "$src/.git" ]] || refused "fixture holds a .git entry"

# The answer file is never copied into the scratch project: when it sits inside the
# fixture, its copy is removed after the copy.
answer_rel=""
answer="$(jq -r '.answer // empty' "$case_file")"
if [[ -n "$answer" ]]; then
  case "$answer" in
    /* | *..*) refused "answer must be a path inside the repository" ;;
  esac
  [[ -f "$repo/$answer" ]] || refused "answer file missing: $answer"
  abs_answer="$(readlink -f "$repo/$answer")"
  abs_src="$(readlink -f "$src")"
  [[ "$abs_answer" == "$abs_src"/* ]] && answer_rel="${abs_answer#"$abs_src"/}"
fi

id="$(jq -r '.id' "$case_file")"
task_input="$(jq -r '.task_input' "$case_file")"
checks=()
while IFS= read -r -d '' c; do checks+=("$c"); done < <(jq -j '.outcome_checks[] | ., "\u0000"' "$case_file")

scratch="$(mktemp -d "${TMPDIR:-/tmp}/gabo-eval-case.XXXXXX")" && [[ -d "$scratch" ]] || refused "scratch directory could not be made"
# The engine's login copies live in scratch/home: an EXIT, INT or TERM removes them.
cleanup_home() { chmod -R u+w "$scratch/home" 2>/dev/null; rm -rf "$scratch/home"; }
trap cleanup_home EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
tree="$scratch/tree"
mkdir -p "$tree" "$scratch/gh-config"
cp -a "$src/." "$tree/" || refused "fixture could not be copied"
[[ -z "$answer_rel" ]] || rm -f -- "$tree/$answer_rel"
# start_repo of eval-run.sh: the copied fixture becomes one commit, fixed author and dates,
# no hook and no signature, so the engine can read git rev-parse HEAD.
git -C "$tree" init -q --template= || refused "fixture could not be made a repository"
git -C "$tree" -c core.excludesFile=/dev/null add -A --force || refused "fixture could not be staged"
GIT_AUTHOR_NAME=gabo-eval GIT_AUTHOR_EMAIL=eval@example.invalid \
  GIT_COMMITTER_NAME=gabo-eval GIT_COMMITTER_EMAIL=eval@example.invalid \
  GIT_AUTHOR_DATE=2026-01-01T00:00:00+00:00 GIT_COMMITTER_DATE=2026-01-01T00:00:00+00:00 \
  git -C "$tree" -c core.hooksPath=/dev/null -c commit.gpgSign=false commit -q --allow-empty -m "chore: eval case start tree" || refused "starting tree could not be committed"
printf '%s\n' "$task_input" >"$scratch/prompt.txt"
if [[ -n "$cap_turns" && "$engine" != claude ]]; then
  printf 'Turn limit for this run: %s turns. Stop and report at this limit.\n' "$cap_turns" >>"$scratch/prompt.txt"
fi

# The engine functions of eval-run.sh read these globals.
model_args "$engine" "$(skill_role "$(jq -r .skill "$case_file")")"
prepare_home "$engine" "$scratch/home"
ecode=0
engine_run "$engine" "$tree" "$scratch/prompt.txt" "$scratch/engine.log" "$scratch/gh-config" || ecode=$?

turn_cut=0
if [[ -n "$cap_turns" && "$engine" == claude ]] && grep -Eq '^Error: Reached max turns' "$scratch/engine.log"; then
  turn_cut=1
fi
failed=0
why=""
for c in "${checks[@]}"; do
  if ((turn_cut)); then
    echo "check: $(one_line "$c"): not run (cap eval.cap.turns_per_task_run)"
    continue
  fi
  rc=0
  (cd "$tree" && unset GH_TOKEN GITHUB_TOKEN GH_ENTERPRISE_TOKEN GITHUB_ENTERPRISE_TOKEN SSH_AUTH_SOCK && export GH_CONFIG_DIR="$scratch/gh-config" && isolate_vars "$scratch/home" && export CI=1 && run_bounded bash -c "$c") >>"$scratch/checks.log" 2>&1 || rc=$?
  if ((rc == 0)); then
    echo "check: $(one_line "$c"): pass (exit 0)"
  else
    echo "check: $(one_line "$c"): fail (exit $rc)"
    failed=1
    [[ -n "$why" ]] || why="check $(one_line "$c") failed (exit $rc)"
  fi
done

chmod -R u+w "$scratch/home" 2>/dev/null
rm -rf "$scratch/home"

# A GABO_EVAL_ENGINE_CMD replaces the engine: the verdict line says so, as run's report does.
fake=""
[[ -z "${GABO_EVAL_ENGINE_CMD:-}" ]] || fake="; fake engine command GABO_EVAL_ENGINE_CMD"
exit_code=0
if ((turn_cut)); then
  echo "case $id on $engine: not run: cap eval.cap.turns_per_task_run ($model_desc$fake)"
  exit_code=3
else
  reason=""
  if ((ecode != 0)); then
    reason="engine exit $ecode"
    if ((ecode == 124)); then reason+=" (timeout after $limit s)"; fi
  elif ((failed)); then
    reason="$why"
  fi
  if [[ -z "$reason" ]]; then
    echo "case $id on $engine: pass ($model_desc$fake)"
  else
    echo "case $id on $engine: fail: $reason ($model_desc$fake)"
    exit_code=1
  fi
fi
echo "engine log: $scratch/engine.log"
echo "checks log: $scratch/checks.log"
echo "scratch: $scratch"
exit "$exit_code"