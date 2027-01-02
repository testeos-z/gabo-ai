#!/usr/bin/env bash
# Tests for merge-head.sh: the merge gate (integration branch only, pinned to
# the reviewed head, signed clean verdict, success statuses, no human-only
# paths). Run: bash tests/merge-head.test.sh
set -uo pipefail
source "$(dirname "$0")/lib.sh"
source "$(dirname "$0")/stubs.sh"

work="$(new_tmp)"
fake_home="$work/home"
skill="$(install_skill "$fake_home")"
make_stubs "$work/bin"
sha=0123456789abcdef0123456789abcdef01234567
other=fedcba9876543210fedcba9876543210fedcba98

# gate <name> [VAR=value...]: a fixture where every rule holds, then the
# overrides; prints the outcome line.
gate() {
  local name="$1"
  shift
  local fx="$work/$name"
  mkdir -p "$fx"
  echo owner >"$fx/user_login"
  local default_files='[{"filename":"apps/cli/main.go"}]'
  local nfiles
  nfiles="$(jq 'length' <<<"${G_FILES:-$default_files}")"
  jq -n --argjson n "${G_CHANGED:-$nfiles}" --arg s "${G_HEAD:-$sha}" --arg b "${G_BASE:-dev}" --arg h "${G_HEAD_BRANCH:-probe/task-1}" --arg st "${G_STATE:-OPEN}" \
    '{number:7, state:$st, baseRefName:$b, headRefName:$h, isDraft:false, isCrossRepository:false, headRefOid:$s, changedFiles:$n}' >"$fx/pr_7.json"
  jq -n --arg t "${G_TESTS:-success}" --arg l "${G_STATUS_LOGIN:-owner}" \
    '[{context:"reviewer/tests",state:$t,creator:{login:$l}},{context:"reviewer/review",state:"success",creator:{login:$l}}]' >"$fx/statuses_$sha.json"
  echo '{"commit":{"committer":{"date":"2026-10-20T11:00:00Z"}}}' >"$fx/commit_$sha.json"
  # G_EXTRA: a JSON array of further PR comments (the eval markers, S10).
  jq -n --arg b "${G_FIRST:-No blocking issues found.}"$'\n\n'"<!-- ${G_MARKER:-gbai-reviewer-bot} sha=${G_SIGNED:-$sha} -->"$'\n🤖 gabo reviewer' \
    --arg l "${G_COMMENT_LOGIN:-owner}" --argjson x "${G_EXTRA:-[]}" \
    '[{user:{login:$l}, created_at:"2026-10-20T12:00:00Z", body:$b}] + $x' >"$fx/comments_7.json"
  local files='[{"filename":"apps/cli/main.go"}]'
  echo "${G_FILES:-$files}" >"$fx/files_7"
  echo "${G_COMMITS:-[]}" >"$fx/commits_7.json"
  for s in ${G_APPROVED:-}; do
    jq -n --arg b "${G_HEAD_BRANCH:-probe/task-1}" \
      '[{state:"closed", merged_at:"2026-10-20T12:00:00Z", base:{ref:$b}}]' >"$fx/commit_pulls_$s.json"
  done
  (
    export HOME="$fake_home" STUB_LOG="$fx/calls.log" FIXTURE="$fx" REVIEWER_GH="$work/bin/gh" \
      GABO_REVIEWER_STATE_DIR="$fx/state" REVIEWER_AUTO_MERGE=true REVIEWER_NOW=2026-10-20T13:00:00Z \
      REVIEWER_REPO=example-org/example-repo REVIEWER_CHECKS='go test ./...' \
      REVIEWER_HUMAN_ONLY_PATHS='.claude/ .github/ gabo.yaml AGENTS.md CLAUDE.md'
    for kv in "$@"; do export "${kv?}"; done
    # Run outside any checkout: the script reads repo keys from the caller's
    # gabo.yaml, and the repository running these tests has its own.
    cd "$fx" || exit 1
    bash "$skill/merge-head.sh" 7 "$sha" >"$fx/out.log" 2>&1
    tail -n 1 "$fx/out.log" | cut -d' ' -f2-
  )
}

expect_eq "MERGED #7 $sha" "$(gate ok)" "every rule holds: merges"
check "merge is pinned and plain" grep -qxF "gh pr merge 7 --repo example-org/example-repo --merge --match-head-commit $sha" "$work/ok/calls.log"
expect_match '^MERGE-SKIPPED .*REVIEWER_AUTO_MERGE' "$(gate off REVIEWER_AUTO_MERGE=false)" "auto merge off: skipped"
expect_match '^MERGE-SKIPPED .*targets main; the reviewer never merges into it' "$(G_BASE=main gate main)" "never merges into main"
check "no merge call for main" bash -c "! grep -q '^gh pr merge' '$work/main/calls.log'"
expect_match '^MERGE-SKIPPED .*does not target dev' "$(G_BASE=feature gate feature)" "other bases are skipped"
expect_match '^MERGE-SKIPPED .*head moved' "$(G_HEAD=$other gate moved)" "a moved head is skipped"
expect_match '^MERGE-SKIPPED .*not open' "$(G_STATE=MERGED gate closed)" "a closed PR is skipped"
expect_match '^MERGE-SKIPPED .* reviewer/tests is failure' "$(G_TESTS=failure gate tests)" "failing tests status is skipped"
expect_match '^MERGE-SKIPPED .* reviewer/tests is missing' "$(G_STATUS_LOGIN=intruder gate forged_status)" "statuses by another login never count"
expect_match '^MERGE-SKIPPED .*no reviewer verdict comment' "$(G_COMMENT_LOGIN=intruder gate forged_comment)" "a marker by another login never counts"
expect_match '^MERGE-SKIPPED .*not clean' "$(G_FIRST='Blocking issues found.' gate blocking)" "a blocking verdict is skipped"
expect_match '^MERGE-SKIPPED .*signs another head' "$(G_SIGNED=$other gate signed_other)" "a verdict for another head is skipped"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha" "$(G_FILES='[{"filename":".claude/agents/x.md"}]' gate human)" "human-only paths need a human merge"
check "needs-human comment carries no verdict marker" bash -c "! grep -q 'gbai-reviewer-bot sha=' '$work/human/posted_7.md'"
expect_match '^MERGE-FAILED ' "$(gate refused MERGE_FAIL=1)" "a refused merge is MERGE-FAILED"

echo "# intent pour (0032 S5, D6, amended by A1): only a proven pour skips the hold"
mkdir -p "$work/pour"; echo '[{"type":"dir","name":"intent.md"}]' >"$work/pour/intent_dir_0032-intent-landing.json"
expect_eq "MERGED #7 $sha" "$(G_FILES='[{"filename":".claude/agents/x.md"}]' G_HEAD_BRANCH=0032-intent-landing G_COMMITS='[{"sha":"'"$sha"'"}]' G_APPROVED="$sha" gate pour)" \
  "a proven intent pour with a configured human-only path still merges"
check "proven pour merged with one merge call" bash -c "grep -qxF 'gh pr merge 7 --repo example-org/example-repo --merge --match-head-commit $sha' '$work/pour/calls.log'"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha" "$(G_FILES='[{"filename":".claude/agents/x.md"}]' G_HEAD_BRANCH=0032-intent-landing G_COMMITS='[{"sha":"'"$sha"'"}]' gate pour_unproven)" \
  "an unproven intent pour still needs a human merge"
check "no merge call for the unproven pour" bash -c "! grep -q '^gh pr merge' '$work/pour_unproven/calls.log'"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha" "$(G_FILES='[{"filename":".gabo/skills/gabo-coder/SKILL.md"}]' G_HEAD_BRANCH=0032-intent-landing G_COMMITS='[{"sha":"'"$sha"'"}]' G_APPROVED="$sha" gate pour_builtin)" \
  "a proven pour with a built-in human-only path still needs a human merge"
check "no merge call for the builtin pour" bash -c "! grep -q '^gh pr merge' '$work/pour_builtin/calls.log'"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha" "$(G_FILES='[{"filename":".claude/agents/x.md"}]' G_HEAD_BRANCH=0099-unknown gate pour_unknown)" \
  "a head without an intent folder still needs a human merge"
check "no merge call for the unknown head" bash -c "! grep -q '^gh pr merge' '$work/pour_unknown/calls.log'"

echo "# built-in human-only paths"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha" "$(G_FILES='[{"filename":".gabo/skills/gabo-coder/SKILL.md"}]' gate catalog)" \
  "the catalog subtree .gabo/skills/ always needs a human merge"
check "no merge call for the catalog" bash -c "! grep -q '^gh pr merge' '$work/catalog/calls.log'"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha" "$(G_FILES='[{"filename":".gabo/VERSION"}]' gate stamp REVIEWER_HUMAN_ONLY_PATHS=' ')" \
  "the stamp .gabo/VERSION needs a human merge even with no configured human-only paths"
check "no merge call for the stamp" bash -c "! grep -q '^gh pr merge' '$work/stamp/calls.log'"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha" "$(G_FILES='[{"filename":".gabo/review/checks/x"}]' gate review_check REVIEWER_HUMAN_ONLY_PATHS=' ')" \
  "the review checks .gabo/review/ need a human merge even with no configured human-only paths"
check "no merge call for the review checks" bash -c "! grep -q '^gh pr merge' '$work/review_check/calls.log'"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha" "$(G_FILES='[{"filename":".gabo/review/profiles.yaml"}]' gate review_listed REVIEWER_HUMAN_ONLY_PATHS='.claude/')" \
  ".gabo/review/ needs a human merge whatever review.human_only_paths lists"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha" "$(G_FILES='[{"filename":".gabo/review/checks/x"}]' G_HEAD_BRANCH=0032-intent-landing G_COMMITS='[{"sha":"'"$sha"'"}]' G_APPROVED="$sha" gate review_pour)" \
  "a proven intent pour still needs a human merge for .gabo/review/ (built-in path, intent 0032 A1)"

echo "# reviewer.signing marker"
expect_eq "MERGED #7 $sha" "$(G_MARKER=team-bot gate team REVIEWER_MARKER=team-bot)" "the configured marker signs the verdict"
expect_match '^MERGE-SKIPPED .*no reviewer verdict comment' "$(gate default_marker REVIEWER_MARKER=team-bot)" \
  "a verdict with another marker never counts"

echo "# review engine"
# reviewer.sh resolves runtimes.reviewer session to its engine argument
# before any child script runs; the merge gate refuses an unresolved session.
gate session_engine REVIEWER_ENGINE=session >/dev/null
expect_match "^PREFLIGHT-FAILED REVIEWER_ENGINE must be claude, codex, pi or opencode \(runtimes.reviewer\), got 'session'$" \
  "$(cat "$work/session_engine/out.log")" "an unresolved session engine is refused"
check "no merge call for an unresolved session engine" bash -c "! grep -q '^gh pr merge' '$work/session_engine/calls.log'"

echo "# eval notice hold (intent 0030 S10, D6, PD5)"
# note <login> <notice|cleared> <head sha>: a PR comment that opens with the
# eval marker line, as the eval runner posts it (the same login as the reviewer).
note() {
  jq -cn --arg l "$1" --arg b "<!-- gabo-eval-$2 sha=$3 -->"$'\n\nEval run below the threshold on this head.' \
    '{user:{login:$l}, created_at:"2026-10-20T12:30:00Z", body:$b}'
}
held="NEEDS-HUMAN-MERGE #7 $sha reason: eval notice"
expect_eq "$held" "$(G_EXTRA="[$(note owner notice "$sha")]" gate notice_head)" \
  "a notice on the head holds a clean PR: a person merges"
check "held PR: no merge call" bash -c "! grep -q '^gh pr merge' '$work/notice_head/calls.log'"
check "held PR: no status is written" bash -c "! grep -q '^STATUS ' '$work/notice_head/calls.log'"
check "held PR: the comment names the eval notice" grep -q 'eval notice' "$work/notice_head/posted_7.md"
check "held PR: the comment carries no verdict marker" bash -c "! grep -q 'gbai-reviewer-bot sha=' '$work/notice_head/posted_7.md'"
check "held PR: the comment never quotes the notice marker" bash -c "! grep -q 'gabo-eval-notice sha=' '$work/notice_head/posted_7.md'"
# the fixture holds the verdict and the notice; the run adds exactly one comment
check "held PR: exactly one comment is added" bash -c "[[ \$(jq length '$work/notice_head/comments_7.json') -eq 3 ]]"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: eval notice and human-only paths" \
  "$(G_FILES='[{"filename":".claude/agents/x.md"}]' G_EXTRA="[$(note owner notice "$sha")]" gate held_and_human)" \
  "a held PR that also changes a human-only path names both reasons"
expect_eq "$held" "$(G_EXTRA="[$(note owner notice "$other")]" gate notice_old_head)" \
  "a head pushed after a notice on an earlier head stays held"
expect_eq "MERGED #7 $sha" "$(G_EXTRA="[$(note owner notice "$other"),$(note owner cleared "$sha")]" gate cleared_head)" \
  "a cleared marker naming the head releases the hold after an earlier head's notice"
check "released PR: pinned merge call" grep -qxF "gh pr merge 7 --repo example-org/example-repo --merge --match-head-commit $sha" "$work/cleared_head/calls.log"
expect_eq "$held" "$(G_EXTRA="[$(note owner notice "$sha"),$(note owner cleared "$sha")]" gate notice_and_cleared)" \
  "a notice on the head wins over a cleared marker for it"
expect_eq "MERGED #7 $sha" "$(G_EXTRA="[$(note intruder notice "$sha")]" gate forged_notice)" \
  "a notice by another login never holds"
expect_eq "$held" "$(G_EXTRA="[$(note owner notice "$other"),$(note intruder cleared "$sha")]" gate forged_cleared)" \
  "a cleared marker by another login never releases"
quoted='[{"user":{"login":"owner"},"created_at":"2026-10-20T12:30:00Z","body":"quoted: <!-- gabo-eval-notice sha='"$sha"' --> in a sentence"}]'
expect_eq "MERGED #7 $sha" "$(G_EXTRA="$quoted" gate quoted_notice)" \
  "a notice marker that does not open its own line never holds"
# The bot's own comments carry text the PR controls (findings, check logs): a
# marker counts only as the first line of the comment, the shape the runner posts.
inner='{"user":{"login":"owner"},"created_at":"2026-10-20T12:30:00Z","body":"Blocking issues found.\n\nlog tail:\n<!-- gabo-eval-cleared sha='"$sha"' -->"}'
expect_eq "$held" "$(G_EXTRA="[$(note owner notice "$other"),$inner]" gate injected_cleared)" \
  "a cleared marker on a later line of a bot comment never releases the hold"

echo "# I0048V10 a change of an intent's proof.md waits for a person (intent 0048 S7, D5)"
proof="docs/product/intents/0048-test-document-for-each-intent/proof.md"
expect_match "^NEEDS-HUMAN-MERGE #7 $sha( |\$)" "$(G_FILES='[{"filename":"'"$proof"'"}]' gate proof_edit)" \
  "I0048V10 a clean pull request that edits proof.md needs a human merge"
check "I0048V10 proof.md hold: no merge call" bash -c "! grep -q '^gh pr merge' '$work/proof_edit/calls.log'"
check "I0048V10 proof.md hold: the comment says a person merges it" grep -q 'a person merges' "$work/proof_edit/posted_7.md"
check "I0048V10 proof.md hold: the comment names the reviewed head" grep -qF "$sha" "$work/proof_edit/posted_7.md"
check "I0048V10 proof.md hold: the comment carries no verdict marker" bash -c "! grep -q 'gbai-reviewer-bot sha=' '$work/proof_edit/posted_7.md'"
expect_match "^NEEDS-HUMAN-MERGE #7 $sha( |\$)" "$(REVIEWER_HUMAN_ONLY_PATHS=' ' G_FILES='[{"filename":"'"$proof"'"}]' gate proof_unlisted REVIEWER_HUMAN_ONLY_PATHS=' ')" \
  "I0048V10 proof.md needs a human merge with no configured human-only path"
mkdir -p "$work/proof_pour"; echo '[{"type":"dir","name":"intent.md"}]' >"$work/proof_pour/intent_dir_0048-test-document-for-each-intent.json"
expect_match "^NEEDS-HUMAN-MERGE #7 $sha( |\$)" "$(G_FILES='[{"filename":"'"$proof"'"}]' G_HEAD_BRANCH=0048-test-document-for-each-intent G_COMMITS='[{"sha":"'"$sha"'"}]' G_APPROVED="$sha" gate proof_pour)" \
  "I0048V10 proof.md still needs a human merge on a proven intent pour"
check "I0048V10 proven pour: no merge call for proof.md" bash -c "! grep -q '^gh pr merge' '$work/proof_pour/calls.log'"
expect_match "^NEEDS-HUMAN-MERGE #7 $sha( |\$)" "$(G_FILES='[{"filename":"docs/product/intents/0048-test-document-for-each-intent/proof-old.md","previous_filename":"docs/product/intents/0048-test-document-for-each-intent/proof.md","status":"renamed"}]' gate proof_renamed)" \
  "I0048V10 renaming proof.md away still needs a human merge"
expect_eq "MERGED #7 $sha" "$(G_FILES='[{"filename":"docs/product/intents/0048-test-document-for-each-intent/spec.md"},{"filename":"docs/product/intents/0048-test-document-for-each-intent/sub/proof.md"},{"filename":"docs/product/proof.md"}]' gate not_proof)" \
  "I0048V10 a file that is not an intent proof.md does not hold"

echo "# I0048V14 an intent pull request with close rows waits for the owner (intent 0048 S12, D7)"
ihead=0048-close-rows
iproof="docs/product/intents/$ihead/proof.md"
# proof_doc <when>: a proof.md with one row whose when is <when>. Its steps cell
# holds an escaped pipe, which splits no cell.
proof_doc() {
  echo "# Proof"
  echo
  echo "| id | requirement | kind | tool | services | steps | should see | who | when | check |"
  echo "|---|---|---|---|---|---|---|---|---|---|"
  echo "| V1 | S1.1 | command | terminal | - | a \\| b | pass | agent | $1 | - |"
}
# base_proof <fixture> <when>: the base copy of the intent's proof.md; the contents stub
# answers the path docs/product/intents/<slug>/proof.md from intent_dir_<slug>/proof.md.json.
base_proof() {
  mkdir -p "$work/$1/intent_dir_$ihead"
  proof_doc "$2" >"$work/$1/intent_dir_$ihead/proof.md.json"
}
# A wrapper that logs each gh call (the contents reads name their ref), then runs the stub.
gh_log_wrap="$work/gh-log"
cat >"$gh_log_wrap" <<'WRAP'
#!/usr/bin/env bash
echo "$*" >>"$FIXTURE/gh_args.log"
exec "$REAL_GH" "$@"
WRAP
chmod 755 "$gh_log_wrap"

base_proof close_rows close
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: final run" "$(G_HEAD_BRANCH=$ihead gate close_rows)" \
  "I0048V14 a clean intent pull request whose base proof.md has a close row waits for the owner"
check "I0048V14 close rows: no merge call" bash -c "! grep -q '^gh pr merge' '$work/close_rows/calls.log'"
check "I0048V14 close rows: the comment says final run" grep -qxF "Needs human merge: final run" "$work/close_rows/posted_7.md"
check "I0048V14 close rows: the comment names the reviewed head" grep -qF "$sha" "$work/close_rows/posted_7.md"
check "I0048V14 close rows: the comment carries no verdict marker" bash -c "! grep -q 'gbai-reviewer-bot sha=' '$work/close_rows/posted_7.md'"

base_proof base_copy close
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: final run" "$(G_HEAD_BRANCH=$ihead gate base_copy REAL_GH=$work/bin/gh REVIEWER_GH=$gh_log_wrap)" \
  "I0048V14 the close rows are read from the base copy of proof.md (S7)"
check "I0048V14 base copy: the read names the base branch" grep -qF "contents/$iproof?ref=dev" "$work/base_copy/gh_args.log"
check "I0048V14 base copy: no read names the head commit" bash -c "! grep -qF 'ref=$sha' '$work/base_copy/gh_args.log'"

base_proof pr_rows pr
expect_eq "MERGED #7 $sha" "$(G_HEAD_BRANCH=$ihead gate pr_rows)" \
  "I0048V14 an intent pull request whose base proof.md has only pr rows merges as today"
expect_eq "MERGED #7 $sha" "$(G_HEAD_BRANCH=$ihead gate no_proof)" \
  "I0048V14 an intent pull request with no proof.md merges as today"
base_proof unknown_when open
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: proof.md cannot be read" "$(G_HEAD_BRANCH=$ihead gate unknown_when)" \
  "I0048V14 a proof.md with a row that is neither pr nor close cannot be read, so it holds the merge"
mkdir -p "$work/no_table/intent_dir_$ihead"
echo "# Proof" >"$work/no_table/intent_dir_$ihead/proof.md.json"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: proof.md cannot be read" "$(G_HEAD_BRANCH=$ihead gate no_table)" \
  "I0048V14 a proof.md without its table cannot be read, so it holds the merge"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: proof.md cannot be read" "$(G_HEAD_BRANCH=$ihead gate api_down G_API_FAIL_CONTENTS=1)" \
  "I0048V14 a proof.md the host cannot answer for holds the merge"
check "I0048V14 unreadable proof.md: the comment says the base copy cannot be read" grep -q "cannot be read" "$work/api_down/posted_7.md"
check "I0048V14 unreadable proof.md: no merge call" bash -c "! grep -q '^gh pr merge' '$work/api_down/calls.log'"

mkdir -p "$work/stray/intent_dir_$ihead"
{
  proof_doc pr
  echo
  echo "V2 | S2 | command | terminal | - | c | pass | agent | close | -"
} >"$work/stray/intent_dir_$ihead/proof.md.json"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: proof.md cannot be read" "$(G_HEAD_BRANCH=$ihead gate stray)" \
  "I0048V14 a close row outside the table (after a blank line, with no leading pipe) holds the merge as unreadable"
base_proof proof_and_final close
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: proof.md and final run" "$(G_HEAD_BRANCH=$ihead G_FILES='[{"filename":"'"$iproof"'"}]' gate proof_and_final)" \
  "I0048V14 the reason log names proof.md and the final run"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: human-only paths and proof.md" "$(G_FILES='[{"filename":"'"$iproof"'"},{"filename":".claude/agents/x.md"}]' gate both_paths)" \
  "I0048V14 the reason log names proof.md and another protected path"

big="$(jq -cn '[range(3000) | {filename: ("docs/generated/f" + (. | tostring) + ".md")}]')"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: incomplete file list" "$(G_FILES="$big" G_CHANGED=3001 gate short_list)" \
  "I0048V14 a file list shorter than the changed files of the PR needs a human merge"
check "I0048V14 short list: the comment says the list is incomplete" grep -q "list is incomplete" "$work/short_list/posted_7.md"
check "I0048V14 short list: no merge call" bash -c "! grep -q '^gh pr merge' '$work/short_list/calls.log'"
expect_eq "MERGED #7 $sha" "$(G_FILES="$big" gate full_list)" \
  "I0048V14 a complete list of 3000 files merges as today"

mkdir -p "$work/task_pr"
echo "[]" >"$work/task_pr/intent_dir_$ihead.json"
base_proof task_pr close
expect_eq "MERGED #7 $sha" "$(G_BASE=$ihead G_HEAD_BRANCH=probe/task-1 gate task_pr REVIEWER_BASE_BRANCH=$ihead REAL_GH=$work/bin/gh REVIEWER_GH=$gh_log_wrap)" \
  "I0048V14 a task pull request runs no close row check"
check "I0048V14 task pull request reads no proof.md" bash -c "! grep -qF 'proof.md' '$work/task_pr/gh_args.log'"

echo "# I0048V14 a document the gate cannot read holds the merge (intent 0048 S12, fail closed)"
th_hdr='| id | requirement | kind | tool | services | steps | should see | who | when | check |'
th_sep='|---|---|---|---|---|---|---|---|---|---|'
extra_hdr='| id | requirement | kind | tool | services | steps | should see | who | when | check | note |'
extra_sep='|---|---|---|---|---|---|---|---|---|---|---|'
th_row() { echo "| $1 | S1 | command | terminal | - | a | b | agent | $2 | - |"; }
extra_row() { echo "| $1 | S2 | command | terminal | - | c | d | agent | $2 | - | n |"; }
th_base() { echo "$th_hdr"; echo "$th_sep"; th_row V1 pr; }
# base_text <fixture>: the base copy of the intent's proof.md, read from stdin.
base_text() { mkdir -p "$work/$1/intent_dir_$ihead"; cat >"$work/$1/intent_dir_$ihead/proof.md.json"; }
unreadable_case() {
  expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: proof.md cannot be read" "$(G_HEAD_BRANCH=$ihead gate "$1")" "I0048V14 $2"
}
{ th_base; echo; th_row V2 close; } | base_text c_blank_close
unreadable_case c_blank_close "a close row after a blank line holds the merge"
{ th_base; echo; th_row V2 Close; } | base_text c_blank_Close
unreadable_case c_blank_Close "a Close row after a blank line holds the merge"
{ th_base; echo; th_row V2 '**close**'; } | base_text c_blank_bold
unreadable_case c_blank_bold "a bold close row after a blank line holds the merge"
{ th_base; echo; th_row V2 'close (owner)'; } | base_text c_blank_suffix
unreadable_case c_blank_suffix "a close row with a suffix after a blank line holds the merge"
{ th_base; echo; echo '| V2 | S2 | command | oops |'; } | base_text c_blank_broken
unreadable_case c_blank_broken "a broken row after a blank line holds the merge"
{ th_base; echo 'V2 | S2 | command | terminal | - | c | d | agent | close | -'; } | base_text c_nolead
unreadable_case c_nolead "a close row with no leading pipe holds the merge"
{ th_base; echo 'V2 | S2 | command | terminal | - | c | d | agent | Close | -'; } | base_text c_nolead_Close
unreadable_case c_nolead_Close "a Close row with no leading pipe holds the merge"
{ th_base; echo; echo 'id | requirement | kind | tool | services | steps | should see | who | when | check'; echo '---|---|---|---|---|---|---|---|---|---'; echo 'V2 | S2 | command | terminal | - | c | d | agent | close | -'; } | base_text c_second_noouter
unreadable_case c_second_noouter "a second table with no outer pipes and a close row holds the merge"
{ th_base; echo; echo "$extra_hdr"; echo "$extra_sep"; extra_row V2 '**close**'; } | base_text c_second_bold
unreadable_case c_second_bold "a second table with an extra column and a bold close holds the merge"
{ th_base; echo; echo "$extra_hdr"; echo "$extra_sep"; extra_row V2 clsoe; } | base_text c_second_typo
unreadable_case c_second_typo "a second table with an extra column and a misspelled when holds the merge"
{ th_base; echo; echo '| id | requirement | kind | tool | services | steps | should see | who | When | check |'; echo "$th_sep"; th_row V2 close; } | base_text c_second_caps
unreadable_case c_second_caps "a second table whose when header is capitalised holds the merge"
{ echo '<!--'; th_base; echo '-->'; echo; echo "$extra_hdr"; echo "$extra_sep"; extra_row V2 '**close**'; } | base_text c_commented
unreadable_case c_commented "an example table in an HTML comment does not hide the real table with a bold close"
{ th_base; echo '> | V2 | S2 | command | terminal | - | c | d | agent | Close | - |'; } | base_text c_quoted
unreadable_case c_quoted "a blockquoted row with Close holds the merge"
{ echo "$th_hdr"; echo "$th_sep"; echo '| V1 | S1 | command | terminal | - | a | b | agent | pr | - | close |'; } | base_text c_after_pipe
unreadable_case c_after_pipe "a cell after the last pipe of a proof row holds the merge"
{ echo 'id | requirement | kind | tool | services | steps | should see | who | when | check'; echo '---|---|---|---|---|---|---|---|---|---'; echo 'V1 | S1 | command | terminal | - | a | b | agent | pr | -'; } | base_text c_noouter_pr
unreadable_case c_noouter_pr "a proof table with no outer pipes holds the merge, as before"
{ echo '<!-- | V9 | S9 | command | terminal | - | c | d | agent | close | - |'; echo '-->'; th_base; } | base_text c_hidden_close
unreadable_case c_hidden_close "a close row hidden in an HTML comment still holds the merge"
# The real proof documents (fixed copies in tests/fixtures) and their pr-only versions read as before (intent 0048 S1, S12).
fixtures="$(cd "$(dirname "$0")/fixtures" && pwd -P)"
cat "$fixtures/proof-0048.md" | base_text r48_close
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: final run" "$(G_HEAD_BRANCH=$ihead gate r48_close)" "I0048V14 the real 0048 proof.md still has close rows"
cat "$fixtures/proof-0049.md" | base_text r49_close
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: final run" "$(G_HEAD_BRANCH=$ihead gate r49_close)" "I0048V14 the real 0049 proof.md still has close rows"
sed 's/| close |/| pr |/g' "$fixtures/proof-0048.md" | base_text r48_pr
expect_eq "MERGED #7 $sha" "$(G_HEAD_BRANCH=$ihead gate r48_pr)" "I0048V14 the real 0048 proof.md with only pr rows still merges"
sed 's/| close |/| pr |/g' "$fixtures/proof-0049.md" | base_text r49_pr
expect_eq "MERGED #7 $sha" "$(G_HEAD_BRANCH=$ihead gate r49_pr)" "I0048V14 the real 0049 proof.md with only pr rows still merges"
sed 's/$/\r/' "$fixtures/proof-0048.md" | base_text r48_crlf
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: final run" "$(G_HEAD_BRANCH=$ihead gate r48_crlf)" "I0048V14 a CRLF proof.md is read with its close rows"
sed 's/| close |/| pr |/g; s/$/\r/' "$fixtures/proof-0049.md" | base_text r49_crlf_pr
expect_eq "MERGED #7 $sha" "$(G_HEAD_BRANCH=$ihead gate r49_crlf_pr)" "I0048V14 a CRLF proof.md with only pr rows still merges"
cat "$fixtures/proof-template.md" | base_text tmpl
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: final run" "$(G_HEAD_BRANCH=$ihead gate tmpl)" "I0048V14 the proof template reads as before"
sed 's/| close |/| pr |/g' "$fixtures/proof-template.md" | base_text tmpl_pr
expect_eq "MERGED #7 $sha" "$(G_HEAD_BRANCH=$ihead gate tmpl_pr)" "I0048V14 the proof template with only pr rows still merges"
# Structure, not ids (intent 0048 S12, fail closed): a row outside its table holds, whatever its id.
{ th_base; echo; echo '| P2 | S2 | command | terminal | - | c | d | agent | clsoe | - |'; } | base_text c_p2_typo
unreadable_case c_p2_typo "a P2 row with a misspelled when after a blank line holds the merge"
{ th_base; echo; echo '| P2 | S2 | command | oops |'; } | base_text c_p2_broken
unreadable_case c_p2_broken "a P2 row with broken cells after a blank line holds the merge"
{ echo "$th_hdr"; echo "$th_sep"; echo; echo '| P2 | S2 | command | terminal | - | c | d | agent | clsoe | - |'; } | base_text c_empty_then_p2
unreadable_case c_empty_then_p2 "a proof table with no rows, then a P2 typo row, holds the merge"
{ echo "$th_hdr"; echo "$th_sep"; } | base_text c_no_rows
unreadable_case c_no_rows "a proof table with no rows holds the merge"
{ th_base; echo; echo '| id | requirement | kind | tool | services | steps | should see | who | when? | check |'; echo "$th_sep"; echo '| P2 | S2 | command | terminal | - | c | d | agent | clsoe | - |'; } | base_text c_when_q
unreadable_case c_when_q "a second table with a when? column holds the merge"
{ th_base; echo; echo 'V2a | S2 | command | terminal | - | c | d | agent | clsoe | -'; } | base_text c_id_v2a
unreadable_case c_id_v2a "a row with the id V2a outside the table holds the merge"
{ th_base; echo; echo '| V 2 | S2 | command | terminal | - | c | d | agent | clsoe | - |'; } | base_text c_id_space
unreadable_case c_id_space "a row with the id V 2 outside the table holds the merge"
{ th_base; echo; echo '| [V2](x) | S2 | command | terminal | - | c | d | agent | clsoe | - |'; } | base_text c_id_link
unreadable_case c_id_link "a row with a linked id outside the table holds the merge"
{ th_base; echo; echo 'stray note | with a pipe'; } | base_text c_stray_pipe
unreadable_case c_stray_pipe "a pipe line that belongs to no table holds the merge"
{ th_base; echo '| P2 | S2 | command | terminal | - | c | d | agent | pr | - |'; } | base_text c_p_rows_ok
expect_eq "MERGED #7 $sha" "$(G_HEAD_BRANCH=$ihead gate c_p_rows_ok)" "I0048V14 a P row inside the proof table is read as a row"

# Without a changed-file count from the host, the documented limit still holds, with its own text.
big2999="$(jq -cn '[range(2999) | {filename: ("docs/generated/f" + (. | tostring) + ".md")}]')"
expect_eq "MERGED #7 $sha" "$(G_FILES="$big2999" G_CHANGED=null gate nocount_2999)" "I0048V14 without a changed file count, a list below 3000 files merges"
expect_eq "NEEDS-HUMAN-MERGE #7 $sha reason: incomplete file list" "$(G_FILES="$big" G_CHANGED=null gate nocount_3000)" "I0048V14 without a changed file count, a list of 3000 files holds the merge"
check "I0048V14 no count: the comment gives the limit in its own words" grep -q "no changed file count" "$work/nocount_3000/posted_7.md"
check "I0048V14 no count: the comment does not print an empty count" bash -c "! grep -q 'of its  changed' '$work/nocount_3000/posted_7.md'"

echo "# the reviewer verdict and review are untouched (S10)"
# A deliberate pin: changing review-head.sh means updating this digest on purpose.
# I0046 T7 moved it for the review plan consumer (S8, S9): the checks come from gabo reviewer plan.
# The digest moved for the test-edit rule of intent 0027 S29 (the review prompt),
# for the base-branch guard of intent 0032 S6, for the array-envelope unwrap the
# current engine CLIs emit (without it every review errors with no verdict line,
# seen on PR 913), and for the write-the-verdict-once line (the engine drafted
# one verdict then corrected it, failing the strict parser with both verdict
# lines on PRs 913 and 914), and for the physical log directory of the Codex
# branch (#920: pwd -P before the Codex last-message path), and for the
# OpenCode v2 credential (#1160: OPENCODE_API_KEY instead of a linked
# auth.json, which OpenCode v2 never writes), and for the owner's OpenCode default model and login database (#1442: resolve_opencode_model).
# Intent 0046 T8 (S6, S7, S18): the review plan section, the rubric names and the
# no-execution paragraph are the deliberate change of review-head.sh; the digest moves with it.
# It moved for #1618 (intent 0049 T8, S14): each check that ran leaves a record through
# gabo reviewer record, which never changes the verdict, the comment or the exit code.
# It moved for #1515: a full list keeps the matched profiles' checks (S4), and a
# project without review.profiles gets no review plan section (S14); the plan also
# gets the PR body for its worker profile line, shown in the plan section (S7).
# It moved for #1527: a tagged finding is recognized with or without its
# leading dash and normalized, the code=7 error still fails closed but its
# final comment shows the unrecognized output as untrusted text, and each
# attempt's engine log is kept beside review.log.
# It moved for intent 0048 S13 (#1702): a failed check stops the model read and product QA,
# and its code read line reads "code read: not run: checks failed".
check "review-head.sh is byte-identical to its pinned digest" \
  bash -c "echo '16424f87c2ee041aa3dacd3e4f34cb67e949817e3f5cd4b56ca30b5c176229e6  $src/review-head.sh' | sha256sum -c --status"

echo "# the merge gate is unchanged by the comment order (S13)"
# A deliberate pin: the comment order and the code read line never touch the
# gate. Changing merge-head.sh means updating this digest on purpose; it moved
# for the base-branch guard of intent 0032 S6, for the intent-pour bypass of
# human-only paths (0032 S5, D6), and for amendment A1: only a proven pour
# (every commit associated with a merged PR based on the intent branch)
# skips the configured-paths hold, and built-in paths always hold
# (reviewer findings on PRs 913 and 914), and for the intent proof.md hold
# (intent 0048 S7, T9): a change to an intent's proof.md waits for a person.
# It moved for intent 0048 T11 (S12, D7): an intent pull request whose base
# proof.md has a close row, or a proof.md that cannot be read, waits for the owner,
# and a file list shorter than the changed files of the PR waits for a person.
check "merge-head.sh is byte-identical to the pinned gate" \
  bash -c "echo 'de4d7a0456a87f2b7ba091077cbf0c4f396e2af6435fb57feedd8a231c5eef7c  $src/merge-head.sh' | sha256sum -c --status"

finish
