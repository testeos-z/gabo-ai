#!/usr/bin/env bash
# Fixture tests for wave-case.sh (intent 0040 S3, plan T5): the stamps a closed
# wave records with wave-record.sh become an eval case with its starting commit,
# intent, tasks and expected outcome. The case joins the set only with a recorded
# owner approval, and only for testeos-z/gabo-ai. No engine runs; every fixture is
# local and its stamps are written by wave-record.sh.
# Run: bash tests/wave-case.test.sh
set -uo pipefail
here="$(cd "$(dirname "$0")/.." && pwd -P)"
script="$here/wave-case.sh"
record="$here/../../gabo-wave-report/scripts/wave-record.sh"
work="$(mktemp -d "${TMPDIR:-/tmp}/gabo-wave-case-test.XXXXXX")"
trap 'rm -rf "$work"' EXIT
failures=0
passes=0

ok() { echo "ok    $1"; passes=$((passes + 1)); }
bad() { echo "FAIL  $1"; failures=$((failures + 1)); }

# The starting commit the case replays from: a git repository with one commit.
repo="$work/repo"
git init -q "$repo"
git -C "$repo" -c user.name=test -c user.email=test@example.invalid -c commit.gpgsign=false commit -q --allow-empty -m start
commit="$(git -C "$repo" rev-parse HEAD)"

printf 'version: 1\nrepo:\n  name: testeos-z/gabo-ai\n  integration_branch: dev\n' >"$work/gabo.yaml"
printf 'version: 1\nrepo:\n  name: acme/client-project\n  integration_branch: dev\n' >"$work/client.yaml"

# wave <state dir> <wave id> <closed|open>: the stamps of one wave.
wave() {
  (
    export XDG_STATE_HOME="$1" GABO_WAVE_ID="$2"
    sh "$record" stamp wave-started --at 2026-12-01T10:00:00Z >/dev/null
    sh "$record" stamp session-started claude T1 --at 2026-12-01T10:05:00Z >/dev/null
    sh "$record" stamp pr-opened 1201 --at 2026-12-01T10:30:00Z >/dev/null
    sh "$record" stamp pr-merged 1201 --at 2026-12-01T11:00:00Z >/dev/null
    sh "$record" stamp session-started claude T2 --at 2026-12-01T11:05:00Z >/dev/null
    sh "$record" stamp pr-merged 1202 --at 2026-12-01T12:00:00Z >/dev/null
    if [ "$3" = closed ]; then sh "$record" stamp wave-reported --at 2026-12-01T12:30:00Z >/dev/null; fi
  )
}
state="$work/state"
closed_id=I0040-20261201T100000Z
open_id=I0040-20261201T110000Z
wave "$state" "$closed_id" closed
wave "$state" "$open_id" open
stamps="$state/gabo/waves/$closed_id/stamps"
open_stamps="$state/gabo/waves/$open_id/stamps"

printf 'Closed wave becomes a replayable eval case.\n' >"$work/input.md"
printf 'set -u\ntest -f gabo.yaml\n' >"$work/check.sh"

# The arguments every case shares; a later flag overrides an earlier one.
common=(--stamps "$stamps" --issue 1170 --pr 1300 --wave "$closed_id"
  --intent 0040-profile-workers-human-like-review-and-measured-skills
  --start "$commit" --repo "$repo" --task-input "$work/input.md"
  --check "$work/check.sh" --spec S3 --spec S2 --config "$work/gabo.yaml")
approval=(--approved-by owner --approved-on 2026-12-16)

# generate <evals dir> <eval id> [flags...]
generate() {
  local dir="$1" id="$2"
  shift 2
  bash "$script" generate "$dir" --id "$id" "${common[@]}" "$@"
}

# refuses <name> <evals dir> <eval id> [flags...]: non-zero exit and nothing written.
refuses() {
  local name="$1" dir="$2" id="$3"
  shift 3
  if generate "$dir" "$id" "$@" >"$work/out" 2>&1; then
    bad "$name: exit 0"
  elif [ -n "$(ls -A "$dir")" ]; then
    bad "$name: wrote a file"
  else
    ok "$name"
  fi
}

evals="$work/evals"
mkdir -p "$evals"
case_file="$evals/eval-006.json"
generate "$evals" eval-006 "${approval[@]}" >"$work/out" 2>&1
if [ -f "$case_file" ]; then ok "an owner-approved closed wave writes its case"; else bad "an owner-approved closed wave writes its case: $(cat "$work/out")"; fi

# jqcase <name> [jq options...] <filter>: the case file satisfies the filter.
jqcase() {
  local name="$1"
  shift
  if [ -f "$case_file" ] && jq -e "$@" "$case_file" >/dev/null 2>&1; then ok "$name"; else bad "$name"; fi
}
jqcase "the case names the starting commit" --arg c "$commit" '.starting_commit == $c'
jqcase "the case names the intent" '.intent == "0040-profile-workers-human-like-review-and-measured-skills"'
jqcase "the case lists the wave tasks" '.tasks == ["T1", "T2"]'
jqcase "the case holds the expected merged result" '.expected_outcome.merged_prs == [1201, 1202] and .expected_outcome.merged_count == 2'
jqcase "the case keeps the task input, checks and specs" '(.task_input | contains("replayable")) and (.outcome_checks | length == 1) and (.spec_refs == ["S3", "S2"])'
jqcase "the case records the owner approval" '.acceptance.accepted_by == "owner" and .acceptance.accepted_on == "2026-12-16"'
check_out="$(bash "$here/eval-set.sh" check "$evals")"
if grep -qx 'accepted eval-006.json' <<<"$check_out"; then ok "eval-set.sh accepts the written case"; else bad "eval-set.sh accepts the written case: $check_out"; fi

d="$work/refused"
mkdir -p "$d"
refuses "no owner approval writes no case" "$d" eval-007
refuses "a partial approval writes no case" "$d" eval-007 --approved-by owner
refuses "another repository than testeos-z/gabo-ai writes nothing" "$d" eval-007 --config "$work/client.yaml" "${approval[@]}"
refuses "an open wave writes nothing" "$d" eval-007 --stamps "$open_stamps" "${approval[@]}"
refuses "a starting commit outside the repository writes nothing" "$d" eval-007 --start 1111111111111111111111111111111111111111 "${approval[@]}"
refuses "a malformed approval date writes nothing" "$d" eval-007 --approved-by owner --approved-on 16-12-2026

refuses "a non-calendar approval date (30 February) writes nothing" "$d" eval-007 --approved-by owner --approved-on 2026-02-30
refuses "an id with capitals writes nothing" "$d" Eval-007 "${approval[@]}"
refuses "an issue number of zero writes nothing" "$d" eval-007 --issue 0 "${approval[@]}"
refuses "an intent that is not NNNN-slug writes nothing" "$d" eval-007 --intent 40-x "${approval[@]}"
refuses "a starting commit that is not 40-hex writes nothing" "$d" eval-007 --start not-a-commit "${approval[@]}"
refuses "a spec that is not an S# id writes nothing" "$d" eval-007 --spec X1 "${approval[@]}"
cp "$stamps" "$work/bad-stamps"
printf 'pr-merged x 2026-12-01T13:00:00Z\n' >>"$work/bad-stamps"
refuses "a malformed pr-merged stamp writes nothing" "$d" eval-007 --stamps "$work/bad-stamps" "${approval[@]}"

before="$(cksum <"$case_file")"
if generate "$evals" eval-006 "${approval[@]}" >/dev/null 2>&1; then
  bad "an existing eval id is refused"
elif [ "$(cksum <"$case_file")" = "$before" ]; then
  ok "an existing eval id is refused and its case stays unchanged"
else
  bad "an existing eval id changed its case"
fi

echo "wave-case: $passes passed, $failures failed"
[ "$failures" -eq 0 ]
