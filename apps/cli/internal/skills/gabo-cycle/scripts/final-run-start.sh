#!/usr/bin/env bash
# final-run-start.sh [--product DIR] [--model NAME] [--timeout SECONDS] <engine> <proof.md> <docs-dir> <how-to-open.md> <prompt-file>
#
# Starts one final-run agent (intent 0049 T31, S11) inside bubblewrap (bwrap).
# What it proves, and only that: the run has its own process namespace, so no
# process outside it is visible (no /proc of the starter or of its ancestors);
# the system folders are read-only; the owner's home and /tmp are empty, and
# only the engine's program folder (from the real path of its binary), the one
# login file of the engine, the input folder and the temporary home are bound
# back; the run gets only the variables set here; descriptors above 2 are
# closed; the run stops at its time limit (default 3600 seconds) or on TERM.
# It does not prove more: the network is kept, the engine's own tools run with
# the rights of the run, and a token refresh writes to the owner's login file,
# as in a normal session (the login is bound, not copied).
# Without bwrap, or when bwrap cannot start here, the run is not started:
# "not run: <engine> cannot hide the owner's files on this machine (bwrap)".
#
# Prints "input: <folder>" and "answer: <file>" when the engine gave an answer.
# Any other result prints "not run: <engine> <reason>" and exits 3; refused input
# exits 2. The temporary home is removed on every exit; the input and the answer stay.
set -euo pipefail

# Close every descriptor above 2 before anything else runs.
for fdpath in /proc/$$/fd/*; do
  fdnum=${fdpath##*/}
  if [[ "${fdnum}" =~ ^[0-9]+$ ]] && (( fdnum > 2 )); then
    eval "exec ${fdnum}>&-"
  fi
done

# Run again with a clean environment, so that the starter's own environment
# holds none of the variables of the caller.
if [[ "${FINAL_RUN_CLEAN:-}" != "$$" ]]; then
  exec env -i PATH="$PATH" HOME="${HOME:-}" TMPDIR="${TMPDIR:-/tmp}" FINAL_RUN_CLEAN="$$" bash "$0" "$@"
fi

usage() {
  echo "usage: final-run-start.sh [--product DIR] [--model NAME] [--timeout SECONDS] <claude|codex|opencode|pi> <proof.md> <docs-dir> <how-to-open.md> <prompt-file>" >&2
  exit 2
}
refuse() {
  echo "refused: $1" >&2
  exit 2
}
not_run() {
  echo "not run: $engine $*"
  exit 3
}

tmp_base=""
work=""
child=""
product=""
model=""
limit=3600
while [[ $# -gt 0 ]]; do
  case "$1" in
    --product) [[ $# -ge 2 ]] || usage; product="$2"; shift 2 ;;
    --model) [[ $# -ge 2 ]] || usage; model="$2"; shift 2 ;;
    --timeout) [[ $# -ge 2 ]] || usage; limit="$2"; shift 2 ;;
    --) shift; break ;;
    -*) usage ;;
    *) break ;;
  esac
done
[[ $# -eq 5 ]] || usage
engine="$1"
proof_arg="$2"
docs_arg="$3"
howto_arg="$4"
prompt_arg="$5"

[[ "$limit" =~ ^[1-9][0-9]*$ ]] || usage
[[ -z "$model" || "$model" =~ ^[A-Za-z0-9._:/-]+$ ]] || usage

case "$engine" in
  claude | codex | pi | opencode) ;;
  *) echo "not run: unknown engine $engine"; exit 2 ;;
esac

# Every path is checked on its own name and made absolute before any use.
[[ -f "$proof_arg" && ! -L "$(realpath -m -s -- "$proof_arg")" && "$(basename -- "$proof_arg")" == "proof.md" ]] || refuse "the proof document must be a regular file named proof.md"
docs_plain="$(realpath -m -s -- "$docs_arg")"
[[ -d "$docs_arg" && ! -L "$docs_plain" ]] || refuse "the docs folder must be a folder, not a link"
[[ -f "$howto_arg" && ! -L "$(realpath -m -s -- "$howto_arg")" ]] || refuse "how to open the product must be a regular file"
[[ -f "$prompt_arg" && ! -L "$(realpath -m -s -- "$prompt_arg")" ]] || refuse "the prompt must be a regular file"
proof="$(realpath -e -- "$proof_arg")"
docs="$(realpath -e -- "$docs_arg")"
howto="$(realpath -e -- "$howto_arg")"
prompt_file="$(realpath -e -- "$prompt_arg")"

# Nothing that is a link, hidden, internal (plan, spec, reports, outcomes) or special enters the input.
check_tree() {
  local bad names
  if [[ "${3:-}" == product ]]; then
    names=(-iname 'plan.md' -o -iname 'spec.md' -o -iname '*.toon')
  else
    names=(-iname 'plan*' -o -iname 'spec*' -o -iname '*report*' -o -iname '*outcome*' -o -iname '*coder*' -o -iname '*.toon')
  fi
  if ! bad="$(find "$1" -mindepth 1 \( -type l -o -name '.*' -o "${names[@]}" -o \( ! -type f ! -type d \) \) -print -quit 2> /dev/null)"; then
    refuse "$2 cannot be read completely"
  fi
  if [[ -n "$bad" ]]; then
    refuse "$2 holds a link, a hidden file or an internal file (${bad#"$1"/})"
  fi
}
check_name() {
  case "$(basename -- "$1")" in
    .* | plan* | Plan* | PLAN* | spec* | Spec* | *report* | *Report* | *outcome* | *Outcome* | *coder* | *Coder* | *.toon) refuse "$2 has an internal or hidden name" ;;
  esac
}
check_name "$proof_arg" "the proof document"
check_name "$howto_arg" "how to open the product"
check_name "$prompt_arg" "the prompt"
check_tree "$docs" "the docs folder"
if [[ -n "$product" ]]; then
  product_plain="$(realpath -m -s -- "$product")"
  [[ -d "$product" && ! -L "$product_plain" ]] || refuse "the product folder must be a folder, not a link"
  product="$(realpath -e -- "$product")"
  check_tree "$product" "the product folder" product
fi

tmp_base="$(realpath -e -- "${TMPDIR:-/tmp}" 2> /dev/null || true)"
[[ "${TMPDIR:-/tmp}" == /* ]] || refuse "TMPDIR must be an absolute path"
[[ -n "$tmp_base" && -d "$tmp_base" ]] || refuse "TMPDIR must be an existing folder"

cleanup() {
  local code="$1"
  trap - EXIT INT TERM HUP
  if [[ -n "$child" ]]; then
    kill -TERM "$child" 2> /dev/null || true
    wait "$child" 2> /dev/null || true
  fi
  if [[ -n "$work" && "$work" == "$tmp_base"/gabo-final-run.* && -d "$work/home" ]]; then
    rm -rf -- "$work/home"
  fi
  exit "$code"
}
trap 'cleanup $?' EXIT
trap 'cleanup 129' HUP
trap 'cleanup 130' INT
trap 'cleanup 143' TERM

owner_home="$(realpath -e -- "${HOME:?HOME is not set}")"

# The bwrap base: the system read-only, an empty /tmp, a private process namespace.
base=(--die-with-parent --new-session --unshare-pid --proc /proc --dev /dev --ro-bind /usr /usr --tmpfs /tmp)
for d in bin sbin lib lib64; do
  if [[ -L "/$d" ]]; then
    base+=(--symlink "$(readlink "/$d")" "/$d")
  elif [[ -d "/$d" ]]; then
    base+=(--ro-bind "/$d" "/$d")
  fi
done
[[ -d /etc ]] && base+=(--ro-bind /etc /etc)
[[ -d /run/systemd/resolve ]] && base+=(--ro-bind /run/systemd/resolve /run/systemd/resolve)

command -v bwrap > /dev/null 2>&1 || not_run "cannot hide the owner's files on this machine (bwrap)"
bwrap "${base[@]}" -- /usr/bin/true > /dev/null 2>&1 || not_run "cannot hide the owner's files on this machine (bwrap)"

command -v "$engine" > /dev/null 2>&1 || not_run "not available (no $engine on PATH)"
real_bin="$(realpath -e -- "$(command -v "$engine")")"
bin_dir="$(dirname -- "$real_bin")"
[[ "$bin_dir" != "/" && "$bin_dir" != "$owner_home" ]] || not_run "keeps its program in the owner home root, which cannot be bound"

login_rel=""
login_src=""
case "$engine" in
  claude) login_rel=".claude/.credentials.json" ;;
  codex) login_rel=".codex/auth.json" ;;
  pi) login_rel=".pi/agent/auth.json" ;;
  opencode) not_run "keeps its login in the owner database, which a run cannot use without its sessions" ;;
esac
login_src="$owner_home/$login_rel"
[[ -f "$login_src" ]] || not_run "has no login of its own in the owner's home"
login_real="$(realpath -e -- "$login_src")"

work="$(mktemp -d "$tmp_base/gabo-final-run.XXXXXX")"
home_run="$work/home"
input="$work/input"
answer="$work/answer.txt"
mkdir -p "$home_run/$(dirname -- "$login_rel")" "$input"
: > "$home_run/$login_rel"

cp -- "$proof" "$input/proof.md" || not_run "could not copy the proof document into the input"
cp -R -- "$docs" "$input/docs" || not_run "could not copy the docs into the input"
cp -- "$howto" "$input/how-to-open.md" || not_run "could not copy how to open the product into the input"
if [[ -n "$product" ]]; then
  cp -R -- "$product" "$input/product" || not_run "could not copy the product folder into the input"
fi
prompt="$(cat -- "$prompt_file")" || not_run "could not read the prompt"

args=()
case "$engine" in
  claude)
    args=(-p "$prompt" --output-format text --allowedTools "Bash,Read,Write,Edit,Grep,Glob")
    [[ -z "$model" ]] || args+=(--model "$model")
    ;;
  codex)
    args=(exec --skip-git-repo-check -s workspace-write -C "$input")
    [[ -z "$model" ]] || args+=(-m "$model")
    args+=("$prompt")
    ;;
  pi)
    args=(--print)
    [[ -z "$model" ]] || args+=(--model "$model")
    args+=("$prompt")
    ;;
esac

# Pi is a managed install: its launcher reads its own install folder, and it
# runs on the Node.js found on PATH. The install folder and the Node.js folder
# are program folders, bound read-only; nothing else of the owner's home is bound.
extra_ro=()
path_prefix=""
if [[ "$engine" == pi ]]; then
  pi_install="$owner_home/.pi/agent/install"
  if [[ -d "$pi_install" ]]; then
    real_install="$(realpath -e -- "$pi_install")"
    extra_ro+=(--ro-bind "$real_install" "$real_install")
  fi
  node_path="$(command -v node 2> /dev/null || true)"
  if [[ -n "$node_path" ]]; then
    node_real="$(realpath -e -- "$node_path")"
    node_dir="$(dirname -- "$node_real")"
    [[ "$node_dir" != "$owner_home" && "$node_dir" != "/" ]] || not_run "keeps node in the owner home root, which cannot be bound"
    extra_ro+=(--ro-bind "$node_dir" "$node_dir")
    path_prefix="$node_dir:"
  fi
fi

run_env=(PATH="${path_prefix}/usr/local/bin:/usr/bin:/bin" HOME="$home_run" LANG=C.UTF-8 TERM=dumb NO_COLOR=1)
[[ "$engine" != codex ]] || run_env+=(CODEX_HOME="$home_run/.codex")

bwrap_args=("${base[@]}" --bind "$work" "$work" --ro-bind "$bin_dir" "$bin_dir" "${extra_ro[@]}" --bind "$login_real" "$home_run/$login_rel" --chdir "$input")

set +e
timeout -k 30 "$limit" bwrap "${bwrap_args[@]}" -- env -i "${run_env[@]}" "$real_bin" "${args[@]}" < /dev/null > "$answer" 2> "$work/stderr.txt" &
child=$!
wait "$child"
rc=$?
child=""
rm -f -- "$work/stderr.txt"
set -e

if [[ $rc -eq 124 ]]; then
  not_run "stopped at the time limit of $limit seconds, or exited with status 124"
fi
if [[ $rc -eq 137 ]]; then
  not_run "was killed after the time limit of $limit seconds"
fi
if [[ $rc -ne 0 ]]; then
  not_run "exited with status $rc"
fi
if [[ -z "$(tr -d '[:space:]' < "$answer")" ]]; then
  not_run "gave no answer"
fi

echo "input: $input"
echo "answer: $answer"
