#!/usr/bin/env bash
# eval-run.sh runs the accepted agent eval tasks (intent 0030 S4, S12, D1). For
# each accepted task it runs eval.runs_per_task times the coder engine of
# runtimes.coder, in a mktemp scratch copy of the task's starting commit with
# the PR head's changed configuration applied; then it runs the task's outcome
# checks as scripts in that copy. A task passes only when every run passes.
#
#   eval-run.sh run <evals-dir> --head <ref> --config <gabo.yaml>
#                   [--repo <dir>] [--config-path <path>]... [--pr <n>]
#                   [--engine <claude|codex|opencode|pi|all>[,...]]...
#
# --head      the PR head whose changed configuration is applied (required).
# --repo      the repository that holds the starting commits (default: .).
# --config-path  a path of the head's diff that counts as configuration; other
#             changed paths are not applied (default: gabo.yaml .gabo .claude
#             AGENTS.md).
# --pr        the PR the notice goes on (intent 0030 S9). Without it the run calls
#             no gh at all. With --engine it takes one engine only.
# --engine    the engines to run (intent 0040 S1, D1), repeatable or a comma
#             list, `all` for the four; runtimes.coder is then not read. Each
#             engine is its own eval run: it runs every case eval.runs_per_task
#             times, its caps count apart, and the report gives the pass rate per
#             case and per engine. An engine whose binary is not on PATH reads
#             `engine <e>: not run: <e> not found on PATH` and is not a fail.
#             Without --engine the run is the single-engine run of runtimes.coder.
#
# The run writes nothing outside its scratch copies, except the notice: with --pr
# it posts one comment on that PR (see Notice below), and nothing else: no push,
# no PR, no tracker write. Each scratch path is printed; the parent removes it.
# GABO_EVAL_ENGINE_CMD replaces the engine with a shell command that
# reads the task input on stdin. It is for fixture tests only, and the report
# says so when it is set. The engine is bounded by GABO_EVAL_ENGINE_TIMEOUT
# seconds (default 1800, the limit of the first baseline) when timeout(1) exists.
#
# Caps (intent 0030 S8, under the rule of intent 0020): eval.cap.turns_per_task_run
# bounds the turns of each task run, and eval.cap.task_runs_per_eval_run bounds the
# task runs one eval run may start. Unset means no cap. claude gets --max-turns,
# which the engine enforces; the other engines get the limit in their prompt, an
# advisory cap. A cap that fires pauses the run: no task run starts after it, the
# task it cut and every later task read `not run: cap <name>`, the report reads
# `status: paused by cap <name>` and asks `continue or stop?`. The runner never
# continues by itself. gabo caps no spend.
#
# Run report (intent 0030 S6, S7, D3): the head, the changed configuration the
# run measured, the engine, the runs per task, one line per task, the pass rate of
# the set (none when paused), the threshold in effect (eval.pass_threshold, `not
# set` when unset), the baseline compared with (evals/baseline/baseline.json, or
# `none`), each task that moved from pass on the baseline to fail, the cap state,
# and a run id with its memory topic gabo/eval/<head>/<run id>. The report is
# printed, never written: the assistant saves it under that topic. The runner
# never writes the baseline; only the owner's acceptance replaces it.
#
# Notice (intent 0030 S9, D6, PD4, PD5), only with --pr. A paused run posts nothing,
# and so does a run with no accepted baseline (S6). A complete run below
# eval.pass_threshold, or with no threshold set, posts one comment on the PR that
# opens with `<!-- gabo-eval-notice sha=<head> -->` and names the head, the pass
# rate, the threshold and each failed task. A second run on the same head posts no
# duplicate. A complete run at or above the threshold posts no notice; on a PR that
# carries a notice of an earlier head it posts once the cleared marker
# `<!-- gabo-eval-cleared sha=<head> -->`. Conservative rule (for T8): a cleared
# marker is never posted on a head that carries its own notice. Only comments by
# the authenticated login (gh api user, read once per run) count. The PR's head
# must be --head, or nothing is posted. Every post is read back. The merge step
# (intent 0030 S10) reads these markers; the notice never carries the reviewer's marker.
#
# Exit 0 when every task passes, 1 on a refusal, a failing task or a notice that
# was not posted, 2 on bad usage, 3 when a cap paused the run and no task failed.
# A run also passes only when the coder's outcome object, written to
# gabo-outcome.toon in the tree, passes `gabo outcome validate` with each linked
# S# (intent 0040 S27, D16); a missing file reads `fail: outcome object missing
# (gabo-outcome.toon)`, an invalid one `fail: outcome invalid: <first failing
# field>`, a failing check `fail: check <cmd> failed`. The validator is
# $GABO_EVAL_GABO, else gabo on PATH. S2 runs (intent 0041, issue #1283) set
# GABO_EVAL_GABO to the head build of gabo, never a released gabo on PATH: a released
# binary without the outcome command fails every run. The coder's PATH starts with
# that build too (intent 0041 S6), so `gabo` in its run is the head build.
set -uo pipefail
shopt -s nullglob

here="$(cd "$(dirname "$0")" && pwd -P)"
set_script="$here/eval-set.sh"

# `case` runs one skill case of evals/skills/ (intent 0049 S9, plan T4); see eval-case.sh.
if [[ "${1:-}" == case ]]; then
  shift
  exec bash "$here/eval-case.sh" "$@"
fi

usage() {
  echo "usage: eval-run.sh run <evals-dir> --head <ref> --config <gabo.yaml> [--repo <dir>] [--config-path <path>]... [--pr <n>] [--engine <claude|codex|opencode|pi|all>[,...]]..." >&2
  exit 2
}

[[ "${1:-}" == run ]] || usage
shift
dir="${1:-}"
[[ -n "$dir" ]] || usage
shift
head_ref=""
config=""
repo="."
pr_number=""
paths=()
engines=()
while (($#)); do
  case "$1" in
    --head)
      head_ref="${2:-}"
      [[ -n "$head_ref" ]] || usage
      shift 2
      ;;
    --pr)
      pr_number="${2:-}"
      [[ "$pr_number" =~ ^[1-9][0-9]*$ ]] || usage
      shift 2
      ;;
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
    --config-path)
      [[ -n "${2:-}" ]] || usage
      paths+=("$2")
      shift 2
      ;;
    --engine)
      [[ -n "${2:-}" ]] || usage
      IFS=, read -r -a sel <<<"$2"
      for e in "${sel[@]}"; do
        case "$e" in
          all) picked=(claude codex opencode pi) ;;
          claude | codex | opencode | pi) picked=("$e") ;;
          *)
            echo "refused --engine: $e is not claude, codex, opencode, pi or all" >&2
            exit 2
            ;;
        esac
        for p in "${picked[@]}"; do
          [[ " ${engines[*]-} " == *" $p "* ]] || engines+=("$p")
        done
      done
      shift 2
      ;;
    *) usage ;;
  esac
done
[[ -n "$head_ref" && -n "$config" ]] || usage
((${#paths[@]} > 0)) || paths=(gabo.yaml .gabo .claude AGENTS.md)
# multi: the engines come from --engine (intent 0040 S1), not runtimes.coder.
multi=0
((${#engines[@]} == 0)) || multi=1
if ((multi)) && [[ -n "$pr_number" ]] && ((${#engines[@]} > 1)); then
  echo "refused --pr: a notice measures one engine; run each engine as its own eval run" >&2
  exit 2
fi

git -C "$repo" rev-parse --git-dir >/dev/null 2>&1 || {
  echo "refused --repo: $repo is not a git repository" >&2
  exit 1
}
head="$(git -C "$repo" rev-parse --verify -q "$head_ref^{commit}")" || {
  echo "refused --head: $head_ref is not a commit" >&2
  exit 1
}

# cfg_value <block> <key>: a value under a top-level block of gabo.yaml, in
# block style, with quotes removed. The same reading as eval-set.sh's cfg_int.
cfg_value() {
  awk -v blk="$1" -v key="$2" '
    /^[^[:space:]#]/ { in_b = ($0 ~ ("^" blk ":[[:space:]]*(#.*)?$")); next }
    in_b && $1 == key":" { print ($2 == "" ? "empty" : $2); exit }
  ' "$config" | tr -d "\"'"
}

# The counts come from eval-set.sh, which validates the config the same way the
# set check does (block style, every bound at least 1).
# The counts and the caps come from eval-set.sh, which validates the config the
# same way the set check does. An unset cap reads as an empty string.
runs="$(bash "$set_script" config runs_per_task --config "$config")" || exit 1
cap_turns="$(bash "$set_script" config turns_per_task_run --config "$config")" || exit 1
cap_runs="$(bash "$set_script" config task_runs_per_eval_run --config "$config")" || exit 1
threshold="$(bash "$set_script" config pass_threshold --config "$config")" || exit 1

if ((multi)); then
  engine="${engines[0]}"
else
  engine="$(cfg_value runtimes coder)"
  case "$engine" in
    "") echo "refused config: runtimes.coder is not set" >&2; exit 1 ;;
    claude | codex | pi | opencode) ;;
    *) echo "refused config: runtimes.coder must be claude, codex, pi or opencode" >&2; exit 1 ;;
  esac
  engines=("$engine")
fi
# The scratch copies need a writable TMPDIR: an invalid one refuses the run before any engine starts.
probe="$(mktemp -d "${TMPDIR:-/tmp}/gabo-eval-run.XXXXXX")" && [[ -d "$probe" ]] && rmdir "$probe" || {
  echo "refused TMPDIR: scratch directory could not be made" >&2
  exit 1
}

set_out="$(bash "$set_script" check "$dir" --config "$config" 2>&1)" || {
  printf '%s\n' "$set_out"
  exit 1
}
accepted_files=()
while IFS= read -r line; do
  [[ "$line" == "accepted "* ]] && accepted_files+=("$dir/${line#accepted }")
done <<<"$set_out"

# The baseline the owner accepted (intent 0030 S6, D2). It sits beside the task
# set, not in it (evals/*.json holds tasks only). The runner reads it and never
# writes it: a baseline is replaced only by the owner's acceptance.
baseline="$dir/baseline/baseline.json"
baseline_commit=""
baseline_passed=""
if [[ -e "$baseline" ]]; then
  jq -e . "$baseline" >/dev/null 2>&1 || {
    echo "refused baseline: not valid JSON" >&2
    exit 1
  }
  bc="$(jq -r 'if type == "object" and (.commit | type) == "string" then .commit else "" end' "$baseline")"
  [[ "$bc" =~ ^[0-9a-f]{40}$ ]] || {
    echo "refused baseline: commit is not a 40-hex commit" >&2
    exit 1
  }
  jq -e '(.tasks | type) == "object"' "$baseline" >/dev/null 2>&1 || {
    echo "refused baseline: tasks must be an object" >&2
    exit 1
  }
  baseline_commit="$bc"
  baseline_passed="$(jq -r '.tasks | to_entries[] | select(.value == "pass") | .key' "$baseline")"
fi

# The changed configuration the run measured: the configuration paths the head
# changes against each accepted task's starting commit, as one list.
changed_cfg=""
for f in "${accepted_files[@]}"; do
  s="$(jq -r '.starting_commit' "$f")"
  git -C "$repo" cat-file -e "$s^{commit}" 2>/dev/null || continue
  changed_cfg+="$(git -C "$repo" diff --name-only "$s" "$head" -- "${paths[@]}")"$'\n'
done
changed_cfg="$(sed '/^$/d' <<<"$changed_cfg" | sort -u | paste -sd, - | sed 's/,/, /g')"
[[ -n "$changed_cfg" ]] || changed_cfg=none

# The run id names this run's report: its memory topic is gabo/eval/<head>/<run id>.
# Intent 0041 S6 (review R3-001): a GABO_EVAL_GABO that is not one executable refuses the run
# before any engine starts; the gabo on PATH is never used in its place.
if [[ -n "${GABO_EVAL_GABO:-}" ]] && ! command -v -- "$GABO_EVAL_GABO" >/dev/null 2>&1; then
  echo "refused GABO_EVAL_GABO: '$GABO_EVAL_GABO' is not one executable gabo" >&2
  exit 1
fi

run_id="eval-$(date -u +%Y%m%dT%H%M%SZ)-$(od -An -N3 -tx1 /dev/urandom | tr -d ' \n')"

scratches=()
# The login copy of the run in progress: an EXIT, INT or TERM removes it (never an empty path).
current_home=""
cleanup_home() {
  [[ -z "$current_home" ]] || { chmod -R u+w "$current_home" 2>/dev/null; rm -rf "$current_home"; }
}
trap cleanup_home EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
run_verdict=""
passing_tasks=0
failures_rec=""
limit="${GABO_EVAL_ENGINE_TIMEOUT:-1800}"
# task_mode: the instruction every engine gets after the task input, so a coder performs
# the task in its working tree instead of answering in chat (intent 0040, #1218).
# Go builds in a tree with no git metadata fail VCS stamping; the checks and engines build without it.
export GOFLAGS="${GOFLAGS:+$GOFLAGS }-buildvcs=false"
task_mode="Task mode: this is a non-interactive run in the working directory. Do the task above by changing the files here, not only by describing the change. Do not run gabo init, gabo sync, gabo setup or gabo upgrade, and write nothing outside this directory. Check each acceptance criterion of the task with a command in this directory before you report; a criterion you did not check is not done. Your final message is the full report, written after all work and checks are finished. Write your outcome object as one TOON object (the methodology report block below) to the file gabo-outcome.toon at the root of this directory, with one spec entry for each S# of the task, and run gabo outcome validate gabo-outcome.toon until it exits 0; the run is judged on that file. This task is an eval case with no pull request: write pr null, status HANDED and the reason in no_pr; head_sha is then optional. A .gitignore entry written with a leading slash (/gabo.local.yaml) already counts as present: do not add a second line for it. If two requirements of the task seem to conflict, satisfy both, and check each criterion with its literal scenario (the exact files and commands the criterion names) before you report."

# run_bounded <cmd...>: the command under timeout(1) when it exists.
run_bounded() {
  if command -v timeout >/dev/null 2>&1; then
    timeout "$limit" "$@"
  else
    "$@"
  fi
}

# engine_auth_files <engine>: the login and config files of one engine, relative to HOME.
# Only these are copied into the run's temporary HOME; nothing else of the owner's is read.
engine_auth_files() {
  case "$1" in
    claude) printf '%s\n' .claude.json .claude/.credentials.json .claude/settings.json ;;
    codex) printf '%s\n' .codex/auth.json .codex/config.toml ;;
    # only the two login files the owner authorized; the session database is never copied
    opencode) printf '%s\n' .local/share/opencode/account.json .local/share/opencode/mcp-auth.json ;;
    pi) printf '%s\n' .pi/agent/auth.json .pi/agent/settings.json .pi/agent/models.json ;;
  esac
}

# prepare_home <engine> <home>: a copy of the engine's files from the owner's HOME, so
# the run logs in without linking to the owner's files. The copy is removed with the scratch.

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

# isolate_vars <home>: HOME and the tool directories of one run live under <home>, never
# under the owner's HOME, XDG or Go directories (intent 0040 S1, issue #1218).
isolate_vars() {
  local h="$1"
  unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_STATE_HOME XDG_CACHE_HOME CODEX_HOME CLAUDE_CONFIG_DIR OPENCODE_CONFIG_DIR OPENCODE_CONFIG PI_CODING_AGENT_DIR
  export HOME="$h" GOPATH="$h/go" GOMODCACHE="$h/go/pkg/mod" GOCACHE="$h/.cache/go-build"
}

# model_args <engine>: the model and provider the owner set for this engine's coder role in
# gabo config, read from the main checkout so its gabo.local.yaml counts. Each value is passed
# to the engine explicitly; an empty one passes nothing and the engine's own default is used.
# Sets model_flags (the engine's flags), run_model, run_provider and model_desc (the run line).
model_args() {
  local engine="$1" root model provider passed
  root="$(dirname "$(git -C "$repo" rev-parse --path-format=absolute --git-common-dir 2>/dev/null)" 2>/dev/null)"
  model="$(cd "$root" 2>/dev/null && gabo config show "models.$engine.coder" 2>/dev/null | cut -f2)"
  provider="$(cd "$root" 2>/dev/null && gabo config show "provider.$engine.coder" 2>/dev/null | cut -f2)"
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
  model_desc="engine $engine, model ${model:-default}, provider ${provider:-default}, effort default"
  [[ "$engine" != codex ]] || model_desc+=", tier default"
  model_desc+="; passed: ${passed:-nothing}"
}

# engine_run <engine> <tree> <prompt> <log> <gh-config>: one coder run in the
# tree. The GitHub tokens (github.com and enterprise) and the SSH agent socket
# are removed from the environment and gh reads an empty config directory, so
# the engine cannot reach the owner's gh login through them. This is not a
# sandbox: the engine keeps the owner's HOME and filesystem access. claude gets
# the turn cap as --max-turns when eval.cap.turns_per_task_run is set.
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

# outcome_gate <task-file> <tree>: the reason the coder's outcome object fails
# the report gate, nothing when it passes. The object is gabo-outcome.toon at the
# tree root; gabo outcome validate is its only reader (intent 0040 S27 point 3):
# each S# of the task's spec_refs is passed as --spec, so each needs its entry.
# A validator that is missing or lacks the outcome command is named, never a pass.
outcome_gate() {
  local file="$1" tree="$2" f="$2/gabo-outcome.toon" bin="${GABO_EVAL_GABO:-gabo}" out rc s field
  local -a specs=()
  [[ -f "$f" ]] || {
    echo "outcome object missing (gabo-outcome.toon)"
    return 0
  }
  while IFS= read -r s; do specs+=(--spec "$s"); done < <(jq -r '.spec_refs[]' "$file")
  rc=0
  out="$("$bin" outcome validate ${specs[@]+"${specs[@]}"} "$f" 2>&1)" || rc=$?
  ((rc == 0)) && return 0
  if ((rc == 126 || rc == 127)) || grep -q 'unknown command "outcome"' <<<"$out"; then
    echo "outcome validator not available ($bin outcome validate)"
    return 0
  fi
  # The first field under "invalid worker outcome:" (the validator's own list);
  # a cobra error without that list (decode json) is its Error line, never the
  # usage text that follows it.
  field="$(awk '/invalid worker outcome:/ { p = 1; next } p && /^  [^ ]/ { sub(/^  /, ""); print; exit } { p = 0 }' <<<"$out")"
  [[ -n "$field" ]] || field="$(sed -n 's/^Error: //p' <<<"$out" | head -1)"
  echo "outcome invalid: ${field:-exit $rc}"
}

# one_line <script>: an outcome check as one report line, its lines joined by
# ` ; `. A check is a script of several lines, run whole (intent 0030 S1, T18).
one_line() {
  awk 'NR > 1 { printf " ; " } { printf "%s", $0 } END { print "" }' <<<"${1%$'\n'}"
}

# report_format <tree>: the coder's methodology report block, read from the tree
# under test (its gabo-coder skill, after the head configuration is applied), so
# the engine writes the report the catalog under test asks for (intent 0030 S5,
# T18). Nothing when the tree has no such block: the report gate then fails.
report_format() {
  local f="$1/.gabo/skills/gabo-coder/SKILL.md"
  [[ -f "$f" ]] || return 0
  awk '/^### Methodology report block/ { p = 1 } /^DONE carries/ { p = 0 } p' "$f"
}

# start_repo <tree> <start>: makes the copied start tree a git repository with one
# commit (intent 0041, issue #1283), so a coder can read head_sha. The author, the
# dates and the template are fixed, no hook runs and the commit is not signed. The
# head configuration is applied after it, as uncommitted changes.
start_repo() {
  local tree="$1" start="$2"
  git -C "$tree" init -q --template= || return 1
  # --force stages a file the start commit tracks even when a .gitignore names it; the
  # excludesFile of the user's git config must not drop any file either (intent 0041, #1285).
  git -C "$tree" -c core.excludesFile=/dev/null add -A --force || return 1
  GIT_AUTHOR_NAME=gabo-eval GIT_AUTHOR_EMAIL=eval@example.invalid \
    GIT_COMMITTER_NAME=gabo-eval GIT_COMMITTER_EMAIL=eval@example.invalid \
    GIT_AUTHOR_DATE=2026-01-01T00:00:00+00:00 GIT_COMMITTER_DATE=2026-01-01T00:00:00+00:00 \
    git -C "$tree" -c core.hooksPath=/dev/null -c commit.gpgSign=false commit -q --allow-empty -m "chore: eval start tree $start"
}

# run_one <task-file> <id> <starting-commit> <run-no> <task-input>: one run in a
# fresh scratch copy. Prints the run line and one line per outcome check, and
# returns 0 only when the run passes. A check that did not run is `not run`.
# The run's reason, when it fails, is left in run_why. run_verdict is pass, fail,
# or cut (a turn cap stopped the engine: the run is not run and no check runs).
run_one() {
  local file="$1" id="$2" start="$3" n="$4" input="$5"
  model_args "$engine"
  local scratch tree reason="" ecode=0 checks_ok=1 verdict why="" check_why="" gap="" c rc detail="" nr turn_cut=0 fmt
  local -a checks
  # Each outcome check is one script, possibly several lines: read the
  # NUL-delimited scripts whole, never line by line (the first baseline failed
  # because every line of a script ran alone, with its variables unset).
  checks=()
  while IFS= read -r -d '' c; do checks+=("$c"); done < <(jq -j '.outcome_checks[] | ., "\u0000"' "$file")
  # An empty scratch would make every path below start at the root: "$scratch/home" is /home.
  scratch="$(mktemp -d "${TMPDIR:-/tmp}/gabo-eval-run.XXXXXX")" && [[ -n "$scratch" && -d "$scratch" ]] || {
    echo "refused TMPDIR: scratch directory could not be made" >&2
    exit 1
  }
  scratches+=("$scratch")
  tree="$scratch/tree"
  mkdir -p "$tree" "$scratch/gh-config"

  if ! git -C "$repo" cat-file -e "$start^{commit}" 2>/dev/null; then
    reason="starting commit not in repository"
  elif ! git -C "$repo" archive "$start" | tar -x -C "$tree"; then
    reason="starting commit could not be copied"
  elif ! start_repo "$tree" "$start"; then
    reason="starting tree could not be committed"
  elif ! git -C "$repo" diff --no-color --no-ext-diff --no-textconv --binary "$start" "$head" -- "${paths[@]}" >"$scratch/head-config.patch"; then
    reason="head configuration could not be read"
  elif [[ -s "$scratch/head-config.patch" ]] && ! (cd "$tree" && GIT_CEILING_DIRECTORIES="$scratch" git apply --whitespace=nowarn "$scratch/head-config.patch") 2>"$scratch/apply.log"; then
    reason="head configuration does not apply"
  fi

  if [[ -z "$reason" ]]; then
    printf '%s\n' "$input" >"$scratch/prompt.txt"
    printf '\n%s\n' "$task_mode" >>"$scratch/prompt.txt"
    fmt="$(report_format "$tree")"
    if [[ -n "$fmt" ]]; then printf '\n%s\n' "$fmt" >>"$scratch/prompt.txt"; fi
    if [[ -n "$cap_turns" && "$engine" != claude ]]; then
      printf 'Turn limit for this run: %s turns. Stop and report at this limit.\n' "$cap_turns" >>"$scratch/prompt.txt"
    fi
    current_home="$scratch/home"
    prepare_home "$engine" "$scratch/home"
    engine_run "$engine" "$tree" "$scratch/prompt.txt" "$scratch/engine.log" "$scratch/gh-config" || ecode=$?
    if [[ -n "$cap_turns" && "$engine" == claude ]] && grep -Eq '^Error: Reached max turns' "$scratch/engine.log"; then
      turn_cut=1
    fi
    if ((turn_cut == 0)); then
      for c in "${checks[@]}"; do
        rc=0
        # The check step runs as CI does (intent 0041, issue #1283): the reviewer link is
        # user-level, and gabo check skips it only when CI is set. CI is set for this subshell only.
        (cd "$tree" && unset GH_TOKEN GITHUB_TOKEN GH_ENTERPRISE_TOKEN GITHUB_ENTERPRISE_TOKEN SSH_AUTH_SOCK && export GH_CONFIG_DIR="$scratch/gh-config" && isolate_vars "$scratch/home" && export CI=1 && run_bounded bash -c "$c") >>"$scratch/checks.log" 2>&1 || rc=$?
        if ((rc == 0)); then
          detail+="    check: $(one_line "$c"): pass (exit 0)"$'\n'
        else
          detail+="    check: $(one_line "$c"): fail (exit $rc)"$'\n'
          checks_ok=0
          [[ -n "$check_why" ]] || check_why="check $(one_line "$c") failed (exit $rc)"
        fi
      done
    fi
  else
    nr="$reason"
    for c in "${checks[@]}"; do
      detail+="    check: $(one_line "$c"): not run ($nr)"$'\n'
    done
  fi

  chmod -R u+w "$scratch/home" 2>/dev/null
  rm -rf "$scratch/home"
  current_home=""
  if ((turn_cut)); then
    run_verdict=cut
    run_why="cap eval.cap.turns_per_task_run"
    for c in "${checks[@]}"; do
      detail+="    check: $(one_line "$c"): not run (cap eval.cap.turns_per_task_run)"$'\n'
    done
    printf '%s\n' cut >"$scratch/result"
    printf '  run %s: not run: cap eval.cap.turns_per_task_run (scratch %s)\n' "$n" "$scratch"
    printf '%s' "$detail"
    return 1
  fi

  verdict=pass
  if [[ -n "$reason" ]]; then
    verdict=fail
    why="$reason"
  elif ((ecode != 0)); then
    verdict=fail
    why="engine exit $ecode"
    if ((ecode == 124)); then why+=" (timeout after $limit s)"; fi
  elif ((checks_ok == 0)); then
    verdict=fail
    why="$check_why"
  else
    gap="$(outcome_gate "$file" "$tree")"
    if [[ -n "$gap" ]]; then
      verdict=fail
      why="$gap"
    fi
  fi
  printf '%s\n' "$verdict" >"$scratch/result"
  run_verdict="$verdict"
  run_why="$why"
  if [[ "$verdict" == pass ]]; then
    printf '  run %s: pass (scratch %s; %s)\n' "$n" "$scratch" "$model_desc"
  else
    printf '  run %s: fail: %s (scratch %s; %s)\n' "$n" "$why" "$scratch" "$model_desc"
  fi
  printf '%s' "$detail"
  [[ "$verdict" == pass ]]
}

# report_caps: the cap lines of the report (intent 0030 S8, intent 0020 S7 and
# D2). A turn cap is enforced by the engine where the engine documents one, and
# advisory elsewhere; opencode documents one, but this runner writes none for it.
report_caps() {
  local kind
  case "$engine" in
    claude) kind="enforced by the engine (claude --max-turns)" ;;
    opencode) kind="advisory here (intent 0020 documents an engine cap for opencode; this runner writes none)" ;;
    *) kind="advisory (the launch input carries the limit)" ;;
  esac
  if [[ -z "$cap_turns" && -z "$cap_runs" ]]; then
    echo "cap: none set"
  fi
  [[ -z "$cap_turns" ]] || echo "cap: eval.cap.turns_per_task_run $cap_turns: $kind"
  [[ -z "$cap_runs" ]] || echo "cap: eval.cap.task_runs_per_eval_run $cap_runs: enforced by the runner"
  if [[ -n "$cap_turns" ]]; then
    echo "cap per engine: claude enforced by the engine; opencode advisory here; codex advisory; pi advisory"
  fi
  echo "cap rule: intent 0020 (S7, D2): a turn cap is enforced by the engine where the engine documents one, advisory elsewhere"
  echo "spend is not capped by gabo"
  echo "engine timeout: $limit s per run (GABO_EVAL_ENGINE_TIMEOUT)"
}

# report_moved: each task that passed on the baseline and fails now, one line with
# its failed check and what was observed (intent 0030 S7). Without a baseline the
# comparison is not made, and the report says so.
report_moved() {
  local id why moved=0
  if [[ -z "$baseline_commit" ]]; then
    echo "moved from pass to fail: not compared (baseline: none)"
    return 0
  fi
  while IFS=$'\t' read -r id why; do
    [[ -n "$id" ]] || continue
    if grep -qxF -- "$id" <<<"$baseline_passed"; then
      echo "moved from pass to fail: $id: $why"
      moved=1
      moved_tasks=$((moved_tasks + 1))
    fi
  done <<<"$failures_rec"
  ((moved)) || echo "moved from pass to fail: none"
}

# post_notice: the notice on the PR (intent 0030 S9, D6, PD4, PD5), with --pr only.
# It prints one `notice:` line for every outcome. The body is written under a
# mktemp scratch that the parent removes; gh runs from the repository, as the
# owner's login, and the PR's comments are read before and after each post.
post_notice() {
  local pr_head comments what marker body_file dir login below=0 drop=0
  [[ -n "$pr_number" ]] || return 0
  if [[ -n "$paused" ]]; then
    echo "notice: none (paused run: a notice is posted only for a complete run)"
    return 0
  fi
  if [[ -z "$baseline_commit" ]]; then
    echo "notice: none (baseline: none; no notice before the owner accepts a baseline, S6)"
    return 0
  fi
  pr_head="$(cd "$repo" && gh pr view "$pr_number" --json headRefOid --jq .headRefOid 2>/dev/null)" || pr_head=""
  if [[ -z "$pr_head" ]]; then
    echo "notice: not posted: could not read PR #$pr_number"
    notice_failed=1
    return 0
  fi
  if [[ "$pr_head" != "$head" ]]; then
    echo "notice: not posted: PR #$pr_number head is $pr_head, the run measured $head"
    notice_failed=1
    return 0
  fi
  # Only comments by the authenticated login count (fix round 1): another
  # commenter's text never blocks a notice, earns a cleared marker or is read back.
  login="$(cd "$repo" && gh api user --jq .login 2>/dev/null)" || login=""
  if [[ -z "$login" ]]; then
    echo "notice: not posted: could not read the authenticated login"
    notice_failed=1
    return 0
  fi
  comments="$(pr_comment_bodies "$pr_number" "$login")" || {
    echo "notice: not posted: could not read the PR comments"
    notice_failed=1
    return 0
  }
  if [[ -z "$threshold" ]] || awk -v a="$passing_tasks" -v b="$total_tasks" -v t="$threshold" 'BEGIN { exit !(a / b < t) }'; then
    below=1
  fi
  # Intent 0040 S2 (T3): a task that passed on the accepted baseline and fails now
  # (a moved from pass to fail line) is a drop below the baseline; it gets the
  # same notice, so the merge hold of intent 0030 S10 holds it too.
  ((moved_tasks == 0)) || drop=1
  if ((below || drop)); then
    what="notice"
    marker="<!-- gabo-eval-notice sha=$head -->"
    if grep -Fq -- "$marker" <<<"$comments"; then
      echo "notice: already posted for head $head"
      return 0
    fi
  else
    # Conservative rule (fix round 1, for T8): a cleared marker only clears an
    # earlier head's notice. It is never posted on a head that carries its own notice.
    what="cleared marker"
    marker="<!-- gabo-eval-cleared sha=$head -->"
    if grep -Fq -- "$marker" <<<"$comments"; then
      echo "notice: cleared marker already posted for head $head"
      return 0
    fi
    if grep -Fq -- "<!-- gabo-eval-notice sha=$head -->" <<<"$comments"; then
      echo "notice: none (head $head already carries a notice; no cleared marker for it)"
      return 0
    fi
    if ! grep -Fq -- "<!-- gabo-eval-notice sha=" <<<"$comments"; then
      echo "notice: none (at or above the threshold; no notice on PR #$pr_number)"
      return 0
    fi
  fi

  dir="$(mktemp -d "${TMPDIR:-/tmp}/gabo-eval-notice.XXXXXX")"
  scratches+=("$dir")
  body_file="$dir/body.md"
  {
    echo "$marker"
    if [[ -z "$threshold" ]]; then
      echo "Eval run with no threshold set on this head (intent 0030 S9, PD4): a person merges this PR; the automatic merge is held."
    elif ((below)); then
      echo "Eval run below the threshold on this head (intent 0030 S9): a person merges this PR; the automatic merge is held."
    elif ((drop)); then
      echo "Eval run below the baseline on this head (intent 0040 S2): a task that passed on the accepted baseline fails now; a person merges this PR; the automatic merge is held."
    else
      echo "Eval run at or above the threshold on this head (intent 0030 S9, PD5): the hold of the earlier notice ends for this head."
    fi
    echo
    echo "head: $head"
    echo "run id: $run_id"
    echo "memory topic: gabo/eval/$head/$run_id"
    echo "engine: $engine"
    echo "runs per task: $runs"
    echo "pass rate: $pass_rate ($passing_tasks of $total_tasks tasks)"
    if [[ -n "$threshold" ]]; then echo "threshold: $threshold"; else echo "threshold: not set"; fi
    if ((below || drop)); then
      echo "failed tasks:"
      if [[ -n "$failures_rec" ]]; then
        while IFS=$'\t' read -r id why; do
          [[ -n "$id" ]] && echo "- $id: $why"
        done <<<"$failures_rec"
      else
        echo "- none (the threshold is not set)"
      fi
    fi
  } >"$body_file"

  if ! (cd "$repo" && gh pr comment "$pr_number" --body-file "$body_file" >/dev/null 2>&1); then
    echo "notice: not posted: gh could not post the comment"
    notice_failed=1
    return 0
  fi
  comments="$(pr_comment_bodies "$pr_number" "$login")" || comments=""
  if ! grep -Fq -- "$marker" <<<"$comments"; then
    echo "notice: posted $what on PR #$pr_number for head $head, but the read back does not show it"
    notice_failed=1
    return 0
  fi
  echo "notice: posted $what on PR #$pr_number for head $head"
}

# pr_comment_bodies <pr> <login>: the bodies of the PR's comments written by the
# authenticated login, one comment after the other, read from the repository (gh
# resolves the owner and repo from it). Other commenters' text is never returned.
pr_comment_bodies() {
  (cd "$repo" && gh api --paginate "repos/{owner}/{repo}/issues/$1/comments" 2>/dev/null) |
    jq -rs --arg u "$2" 'add // [] | .[] | select(.user.login == $u) | .body'
}

# run_set: one eval run of the accepted set on $engine. It prints the task lines
# and leaves its counts in failed_tasks, anyfail, passing_tasks, total_tasks,
# not_run_tasks, paused, failures_rec and case_rec (one line per case: id, runs
# passed, runs per task, or the cap that cut it).
run_set() {
  local f id start input passed run_fails first_why stop_cap note n task_runs=0
  failed_tasks=0
  anyfail=0
  passing_tasks=0
  total_tasks=0
  not_run_tasks=0
  paused=""
  failures_rec=""
  case_rec=""
  for f in "${accepted_files[@]}"; do
    total_tasks=$((total_tasks + 1))
    id="$(jq -r '.id' "$f")"
    start="$(jq -r '.starting_commit' "$f")"
    input="$(jq -r '.task_input' "$f")"
    if [[ -z "$paused" && -n "$cap_runs" ]] && ((task_runs >= cap_runs)); then
      paused="eval.cap.task_runs_per_eval_run"
    fi
    if [[ -n "$paused" ]]; then
      echo "task $id: not run: cap $paused"
      not_run_tasks=$((not_run_tasks + 1))
      case_rec+="$id"$'\t'"cap $paused"$'\n'
      continue
    fi
    echo "task $id: starting $start"
    passed=0
    run_fails=0
    first_why=""
    stop_cap=""
    for ((n = 1; n <= runs; n++)); do
      if [[ -n "$cap_runs" ]] && ((task_runs >= cap_runs)); then
        stop_cap="eval.cap.task_runs_per_eval_run"
        break
      fi
      task_runs=$((task_runs + 1))
      if run_one "$f" "$id" "$start" "$n" "$input"; then
        passed=$((passed + 1))
      elif [[ "$run_verdict" == cut ]]; then
        stop_cap="eval.cap.turns_per_task_run"
        break
      else
        run_fails=$((run_fails + 1))
        [[ -n "$first_why" ]] || first_why="$run_why"
      fi
    done
    anyfail=$((anyfail + run_fails))
    if [[ -n "$stop_cap" ]]; then
      paused="$stop_cap"
      note=""
      ((run_fails == 0)) || note=" (a run before the cap failed)"
      echo "task $id: not run: cap $stop_cap$note"
      not_run_tasks=$((not_run_tasks + 1))
      case_rec+="$id"$'\t'"cap $stop_cap"$'\n'
    elif ((passed == runs)); then
      passing_tasks=$((passing_tasks + 1))
      echo "task $id: pass ($passed of $runs runs)"
      case_rec+="$id"$'\t'"$passed"$'\n'
    else
      echo "task $id: fail ($passed of $runs runs): $first_why"
      failed_tasks=$((failed_tasks + 1))
      failures_rec+="$id"$'\t'"$first_why"$'\n'
      case_rec+="$id"$'\t'"$passed"$'\n'
    fi
  done
}

# report_totals: the count and pass rate lines of one eval run (none when paused).
report_totals() {
  if [[ -n "$paused" ]]; then
    echo "tasks: $total_tasks, failing: $failed_tasks, not run: $not_run_tasks"
  else
    pass_rate="$(awk -v a="$passing_tasks" -v b="$total_tasks" 'BEGIN { printf "%.2f", a / b }')"
    echo "tasks: $total_tasks, failing: $failed_tasks"
    echo "pass rate: $pass_rate ($passing_tasks of $total_tasks tasks)"
  fi
}

# report_cases: the pass rate of each case on $engine (intent 0040 S1): the runs
# that passed out of eval.runs_per_task, or the cap that cut the case.
report_cases() {
  local id got
  while IFS=$'\t' read -r id got; do
    [[ -n "$id" ]] || continue
    if [[ "$got" == cap* ]]; then
      echo "case $id on $engine: not run: $got"
    else
      echo "case $id on $engine: pass rate $(awk -v a="$got" -v b="$runs" 'BEGIN { printf "%.2f", a / b }') ($got of $runs runs)"
    fi
  done <<<"$case_rec"
}

engine_label() {
  if [[ -n "${GABO_EVAL_ENGINE_CMD:-}" ]]; then
    echo "$engine (fake command: GABO_EVAL_ENGINE_CMD)"
  else
    echo "$engine"
  fi
}

echo "eval-run: head $head"
echo "run id: $run_id"
echo "memory topic: gabo/eval/$head/$run_id"
echo "changed configuration: $changed_cfg"
if ((multi)); then
  echo "engines: $(printf '%s\n' "${engines[@]}" | paste -sd, - | sed 's/,/, /g')"
else
  echo "engine: $(engine_label)"
fi
echo "runs per task: $runs"
if [[ -n "$threshold" ]]; then
  echo "threshold: $threshold"
else
  echo "threshold: not set"
fi
if [[ -n "$baseline_commit" ]]; then
  echo "baseline: $baseline at commit $baseline_commit"
else
  echo "baseline: none"
fi

notice_failed=0
# moved_tasks counts the tasks that passed on the baseline and fail now, over every
# engine that ran: report_moved adds to it per engine and post_notice reads it once
# after the engine loop, so a drop on any engine reaches the notice (intent 0040 S2).
moved_tasks=0
total_fail=0
any_paused=0
if ((multi)); then
  # Each engine is its own eval run (intent 0040 S1, D1). An engine whose binary
  # is missing is not run and not counted; the fake command replaces every binary.
  summary=""
  ran=0
  for engine in "${engines[@]}"; do
    if [[ -z "${GABO_EVAL_ENGINE_CMD:-}" ]] && ! command -v "$engine" >/dev/null 2>&1; then
      echo "engine $engine: not run: $engine not found on PATH"
      summary+="engine $engine: not run: $engine not found on PATH"$'\n'
      continue
    fi
    ran=1
    echo "engine: $(engine_label)"
    report_caps
    run_set
    report_totals
    report_cases
    report_moved
    total_fail=$((total_fail + failed_tasks + anyfail))
    if [[ -n "$paused" ]]; then
      any_paused=1
      echo "status: engine $engine paused by cap $paused; the tasks marked not run were cut or not started"
      summary+="engine $engine: paused by cap $paused"$'\n'
    else
      summary+="engine $engine: pass rate $pass_rate ($passing_tasks of $total_tasks cases)"$'\n'
    fi
  done
  echo "pass rate per engine:"
  printf '%s' "$summary"
  if [[ -n "$pr_number" ]] && ((ran == 0)); then
    echo "notice: none (engine $engine not run: a notice is posted only for a run)"
  else
    post_notice
  fi
  ((any_paused == 0)) || echo "continue or stop?"
else
  report_caps
  run_set
  report_totals
  report_moved
  post_notice
  total_fail=$((failed_tasks + anyfail))
  if [[ -n "$paused" ]]; then
    any_paused=1
    echo "status: paused by cap $paused; the tasks marked not run were cut or not started"
    echo "continue or stop?"
  fi
fi
echo "scratch copies, kept for the parent to remove:"
for s in "${scratches[@]}"; do
  echo "  $s"
done
if ((total_fail > 0 || notice_failed > 0)); then exit 1; fi
if ((any_paused)); then exit 3; fi
exit 0
