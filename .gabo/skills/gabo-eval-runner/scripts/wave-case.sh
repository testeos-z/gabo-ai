#!/usr/bin/env bash
# wave-case.sh turns a closed wave into an eval case (intent 0040 S3, plan T5).
#
#   wave-case.sh generate <evals-dir> --stamps <file> --id <eval-id>
#       --issue <n> --pr <n> --wave <id> --intent <NNNN-slug> --start <commit>
#       --task-input <file> --check <file>... --spec <S#>...
#       [--repo <dir>] [--config <gabo.yaml>]
#       --approved-by <login> --approved-on <YYYY-MM-DD>
#
# --stamps      the wave's stamps file, written by wave-record.sh stamp. The wave
#               must be closed: its stamps hold wave-started and wave-reported.
# --start       the starting commit; it must exist in --repo (default: .).
# --task-input  the task text the engine receives (the task issue body).
# --check       one outcome check script per flag; each becomes one list item.
# --spec        the S# ids the task covers, one per flag.
# --config      gabo.yaml (default ./gabo.yaml). The case is written only when its
#               repo.name is testeos-z/gabo-ai; any other repository is refused.
# --approved-by, --approved-on  the owner's approval, recorded as the case's
#               acceptance. Without both, the case is not added to the set.
#
# The tasks come from the session-started stamps and the expected outcome from
# the pr-merged stamps. The candidate is validated by eval-set.sh propose and then
# written as <evals-dir>/<eval id>.json. A refusal writes nothing. The generator
# runs no engine and makes no network call: the case carries its own inputs, so
# eval-run.sh replays it from the starting commit.
# Exit 0 when the case is written, 1 on a refusal, 2 on bad usage.
set -uo pipefail
here="$(cd "$(dirname "$0")" && pwd -P)"

usage() {
  echo "usage: wave-case.sh generate <evals-dir> --stamps <file> --id <eval-id> --issue <n> --pr <n> --wave <id> --intent <NNNN-slug> --start <commit> --task-input <file> --check <file>... --spec <S#>... [--repo <dir>] [--config <gabo.yaml>] --approved-by <login> --approved-on <YYYY-MM-DD>" >&2
  exit 2
}
refuse() {
  echo "wave-case: $*; nothing written" >&2
  exit 1
}

[[ "${1:-}" == generate ]] || usage
shift
dir="${1:-}"
[[ -n "$dir" ]] || usage
shift

stamps="" id="" issue="" pr="" wave="" intent="" start="" input=""
repo="." config="gabo.yaml" approver="" approved_on=""
checks=() specs=()
while (($# > 0)); do
  (($# >= 2)) || usage
  case "$1" in
    --stamps) stamps="$2" ;;
    --id) id="$2" ;;
    --issue) issue="$2" ;;
    --pr) pr="$2" ;;
    --wave) wave="$2" ;;
    --intent) intent="$2" ;;
    --start) start="$2" ;;
    --task-input) input="$2" ;;
    --check) checks+=("$2") ;;
    --spec) specs+=("$2") ;;
    --repo) repo="$2" ;;
    --config) config="$2" ;;
    --approved-by) approver="$2" ;;
    --approved-on) approved_on="$2" ;;
    *) usage ;;
  esac
  shift 2
done

[[ -d "$dir" ]] || refuse "refused: $dir is not an evals dir"
[[ -f "$config" ]] || refuse "refused config: $config is not a file"
name="$(awk '/^repo:/ {r = 1; next} /^[^ #]/ {r = 0} r && /^  name:/ {sub(/^  name:[ ]*/, ""); sub(/[ ]*#.*$/, ""); gsub(/"/, ""); print; exit}' "$config" | tr -d "'")"
[[ "$name" == testeos-z/gabo-ai ]] || refuse "refused: repo.name is ${name:-unset}, not testeos-z/gabo-ai"
[[ -n "$approver" && -n "$approved_on" ]] || refuse "not added: no owner approval recorded (--approved-by and --approved-on)"
[[ "$approved_on" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ && "$(date -u -d "$approved_on" +%F 2>/dev/null)" == "$approved_on" ]] || refuse "refused: --approved-on is not a calendar date YYYY-MM-DD"
[[ "$id" =~ ^[a-z0-9-]+$ ]] || refuse "refused: --id must be lowercase letters, digits and hyphens"
[[ ! -e "$dir/$id.json" ]] || refuse "refused: $id.json is already in the set"
[[ "$issue" =~ ^[1-9][0-9]*$ && "$pr" =~ ^[1-9][0-9]*$ ]] || refuse "refused: --issue and --pr are positive numbers"
[[ "$wave" =~ ^[A-Za-z0-9._-]+$ ]] || refuse "refused: --wave is not a wave id"
[[ "$intent" =~ ^[0-9]{4}-[a-z0-9-]+$ ]] || refuse "refused: --intent is not NNNN-slug"
[[ "$start" =~ ^[0-9a-f]{40}$ ]] || refuse "refused: --start is not a 40-hex commit"
git -C "$repo" cat-file -e "$start^{commit}" 2>/dev/null || refuse "refused: starting commit $start is not in $repo"
[[ -f "$input" ]] || refuse "refused: --task-input is not a file"
((${#checks[@]} > 0)) || refuse "refused: no --check"
for f in ${checks[@]+"${checks[@]}"}; do [[ -f "$f" ]] || refuse "refused: check $f is not a file"; done
((${#specs[@]} > 0)) || refuse "refused: no --spec"
for s in ${specs[@]+"${specs[@]}"}; do [[ "$s" =~ ^S[0-9]+$ ]] || refuse "refused: spec $s is not an S# id"; done
[[ -f "$stamps" ]] || refuse "refused: no stamps file $stamps"
awk '$1 == "wave-started" { s = 1 } $1 == "wave-reported" { r = 1 } END { exit !(s && r) }' "$stamps" ||
  refuse "refused: wave not closed (its stamps need wave-started and wave-reported)"
if awk '($1 == "pr-merged" && $2 !~ /^[1-9][0-9]*$/) || ($1 == "session-started" && NF < 3) { bad = 1 } END { exit !bad }' "$stamps"; then
  refuse "refused: a pr-merged or session-started stamp is malformed"
fi

tasks="$(awk '$1 == "session-started" && !seen[$3]++ { print $3 }' "$stamps" | jq -R . | jq -s .)" ||
  refuse "refused: could not read the session-started stamps"
merged="$(awk '$1 == "pr-merged" { print $2 }' "$stamps" | jq -R 'tonumber' | jq -s .)" ||
  refuse "refused: could not read the pr-merged stamps"
checks_json="$(for f in ${checks[@]+"${checks[@]}"}; do jq -Rs . "$f"; done | jq -s .)" ||
  refuse "refused: could not read the outcome checks"
specs_json="$(printf '%s\n' "${specs[@]}" | jq -R . | jq -s .)" || refuse "refused: could not read the specs"

scratch="$(mktemp -d "${TMPDIR:-/tmp}/wave-case.XXXXXX")"
trap 'rm -rf -- "$scratch"' EXIT
cand="$scratch/$id.json"
jq -n --arg id "$id" --argjson issue "$issue" --argjson pr "$pr" --arg wave "$wave" \
  --arg intent "$intent" --arg start "$start" --rawfile task "$input" \
  --argjson specs "$specs_json" --argjson checks "$checks_json" \
  --argjson tasks "$tasks" --argjson merged "$merged" \
  --arg approver "$approver" --arg approved_on "$approved_on" '{
    id: $id, source_issue: $issue, source_pr: $pr, source_wave: $wave, intent: $intent,
    starting_commit: $start, task_input: $task, spec_refs: $specs, outcome_checks: $checks,
    tasks: $tasks,
    expected_outcome: {merged_prs: $merged, merged_count: ($merged | length), wave_reported: true},
    acceptance: {accepted_by: $approver, accepted_on: $approved_on}
  }' >"$cand" || refuse "could not build the case"

if ! out="$(bash "$here/eval-set.sh" propose "$dir" "$cand" --config "$config" 2>&1)"; then
  printf '%s\n' "$out" >&2
  refuse "refused by eval-set.sh propose"
fi
# noclobber: a file that appeared after the check above is never overwritten.
if ! (set -C; cat "$cand" >"$dir/$id.json") 2>/dev/null; then
  refuse "could not write $dir/$id.json (it exists now, or the write failed)"
fi
echo "added: $dir/$id.json"
