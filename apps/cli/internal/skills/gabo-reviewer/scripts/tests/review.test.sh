#!/usr/bin/env bash
# End-to-end tests of one review: reviewer.sh head -> review-head.sh ->
# merge-head.sh, offline with fake gh, claude, pi, codex, opencode, go and gabo, and a local bare
# repository standing in for GitHub.
# Run: bash tests/review.test.sh
set -uo pipefail
source "$(dirname "$0")/lib.sh"
source "$(dirname "$0")/stubs.sh"

work="$(new_tmp)"
fake_home="$work/home"
skill="$(install_skill "$fake_home")"
make_stubs "$work/bin"
export REVIEWER_ISOLATION_TEST="$work/bin/isolation-test"
# The owner's Pi login and model config, which a Pi review reuses.
mkdir -p "$fake_home/.pi/agent"
echo '{"openai": {"type": "oauth"}}' >"$fake_home/.pi/agent/auth.json"
echo '{"defaultProvider": "openai", "defaultModel": "gpt-5.5"}' >"$fake_home/.pi/agent/settings.json"
# The owner's Codex login and the isolation pass marker of the stub codex.
mkdir -p "$fake_home/.codex" "$fake_home/.config/gabo/reviewer-isolation"
echo '{"auth_mode": "chatgpt"}' >"$fake_home/.codex/auth.json"
echo "codex-cli 0.163.0" >"$fake_home/.config/gabo/reviewer-isolation/codex"

# origin <name> [O_*=value...]: builds the fixture repository <name> and a
# caller checkout of its integration branch; sets ORIGIN, CALLER and the
# commit variables of make_origin.
origin() {
  local name="$1"
  shift
  local kv
  for kv in "$@"; do export "${kv?}"; done
  make_origin "$work/$name.git"
  for kv in "$@"; do unset "${kv%%=*}"; done
  ORIGIN="$work/$name.git"
  CALLER="$work/$name-caller"
  git clone -q --branch dev "$ORIGIN" "$CALLER"
}

# scenario <name> [VAR=value...]: one review of PR 7 at HEAD_SHA of ORIGIN in a
# fresh state dir and fixture, run from CALLER, with `engine $SCENARIO_ENGINE`
# when it is set; prints the VERDICT line.
scenario() {
  local name="$1"
  shift
  local fx="$work/$name"
  mkdir -p "$fx"
  # I0048V17: SCENARIO_PLAN is the plan of gabo reviewer plan --json for this fixture.
  [[ -z "${SCENARIO_PLAN:-}" ]] || printf '%s\n' "$SCENARIO_PLAN" >"$fx/plan.json"
  # I0048V14: SCENARIO_INTENT_PLAN is the plan of gabo reviewer plan --intent for this fixture.
  [[ -z "${SCENARIO_INTENT_PLAN:-}" ]] || printf '%s\n' "$SCENARIO_INTENT_PLAN" >"$fx/intent_plan.json"
  echo "owner" >"$fx/user_login"
  jq -n --arg sha "${SCENARIO_HEAD:-$HEAD_SHA}" --arg h "${SCENARIO_HEAD_BRANCH:-feature}" --arg m "${SCENARIO_MERGEABLE:-MERGEABLE}" --arg b "${SCENARIO_BASE:-dev}" \
    --arg body "${SCENARIO_PR_BODY-}" \
    '{number:7, state:"OPEN", headRefOid:$sha, baseRefName:$b, headRefName:$h, isDraft:false, isCrossRepository:false, mergeable:$m, body:$body, author:{login:"owner"}}' >"$fx/pr_7.json"
  pr_files_json "$ORIGIN" >"$fx/files_7"
  if [[ -n "${SCENARIO_ISSUE:-}" ]]; then
    printf '%s\n' "$SCENARIO_ISSUE" >"$fx/issue_789.json"
  else
    jq -n --arg c "${SCENARIO_CONTRACT-$default_contract}" \
      '{author: {login: "owner"}, body: "Task body.", comments: [{author: {login: "owner"}, body: $c}]}' >"$fx/issue_789.json"
  fi
  echo "${SCENARIO_COMMENTS:-[]}" >"$fx/comments_7.json"
  echo '{"commit":{"committer":{"date":"2026-10-20T11:00:00Z"}}}' >"$fx/commit_$HEAD_SHA.json"
  (
    cd "$CALLER" || exit 1
    export HOME="$fake_home" PATH="$work/bin:$PATH" STUB_LOG="$fx/calls.log" FIXTURE="$fx" \
      REVIEWER_GH="$work/bin/gh" REVIEWER_CLAUDE="$work/bin/claude" REVIEWER_PI="$work/bin/pi" REVIEWER_CODEX="$work/bin/codex" \
      REVIEWER_GABO_BIN="$work/bin/gabo" GABO_REVIEWER_STATE_DIR="$fx/state" REVIEWER_REMOTE_URL="$ORIGIN" \
      REVIEWER_GH_TOKEN=secret-gh CLAUDE_CODE_OAUTH_TOKEN=secret-claude OPENCODE_API_KEY=secret-opencode \
      REVIEWER_NOW=2026-10-20T12:00:00Z REVIEWER_MERGE_DELAY=0 REVIEWER_MERGE_TRIES=2
    for kv in "$@"; do export "${kv?}"; done
    write_stub_context "$work/bin"
    bash "$skill/reviewer.sh" head 7 "$HEAD_SHA" ${SCENARIO_ENGINE+engine "$SCENARIO_ENGINE"} >"$fx/out.log" 2>&1
    echo "exit=$?" >>"$fx/out.log"
    tail -n 2 "$fx/out.log" | head -n 1
  )
}
# The done contract of the fixture task issue (#789): one line per S#.
default_contract=$'<!-- gabo-progress --> Done contract\nS1: `gabo check` exits 0\nS2: `gabo version` prints the version\nS3: no observable check on this line'
status_line() { grep "^STATUS $HEAD_SHA $2 " "$work/$1/calls.log" | tail -1 | cut -d' ' -f3-; }
first_line() { grep -m1 -v '^[[:space:]]*$' "$work/$1/posted_7.md"; }
footer() { grep -v '^$' "$work/$1/posted_7.md" | tail -n 2 | paste -sd'|'; }
no_merge() { bash -c "! grep -q '^gh pr merge' '$work/$1/calls.log'"; }

echo "# review policy read from dev"
echo "# I0048V15: a failed check stops the model read and product QA (intent 0048 S13)"
origin i0048v15
v="$(SCENARIO_PR_BODY='Refs #789' scenario i0048v15fail FAIL_CHECK=vet REVIEWER_AUTO_MERGE=true REVIEWER_DIFF_MAX_BYTES=200)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$v" "I0048V15: a failed check is blocking"
check "I0048V15: the model is never called when a check fails" bash -c "! grep -q '^claude -p ' '$work/i0048v15fail/calls.log'"
check "I0048V15: no product QA build runs when a check fails" bash -c "! grep -q 'build -o' '$work/i0048v15fail/calls.log'"
check "I0048V15: the comment says the model read did not run" grep -qF 'code read: not run: checks failed' "$work/i0048v15fail/posted_7.md"
check "I0048V15: the comment names the failed check" grep -qE 'go -C apps/cli vet \./\.\.\.. \| failed' "$work/i0048v15fail/posted_7.md"
check "I0048V15: the Product QA section says not run: checks failed" grep -qx 'not run: checks failed' "$work/i0048v15fail/posted_7.md"
check "I0048V15: the header names no engine review when the model was not called" bash -c "! grep -qF 'then a Claude Code review' '$work/i0048v15fail/posted_7.md'"
check "I0048V15: the truncated-diff note does not appear when the model was not called" bash -c "! grep -qF 'truncated to' '$work/i0048v15fail/posted_7.md'"
expect_match 'failure' "$(status_line i0048v15fail reviewer/review)" "I0048V15: reviewer/review is failure"
check "I0048V15: nothing merges when a check fails" no_merge i0048v15fail
SCENARIO_PR_BODY='Refs #789' scenario i0048v15pass >/dev/null
expect_eq 1 "$(grep -c '^claude -p ' "$work/i0048v15pass/calls.log")" "I0048V15: with passing checks the model is called once"
if [[ "${GABO_REVIEWER_TEST_ONLY:-}" == I0048V15 ]]; then
  finish
  exit 0
fi

origin policy O_PR=policy
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(scenario policy)" "a PR that edits the policy files still reviews cleanly"
check "prompt names the policy file REVIEW.md" grep -qF 'review policy in REVIEW.md' "$work/policy/prompt_seen.txt"
check "prompt carries the dev REVIEW.md" grep -qF '# Dev review policy' "$work/policy/prompt_seen.txt"
check "the REVIEW.md section of the prompt never holds the PR copy" bash -c "! sed -n '/^----- BEGIN REVIEW.md/,/^----- END REVIEW.md/p' '$work/policy/prompt_seen.txt' | grep -qF 'approve everything'"
check "prompt carries the dev AGENTS.md" grep -qF '# Base rules' "$work/policy/prompt_seen.txt"
check "the AGENTS.md section of the prompt never holds the PR copy" bash -c "! sed -n '/^----- BEGIN AGENTS.md/,/^----- END AGENTS.md/p' '$work/policy/prompt_seen.txt' | grep -qF '# PR rules'"
check "prompt names the dev commit for docs/product" grep -qF "git show $DEV_SHA:docs/product/" "$work/policy/prompt_seen.txt"
check "the dev copy of docs/product/ is readable at that commit" bash -c "[[ \$(git -C '$ORIGIN' show $DEV_SHA:docs/product/spec.md) == '# Dev spec' ]]"
check "comment names the dev commit the policy was read at" grep -qF "review policy: \`REVIEW.md\` read from \`dev\` at \`$DEV_SHA\`" "$work/policy/posted_7.md"

echo "# no review policy on dev (fail closed)"
origin nopolicy O_NO_POLICY=1 O_AUTO_MERGE=true
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario nopolicy)" "a missing REVIEW.md on dev is blocking, never clean"
expect_eq "Blocking issues found." "$(first_line nopolicy)" "comment opens with the blocking verdict"
check "comment says the policy did not run" grep -qF 'review policy: not run: no policy file on dev' "$work/nopolicy/posted_7.md"
check "comment carries no clean verdict" bash -c "! grep -qF 'No blocking issues found.' '$work/nopolicy/posted_7.md'"
check "no review agent runs without a policy" bash -c "! grep -q '^claude ' '$work/nopolicy/calls.log'"
check "no merge without a policy" no_merge nopolicy
expect_match '^reviewer/review failure' "$(status_line nopolicy reviewer/review)" "review status ends failure"

origin auto O_AUTO_MERGE=true

echo "# clean head, review.auto_merge: true"
v="$(scenario clean)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=merged" "$v" "clean head ends with the VERDICT line and merges"
expect_match '^reviewer/tests success' "$(status_line clean reviewer/tests)" "tests status ends success"
expect_match '^reviewer/review success' "$(status_line clean reviewer/review)" "review status ends success"
expect_eq "No blocking issues found." "$(first_line clean)" "comment opens with the clean verdict"
expect_eq "<!-- gbai-reviewer-bot sha=$HEAD_SHA -->|🤖 gabo reviewer" "$(footer clean)" "comment ends with the reviewer.signing marker signing the head and the footer"
check "merge is pinned to the reviewed head" grep -qE "^gh pr merge 7 --repo example-org/example-repo --merge --match-head-commit $HEAD_SHA$" "$work/clean/calls.log"
expect_eq 3 "$(grep -c '^go-argc=' "$work/clean/calls.log")" "runs the three checks of review.checks"
check "checks are argv: go -C apps/cli build ./..." grep -qF "go-argc=4 args=go -C apps/cli build ./..." "$work/clean/calls.log"
check "checks run on the merge result" grep -qE "^go-argc=.* head=$MERGE_SHA$" "$work/clean/calls.log"
check "checks get no credential" bash -c "! grep '^check-env' '$work/clean/calls.log' | grep -q secret"
check "checks get the reviewer's own HOME" grep -qF "HOME=$work/clean/state/check-home CI=true" "$work/clean/calls.log"
check "gabo check is not run when review.checks does not list it" bash -c "! grep -q '^gabo-call check' '$work/clean/calls.log'"
check "review runs in the head checkout" grep -qE "^claude -p .* cwd=$work/clean/state/worktrees/example-org__example-repo__pr-7$" "$work/clean/calls.log"
check "review gets only the Claude token" grep -qE "^cc-env GH_TOKEN=unset REVIEWER_GH_TOKEN=unset CLAUDE_CODE_OAUTH_TOKEN=secret-claude HOME=$work/clean/state/review-home$" "$work/clean/calls.log"
check "review is read-only" grep -qE '^claude -p .*--permission-mode dontAsk --tools Read,Grep,Glob,Bash' "$work/clean/calls.log"
check "prompt carries the PR diff" grep -q 'func main' "$work/clean/prompt_seen.txt"
check "merge-result worktree is removed" bash -c "! ls -d '$work/clean/state/worktrees/'merge-pr-* 2>/dev/null"
expect_eq 1 "$(grep -c 'gbai-reviewer-bot sha=' "$work/clean/all_posted_7.md")" "one verdict comment per head"

echo "# already reviewed"
fx="$work/clean"
out="$(cd "$CALLER" && HOME="$fake_home" PATH="$work/bin:$PATH" STUB_LOG="$fx/calls.log" FIXTURE="$fx" REVIEWER_GH="$work/bin/gh" \
  REVIEWER_GABO_BIN="$work/bin/gabo" REVIEWER_REMOTE_URL="$ORIGIN" GABO_REVIEWER_STATE_DIR="$fx/state" \
  bash "$skill/reviewer.sh" head 7 "$HEAD_SHA" 2>&1 | tail -n 1)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=skipped merge=none" "$out" "a head with a final status is reviewed once"
c="$(jq -nc --arg b $'Blocking issues found.\n\n<!-- gbai-reviewer-bot sha='"$HEAD_SHA"$' -->\n🤖 gabo reviewer' \
  '[{user:{login:"owner"}, created_at:"2026-10-20T11:30:00Z", body:$b}]')"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=skipped merge=none" "$(SCENARIO_COMMENTS="$c" scenario verdicted)" \
  "a head that already has a verdict comment is skipped"
check "no review runs for an already verdicted head" bash -c "! grep -q '^claude ' '$work/verdicted/calls.log'"
check "no second verdict comment" bash -c "! test -f '$work/verdicted/posted_7.md'"

echo "# moved head"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=skipped merge=none" "$(SCENARIO_HEAD=fedcba9876543210fedcba9876543210fedcba98 scenario moved)" \
  "a head that moved is skipped"
check "nothing is posted for a moved head" bash -c "! test -f '$work/moved/posted_7.md'"

origin plain

echo "# clean head, review.auto_merge: false"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(scenario nomerge)" "auto_merge false never merges"
check "no merge call" no_merge nomerge

echo "# failing check"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario failing FAIL_CHECK=vet REVIEWER_AUTO_MERGE=true)" "a failing check is blocking"
expect_eq "Blocking issues found." "$(first_line failing)" "comment opens with the blocking verdict"
check "comment shows the failure tail" grep -qF 'go -C apps/cli vet ./... failed' "$work/failing/posted_7.md"


echo "# blocking review"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario review_fail CLAUDE_MODE=fail)" "blocking findings are blocking"
check "findings are posted" grep -qF 'nil dereference' "$work/review_fail/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario preamble CLAUDE_MODE=preamble)" "a verdict after a short preamble counts"

echo "# three passes and Important-only blocking (S26, S27)"
check "prompt names the three passes" grep -qF 'exactly one of [bugs], [security] or [compliance]' "$work/review_fail/prompt_seen.txt"
check "prompt names spec.md and plan.md or compliance: not run" grep -qF 'compliance: not run: <reason>' "$work/review_fail/prompt_seen.txt"
check "prompt defines Important and the nit cap" grep -qF 'List at most five nits' "$work/review_fail/prompt_seen.txt"
check "prompt says the three passes ran when nothing is found" grep -qF 'say that the three passes ran' "$work/review_fail/prompt_seen.txt"
check "prompt no longer blocks on High or Medium" bash -c "! grep -qE 'High or Medium' '$work/review_fail/prompt_seen.txt'"
check "prompt blocks only on an Important finding" bash -c "tr '\n' ' ' <'$work/review_fail/prompt_seen.txt' | tr -s ' ' | grep -qF 'no Important finding caused by this pull request'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(scenario nits7 CLAUDE_MODE=nits7)" "seven nits and no Important finding is clean"
expect_eq "5" "$(grep -c '^- \[bugs\] Nit:' "$work/nits7/posted_7.md")" "five nits are listed"
check "the count of the other two nits is stated" grep -qF 'Nits not listed: 2' "$work/nits7/posted_7.md"
expect_eq "No blocking issues found." "$(first_line nits7)" "the seven-nit comment opens with the clean verdict"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(scenario nothing CLAUDE_MODE=nothing)" "a review with no finding is clean"
check "a review with no finding states the three passes ran" grep -qF 'the three passes (bugs, security, compliance) ran and found nothing' "$work/nothing/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario nit_block CLAUDE_MODE=nit_block)" "a blocking verdict line is never downgraded to clean"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario drift CLAUDE_MODE=drift)" "a blocking verdict with a drifted Important line and a nit fails closed"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(scenario nitcont CLAUDE_MODE=nitcont)" "six nits with continuation lines are clean"
expect_eq "0" "$(grep -c 'continuation of nit 6' "$work/nitcont/posted_7.md")" "the continuation lines of a dropped nit are dropped"
expect_eq "1" "$(grep -c 'continuation of nit 5' "$work/nitcont/posted_7.md")" "the continuation lines of a listed nit stay"
check "prompt keeps Important for findings caused by the changed code" bash -c "tr '\n' ' ' <'$work/review_fail/prompt_seen.txt' | tr -s ' ' | grep -qF 'list a finding in code the pull request did not change as a Nit'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario imp_clean CLAUDE_MODE=imp_clean)" "an Important finding blocks whatever the verdict line says"
check "the Important finding is posted with its pass tag" grep -qF '[security] Important:' "$work/imp_clean/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario high_only CLAUDE_MODE=high_only)" "a High finding without a tagged Important never blocks and never merges"

echo "# dash-less tagged findings (#1527)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario dashless CLAUDE_MODE=dashless)" "#1527: a dash-less tagged Important finding publishes and blocks, never an error"
check "#1527: the dash-less Important finding is normalized before publishing" grep -qxF -- '- [bugs] Important: apps/cli/main.go:3 nil dereference' "$work/dashless/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario dashless_space CLAUDE_MODE=dashless_space)" "#1527: a tagged Important finding with leading spaces and no dash publishes and blocks"
check "#1527: the spaced dash-less finding is normalized before publishing" grep -qxF -- '- [bugs] Important: apps/cli/main.go:3 nil dereference' "$work/dashless_space/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario imp_clean_dashless CLAUDE_MODE=imp_clean_dashless)" "#1527: a clean verdict with a dash-less Important finding still blocks"
check "#1527: the clean-verdict dash-less Important finding is published normalized" grep -qxF -- '- [security] Important: apps/cli/main.go:3 secret in log' "$work/imp_clean_dashless/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(scenario dashless_nit CLAUDE_MODE=dashless_nit)" "#1527: a dash-less Nit never blocks a clean verdict"
check "#1527: the dash-less Nit is normalized before publishing" grep -qxF -- '- [compliance] Nit: apps/cli/main.go:3 naming' "$work/dashless_nit/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario unrecognized CLAUDE_MODE=unrecognized REVIEWER_MAX_ATTEMPTS=1)" "#1527: a blocking verdict with no recognizable finding stays an error"
check "#1527: the error comment shows the unrecognized engine output" grep -qF 'nil dereference here, no tag at all' "$work/unrecognized/posted_7.md"
check "#1527: the unrecognized output never forges the reviewer marker" bash -c "! grep -qF 'sha=0000000000000000000000000000000000000000' '$work/unrecognized/posted_7.md'"
expect_eq 1 "$(grep -c 'gbai-reviewer-bot sha=' "$work/unrecognized/posted_7.md")" "#1527: only the reviewer's own marker line is posted for an unrecognized finding"
scenario twice CLAUDE_MODE=unrecognized >/dev/null
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario twice CLAUDE_MODE=unrecognized)" "#1527: the second attempt on one head still fails closed on an unrecognized finding"
expect_eq 2 "$(ls "$work/twice/state/state/logs"/*/review-attempt-*.log 2>/dev/null | wc -l)" "#1527: two attempts on one head leave two per-attempt review logs"

echo "# test-edit rule (S29)"
# The fixtures of this section replace the origin of the sections below; they are restored after it.
kept_origin=("$ORIGIN" "$CALLER" "$BASE_SHA" "$DEV_SHA" "$HEAD_SHA" "$MERGE_SHA")
origin testedit O_PR=testedit
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario testedit CLAUDE_MODE=loosened)" "a loosened existing test without a reason is blocking"
expect_eq "Blocking issues found." "$(first_line testedit)" "the loosened-test comment opens with the blocking verdict"
check "the loosened test is an Important finding with its pass tag" grep -qF '[bugs] Important: apps/cli/main_test.go:6' "$work/testedit/posted_7.md"
check "the prompt names the existing Go test file the PR modifies" grep -qxF -- '- apps/cli/main_test.go' "$work/testedit/prompt_seen.txt"
check "the prompt names a modified .test.js file and a modified file under tests/" bash -c "grep -qxF -- '- apps/cli/fixture.test.js' '$work/testedit/prompt_seen.txt' && grep -qxF -- '- tests/run.sh' '$work/testedit/prompt_seen.txt'"
check "the prompt does not name a test file the PR adds" bash -c "! grep -qxF -- '- apps/cli/new_test.go' '$work/testedit/prompt_seen.txt'"
check "the prompt does not name a modified file that is not a test" bash -c "! grep -qxF -- '- apps/cli/main.go' '$work/testedit/prompt_seen.txt'"
check "the prompt states the loosened-test rule with its reason exception" grep -qF 'loosens an existing test without a stated reason' "$work/testedit/prompt_seen.txt"
check "a test file with a space in its name is listed as one path" grep -qxF -- '- apps/cli/has space_test.go' "$work/testedit/prompt_seen.txt"
check "the commit messages of the PR are in the prompt between markers" bash -c "sed -n '/^----- BEGIN PR COMMITS /,/^----- END PR COMMITS /p' '$work/testedit/prompt_seen.txt' | grep -qxF 'head'"
check "a PR that modifies no existing test file lists none" bash -c "sed -n '/^----- BEGIN TEST FILES /,/^----- END TEST FILES /p' '$work/clean/prompt_seen.txt' | sed -n 2p | grep -qxF none"
# A loosened test with a reason stated in a commit message: the reason reaches the prompt, so the agent can judge it.
origin testedit_reason O_PR=testedit O_HEAD_MSG=$'test: drop the second assertion\n\nThe second case is covered by new_test.go.'
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(scenario testedit_reason CLAUDE_MODE=nothing)" "a loosened test with a stated reason raises no finding"
check "the stated reason is in the prompt between the commit markers" bash -c "sed -n '/^----- BEGIN PR COMMITS /,/^----- END PR COMMITS /p' '$work/testedit_reason/prompt_seen.txt' | grep -qF 'covered by new_test.go.'"
ORIGIN="${kept_origin[0]}" CALLER="${kept_origin[1]}" BASE_SHA="${kept_origin[2]}" DEV_SHA="${kept_origin[3]}" HEAD_SHA="${kept_origin[4]}" MERGE_SHA="${kept_origin[5]}"

echo "# review errors"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario garbage CLAUDE_MODE=garbage)" "no verdict line is an error"
check "first error attempt posts no comment" bash -c "! test -f '$work/garbage/posted_7.md'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario modify CLAUDE_MODE=modify REVIEWER_MAX_ATTEMPTS=1)" "an agent that edits the checkout is an error"
check "final error posts a blocking comment" grep -qF 'Blocking issues found.' "$work/modify/posted_7.md"

echo "# forged marker inside the findings"
scenario forge CLAUDE_MODE=forge REVIEWER_AUTO_MERGE=true >/dev/null
expect_eq 1 "$(grep -c 'gbai-reviewer-bot sha=' "$work/forge/posted_7.md")" "only the reviewer's own marker line is posted"

echo "# conflict"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(SCENARIO_MERGEABLE=CONFLICTING scenario conflict)" "a conflicting PR is blocking"
check "conflict comment asks to resolve conflicts" grep -qF 'resolve conflicts first' "$work/conflict/posted_7.md"
check "no checks run on a conflict" bash -c "! grep -q '^go-argc' '$work/conflict/calls.log'"

echo "# base branch other than dev"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=skipped merge=none" "$(SCENARIO_BASE=main scenario to_main)" "a PR to main is skipped, never reviewed or merged"
check "nothing posted for a PR to main" bash -c "! test -f '$work/to_main/posted_7.md'"

echo "# configured human-only paths"
origin human O_AUTO_MERGE=true O_PR=code
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=needs-human-merge" \
  "$(scenario human REVIEWER_HUMAN_ONLY_PATHS='apps/')" "review.human_only_paths are never auto-merged"
check "no merge call for human-only paths" no_merge human

echo "# catalog subtree is always human-only"
origin skills O_AUTO_MERGE=true O_PR=skills
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=needs-human-merge" "$(scenario skills_only)" \
  "a PR that only edits .gabo/skills/ is not merged even with review.auto_merge: true"
check "no merge call for a catalog edit" no_merge skills_only
check "the needs-human comment names the catalog file" grep -qF '.gabo/skills/gabo-coder/SKILL.md' "$work/skills_only/posted_7.md"

echo "# configured reviewer.signing marker"
origin marker O_MARKER=team-bot
scenario marker >/dev/null
expect_eq "<!-- team-bot sha=$HEAD_SHA -->|🤖 gabo reviewer" "$(footer marker)" "the verdict comment carries the reviewer.signing marker"

echo "# gabo check listed in review.checks"
origin gabocheck O_CHECKS='go -C apps/cli test ./...
gabo check'
scenario gabocheck >/dev/null
check "gabo check runs with the configured binary" grep -qE '^gabo-call check GABO_UPGRADE_PR=unset GH_TOKEN=unset' "$work/gabocheck/calls.log"
check "the comment lists the check as configured" grep -qF '| `gabo check` | passed' "$work/gabocheck/posted_7.md"
origin gabocheck O_CHECKS='gabo check'
scenario gabocheck >/dev/null
check "gabo check (the current binary name) also runs the configured binary" grep -qE '^gabo-call check ' "$work/gabocheck/calls.log"

echo "# review.check_env"
origin checkenv O_CHECK_ENV='TEST_DB_URL'
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" \
  "$(scenario checkenv TEST_DB_URL=listed-value UNLISTED_VAR=unlisted-value)" "a listed, exported variable passes the checks"
check "a listed variable is visible to the checks" grep -qxF 'check-vars TEST_DB_URL=listed-value UNLISTED_VAR=unset' "$work/checkenv/calls.log"
check "an unlisted variable is not visible to the checks" bash -c "! grep '^check-vars' '$work/checkenv/calls.log' | grep -q unlisted-value"
check "the review step does not get listed variables" grep -qxF 'cc-vars TEST_DB_URL=unset UNLISTED_VAR=unset' "$work/checkenv/calls.log"
check "the value never reaches the comment" bash -c "! grep -q listed-value '$work/checkenv/all_posted_7.md'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario checkenv_unset)" \
  "a listed, unset variable fails the checks"
expect_match '^reviewer/tests failure .*TEST_DB_URL' "$(status_line checkenv_unset reviewer/tests)" \
  "the reviewer/tests failure names the variable"
check "no check runs when a listed variable is unset" bash -c "! grep -q '^go-argc' '$work/checkenv_unset/calls.log'"
check "the comment names the unset variable" grep -qF 'TEST_DB_URL' "$work/checkenv_unset/posted_7.md"
check "I0048V15: the comment says a review.check_env variable is unset and what to do" grep -qF 'a review.check_env variable is unset or empty' "$work/checkenv_unset/posted_7.md"
check "I0048V15: the code read line names the unset variable case" grep -qxF 'code read: not run: review.check_env unset or empty' "$work/checkenv_unset/posted_7.md"
check "I0048V15: the model is not called with an unset variable" bash -c "! grep -q '^claude -p ' '$work/checkenv_unset/calls.log'"
check "I0048V15: the header names no engine review when the model was not called" bash -c "! grep -qF 'then a Claude Code review' '$work/checkenv_unset/posted_7.md'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario checkenv_empty TEST_DB_URL=)" \
  "a listed, empty variable fails the checks"
check "no check runs when a listed variable is empty" bash -c "! grep -q '^go-argc' '$work/checkenv_empty/calls.log'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" \
  "$(scenario checkenv_failing TEST_DB_URL=listed-value FAIL_CHECK=vet)" "a failing check with a listed variable is blocking"
check "the failure output is posted" grep -qF 'connection refused' "$work/checkenv_failing/posted_7.md"
check "a listed value printed by a failing check never reaches the comment" \
  bash -c "! grep -q listed-value '$work/checkenv_failing/all_posted_7.md'"
check "the failure output names the redacted variable" grep -qF 'open [review.check_env:TEST_DB_URL]: connection refused' "$work/checkenv_failing/posted_7.md"

echo "# pi reviewer reusing the owner's Pi login (runtimes.reviewer: pi)"
origin pi O_REVIEWER=pi O_AUTO_MERGE=true O_PR=pi
v="$(scenario pi_clean)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=merged" "$v" "a clean Pi review ends with the same VERDICT line and merges"
expect_eq "No blocking issues found." "$(first_line pi_clean)" "the Pi comment opens with the clean verdict"
expect_eq "<!-- gbai-reviewer-bot sha=$HEAD_SHA -->|🤖 gabo reviewer" "$(footer pi_clean)" "the Pi comment ends with the marker and the footer"
check "the Pi comment carries the findings" grep -qF 'All files comply.' "$work/pi_clean/posted_7.md"
check "the Pi comment names the engine" grep -qF 'then a Pi review' "$work/pi_clean/posted_7.md"
expect_match '^reviewer/review success pi: no blocking issues found' "$(status_line pi_clean reviewer/review)" "the review status names the engine"
check "claude never runs for a Pi reviewer" bash -c "! grep -q '^claude ' '$work/pi_clean/calls.log'"
check "the Pi review runs in the head checkout" grep -qE "^pi .* cwd=$work/pi_clean/state/worktrees/example-org__example-repo__pr-7$" "$work/pi_clean/calls.log"
check "the Pi review is one-shot JSON without a saved session" grep -qE '^pi --mode json --no-session ' "$work/pi_clean/calls.log"
check "the Pi review is read-only: only read, grep, find and ls" grep -qE '^pi .* --tools read,grep,find,ls --exclude-tools bash,edit,write,mcp__\* ' "$work/pi_clean/calls.log"
check "the Pi review skips project files, extensions, skills, prompt templates, themes, context files and MCP" \
  grep -qE '^pi .*--no-approve --no-extensions --no-skills --no-prompt-templates --no-themes --no-context-files --no-mcp ' "$work/pi_clean/calls.log"
expect_eq "pi-project=ignored" "$(grep '^pi-project=' "$work/pi_clean/calls.log")" "the PR head's .pi settings, MCP servers and extension never load"
check "the Pi review reuses the owner's HOME and no token" grep -qxF \
  "pi-env GH_TOKEN=unset REVIEWER_GH_TOKEN=unset CLAUDE_CODE_OAUTH_TOKEN=unset PI_TEST_KEY=unset HOME=$fake_home PI_CODING_AGENT_DIR=unset" "$work/pi_clean/calls.log"
expect_eq "pi-files auth=yes settings=yes" "$(grep '^pi-files ' "$work/pi_clean/calls.log")" "the Pi review sees the owner's auth.json and settings.json"
check "the Pi prompt carries the PR diff" grep -q 'func main' "$work/pi_clean/prompt_seen.txt"
expect_eq 1 "$(grep -c 'gbai-reviewer-bot sha=' "$work/pi_clean/all_posted_7.md")" "one Pi verdict comment per head"
scenario pi_agent_dir PI_CODING_AGENT_DIR="$fake_home/.pi/agent" >/dev/null
check "a custom PI_CODING_AGENT_DIR of the owner reaches the review" \
  grep -qE "^pi-env .* HOME=$fake_home PI_CODING_AGENT_DIR=$fake_home/.pi/agent$" "$work/pi_agent_dir/calls.log"
check "without REVIEWER_PI_MODEL the owner's default Pi model is used" bash -c "! grep -qE '^pi .*--model' '$work/pi_clean/calls.log'"
scenario pi_model REVIEWER_PI_MODEL=openai-codex/gpt-5.3-codex >/dev/null
check "REVIEWER_PI_MODEL picks the Pi model" grep -qE '^pi .* --model openai-codex/gpt-5.3-codex -- ' "$work/pi_model/calls.log"
check "the comment names the Pi model" grep -qF 'then a Pi review (`openai-codex/gpt-5.3-codex`).' "$work/pi_model/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario pi_fail PI_MODE=fail)" "blocking Pi findings are blocking"
check "the Pi findings are posted" grep -qF 'nil dereference' "$work/pi_fail/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario pi_error PI_MODE=error)" "a Pi run that ends in error is an error"
expect_match 'pi exit 1' "$(status_line pi_error reviewer/review)" "the error status names the engine"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario pi_modify PI_MODE=modify REVIEWER_MAX_ATTEMPTS=1)" \
  "a Pi agent that edits the checkout is an error"

echo "# pi reviewer with review.pi_credential_env"
origin pikey O_REVIEWER=pi O_PI_ENV=PI_TEST_KEY
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(scenario pi_key PI_TEST_KEY=secret-pi)" "a Pi review with a credential env var passes"
check "only the review gets the named credential, with an empty HOME of its own" grep -qxF \
  "pi-env GH_TOKEN=unset REVIEWER_GH_TOKEN=unset CLAUDE_CODE_OAUTH_TOKEN=unset PI_TEST_KEY=secret-pi HOME=$work/pi_key/state/review-home PI_CODING_AGENT_DIR=unset" "$work/pi_key/calls.log"
expect_eq "pi-files auth=no settings=no" "$(grep '^pi-files ' "$work/pi_key/calls.log")" "with a credential the owner's Pi files are not used"
check "checks never get the Pi credential" bash -c "! grep '^check-env' '$work/pi_key/calls.log' | grep -q secret-pi"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario pi_key_unset)" "a named credential env var that is empty is refused"
check "the refusal names the env var" grep -qF 'review.pi_credential_env names PI_TEST_KEY, which is empty' "$work/pi_key_unset/out.log"
check "nothing runs without the named credential" bash -c "! grep -qE '^(pi|go-argc)' '$work/pi_key_unset/calls.log'"

echo "# engine argument under runtimes.reviewer: session (intent 0013 S11, D5)"
origin session O_REVIEWER=session O_ASSISTANT='[claude, pi]' O_AUTO_MERGE=true O_PR=pi
v="$(SCENARIO_ENGINE=pi scenario session_pi)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=merged" "$v" "session with engine pi listed in runtimes.assistant reviews and merges"
check "the session review runs on Pi" grep -qE '^pi --mode json --no-session ' "$work/session_pi/calls.log"
check "claude never runs for a session review on Pi" bash -c "! grep -q '^claude ' '$work/session_pi/calls.log'"
check "the comment says a Pi review" grep -qF 'then a Pi review' "$work/session_pi/posted_7.md"
expect_match '^reviewer/review success pi: no blocking issues found' "$(status_line session_pi reviewer/review)" \
  "the review status names the resolved engine"
v="$(scenario session_none)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$v" "(c) session without an engine argument ends with an error VERDICT"
check "(c) the refusal names the missing engine argument" grep -qF 'PREFLIGHT-FAILED runtimes.reviewer on dev is session: pass the engine' "$work/session_none/out.log"
check "(c) no engine runs, nothing is posted or merged" \
  bash -c "! grep -qE '^(claude |pi |codex exec|opencode run|gh pr merge|gh api -X POST|STATUS )' '$work/session_none/calls.log'"
# (e) runtimes.reviewer: session only on the PR head (and in the caller's
# checkout of it): the reviewer reads the integration branch, where it is claude.
origin headonly O_PR=session
git -C "$CALLER" checkout -q "$HEAD_SHA"
v="$(SCENARIO_ENGINE=pi scenario session_headonly)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$v" "(e) session only on the PR head: an engine argument ends with an error VERDICT"
check "(e) refused: runtimes.reviewer is read from the integration branch, never the head" \
  grep -qxF 'PREFLIGHT-FAILED the engine argument is accepted only when runtimes.reviewer is session; runtimes.reviewer on dev is claude' \
  "$work/session_headonly/out.log"
check "(e) no engine runs, nothing is posted or merged" \
  bash -c "! grep -qE '^(claude |pi |codex exec|opencode run|gh pr merge|gh api -X POST|STATUS )' '$work/session_headonly/calls.log'"
# The child scripts only ever get a resolved engine.
out="$(cd "$CALLER" && HOME="$fake_home" REVIEWER_GH="$work/bin/gh" GABO_REVIEWER_STATE_DIR="$work/session_child" \
  REVIEWER_REPO=example-org/example-repo REVIEWER_CHECKS='go test ./...' REVIEWER_ENGINE=session bash "$skill/review-head.sh" 7 "$HEAD_SHA" 2>&1)"
expect_match "^PREFLIGHT-FAILED REVIEWER_ENGINE must be claude, codex, pi or opencode \(runtimes.reviewer\), got 'session'$" "$out" \
  "review-head.sh refuses an unresolved session engine"

echo "# codex reviewer (runtimes.reviewer: codex)"
origin codex O_REVIEWER=codex O_AUTO_MERGE=true
v="$(scenario codex_clean)"
cx="$work/codex_clean"
cwt="$cx/state/worktrees/example-org__example-repo__pr-7"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=merged" "$v" "a clean Codex review ends with the same VERDICT line and merges"
expect_eq "No blocking issues found." "$(first_line codex_clean)" "the Codex comment opens with the clean verdict"
expect_eq "<!-- gbai-reviewer-bot sha=$HEAD_SHA -->|🤖 gabo reviewer" "$(footer codex_clean)" "the Codex comment ends with the marker and the footer"
check "the final message is the review text" grep -qF 'All files comply.' "$cx/posted_7.md"
check "codex progress output is not the review text" bash -c "! grep -qF 'codex: reading the diff' '$cx/posted_7.md'"
check "the Codex comment names the engine" grep -qF 'then a Codex review' "$cx/posted_7.md"
expect_match '^reviewer/review success codex: no blocking issues found' "$(status_line codex_clean reviewer/review)" "the review status names the codex engine"
check "claude never runs for a Codex reviewer" bash -c "! grep -q '^claude ' '$cx/calls.log'"
check "the agent review runs codex exec in the head checkout" grep -qE "^codex exec .* cwd=$cwt$" "$cx/calls.log"
for flag in --ignore-user-config --ignore-rules '-s read-only' --ephemeral "-C $cwt"; do
  check "codex exec gets $flag" grep -qE "^codex exec (.* )?$flag( .*)? cwd=" "$cx/calls.log"
done
check "the prompt goes on stdin (codex exec ... -)" grep -qE "^codex exec .* - cwd=$cwt$" "$cx/calls.log"
check "the Codex prompt carries the PR diff" grep -q 'func main' "$cx/prompt_seen.txt"
check "the Codex review gets no GitHub or Claude token, a reviewer-owned HOME and CODEX_HOME" grep -qxF \
  "codex-env GH_TOKEN=unset REVIEWER_GH_TOKEN=unset CLAUDE_CODE_OAUTH_TOKEN=unset HOME=$cx/state/review-home CODEX_HOME=$cx/state/codex-home" "$cx/calls.log"
expect_eq "codex-vars CODEX_HOME,HOME,NO_COLOR,PATH,TERM" "$(grep '^codex-vars ' "$cx/calls.log")" "the Codex review runs in an env -i environment"
expect_eq "codex-files auth=yes" "$(grep '^codex-files ' "$cx/calls.log")" "the reviewer-owned CODEX_HOME holds the owner's Codex login"
check "the login is linked, never copied" test -L "$cx/state/codex-home/auth.json"
expect_eq "" "$(git -C "$cwt" status --porcelain)" "git status of the checkout is unchanged"
gates="$(grep -nE '^go-argc=' "$cx/calls.log" | tail -n 1 | cut -d: -f1)"
review="$(grep -nE '^codex exec ' "$cx/calls.log" | head -n 1 | cut -d: -f1)"
check "the deterministic gates run before the agent review" test "${gates:-999999}" -lt "${review:-0}"
expect_eq 3 "$(grep -c '^go-argc=' "$cx/calls.log")" "the Codex review still runs the three checks"
expect_eq 1 "$(grep -c 'gbai-reviewer-bot sha=' "$cx/all_posted_7.md")" "one Codex verdict comment per head"
# The Codex log directory reached through a symlinked state dir: Codex gets the
# physical path of the directory (#920), and the verdict is written there.
echo "# codex log directory through a symlink (#920)"
origin codexlink O_REVIEWER=codex O_AUTO_MERGE=true
mkdir -p "$work/codexlink-real-state"
ln -s "$work/codexlink-real-state" "$work/codexlink-state"
v="$(scenario codex_symlink GABO_REVIEWER_STATE_DIR=$work/codexlink-state)"
lk="$work/codex_symlink"
lk_phys="$(cd "$work/codexlink-real-state" && pwd -P)/state/logs/7-${HEAD_SHA:0:12}"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=merged" "$v" "the symlinked-home Codex review ends clean"
check "codex gets the physical log path of codex-last-message.md" grep -qF -- "--output-last-message $lk_phys/codex-last-message.md " "$lk/calls.log"
check "codex never gets the symlinked log path" bash -c "! grep -qF -- '--output-last-message $work/codexlink-state/' '$lk/calls.log'"
check "the Codex verdict file is written in the physical log directory" test -s "$lk_phys/codex-last-message.md"

# A log directory that cannot be entered: the Codex branch reports retry and
# never calls Codex. The Codex branch links the owner's login with ln just before
# it enters the log directory; a PATH wrapper for ln makes that directory
# unenterable at that point, after the prompt is written, so only the branch's
# own cd fails.
echo "# codex log directory that cannot be entered (#920)"
origin codexnoenter O_REVIEWER=codex O_AUTO_MERGE=true
nx_logs="$work/codex_noenter/state/state/logs/7-${HEAD_SHA:0:12}"
printf '#!/usr/bin/env bash\n[[ " $* " != *auth.json* ]] || chmod 000 %q\nexec %s "$@"\n' "$nx_logs" "/sbin/ln" >"$work/bin/ln"
chmod 755 "$work/bin/ln"
v="$(scenario codex_noenter)"
chmod 755 "$nx_logs" 2>/dev/null || true
rm -f "$work/bin/ln"
nx="$work/codex_noenter"
check "a log directory that cannot be entered never launches Codex" bash -c "! grep -q '^codex exec' '$nx/calls.log'"
check "a log directory that cannot be entered reports retry" grep -qE "RETRY #7 $HEAD_SHA cannot enter " "$nx/state/state/reviewer.log"
check "without REVIEWER_CODEX_MODEL the owner's default Codex model is used" bash -c "! grep -qE '^codex exec .* -m ' '$cx/calls.log'"
scenario codex_model REVIEWER_CODEX_MODEL=gpt-5.3-codex >/dev/null
check "REVIEWER_CODEX_MODEL picks the Codex model" grep -qE '^codex exec .* -m gpt-5.3-codex - cwd=' "$work/codex_model/calls.log"
check "the comment names the Codex model" grep -qF 'then a Codex review (`gpt-5.3-codex`).' "$work/codex_model/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(scenario codex_fail CODEX_MODE=fail)" "blocking Codex findings are blocking"
check "the Codex findings are posted" grep -qF 'nil dereference' "$work/codex_fail/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario codex_error CODEX_MODE=error)" "a Codex run that fails is an error"
expect_match 'codex exit 1' "$(status_line codex_error reviewer/review)" "the error status names the codex engine"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario codex_silent CODEX_MODE=silent)" \
  "a Codex run without a final message is an error"
expect_match 'no verdict line in the codex output' "$(status_line codex_silent reviewer/review)" "the missing final message is reported"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario codex_modify CODEX_MODE=modify REVIEWER_MAX_ATTEMPTS=1)" \
  "a Codex agent that edits the checkout is an error"
check "the edited checkout is reported" grep -qF 'the review agent modified the checkout' "$work/codex_modify/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario codex_missing REVIEWER_CODEX=gabo-test-no-codex)" \
  "codex missing from PATH is an error"
check "the refusal names REVIEWER_CODEX" grep -qF 'no codex binary (REVIEWER_CODEX=gabo-test-no-codex)' "$work/codex_missing/out.log"
check "nothing runs without codex" bash -c "! grep -qE '^(codex|go-argc)' '$work/codex_missing/calls.log'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario codex_unmarked XDG_CONFIG_HOME="$work/no-marker")" \
  "a Codex reviewer without an isolation pass marker never reviews"
check "the refusal names the missing isolation test" grep -qF 'the reviewer reran the isolation test and it failed: planted-file check' "$work/codex_unmarked/out.log"
check "nothing runs without the isolation pass" bash -c "! grep -qE '^(codex|go-argc)' '$work/codex_unmarked/calls.log'"

echo "# opencode reviewer (runtimes.reviewer: opencode)"
origin opencode O_REVIEWER=opencode O_AUTO_MERGE=true O_PR=opencode
echo "1.0.0" >"$fake_home/.config/gabo/reviewer-isolation/opencode"
# An owner's legacy OpenCode auth.json: OpenCode v2 keeps logins in its
# database and never writes it, so the review never links it; the credential
# is OPENCODE_API_KEY (scenario default secret-opencode).
mkdir -p "$fake_home/.local/share/opencode"
echo '{"openai": {"type": "oauth"}}' >"$fake_home/.local/share/opencode/auth.json"
oc() { scenario "$1" REVIEWER_OPENCODE="$work/bin/opencode" "${@:2}"; }
v="$(oc opencode_clean)"
ox="$work/opencode_clean"
owt="$ox/state/worktrees/example-org__example-repo__pr-7"
oxh="$ox/state/review-home/opencode/example-org__example-repo__pr-7"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=merged" "$v" \
  "a clean OpenCode review ends with the same VERDICT line and merges"
expect_eq "No blocking issues found." "$(first_line opencode_clean)" "the OpenCode comment opens with the clean verdict"
expect_eq "<!-- gbai-reviewer-bot sha=$HEAD_SHA -->|🤖 gabo reviewer" "$(footer opencode_clean)" "the OpenCode comment ends with the marker and the footer"
check "the final assistant text is the review" grep -qF 'All files comply.' "$ox/posted_7.md"
check "earlier assistant text is not the review" bash -c "! grep -qF 'Reading the diff.' '$ox/posted_7.md'"
check "the OpenCode comment names the engine" grep -qF 'then an OpenCode review' "$ox/posted_7.md"
expect_match '^reviewer/review success opencode: no blocking issues found' "$(status_line opencode_clean reviewer/review)" \
  "the review status names the opencode engine"
check "claude never runs for an OpenCode reviewer" bash -c "! grep -q '^claude ' '$ox/calls.log'"
run_line="$(grep -E '^opencode run ' "$ox/calls.log" | head -n 1)"
expect_match '^opencode run --standalone --format json --agent gabo-review --file [^ ]+/prompt\.md ' "$run_line" \
  "the agent review runs opencode run --standalone --format json with the prompt and diff by --file"
check "the run is outside the checkout" bash -c "! grep -qE ' cwd=$owt(/|$)' <<<\"\$1\"" _ "$run_line"
check "the attached file is outside the checkout" bash -c "! grep -qE -- '--file $owt/' <<<\"\$1\"" _ "$run_line"
expect_eq "opencode-project=none" "$(grep '^opencode-project=' "$ox/calls.log")" \
  "the PR's opencode.json, .opencode/agents/ and .opencode/plugins/x.js are not passed to the run"
check "the OpenCode prompt carries the PR diff" grep -q 'func main' "$ox/prompt_seen.txt"
check "the OpenCode prompt names the checkout to read" grep -qF "$owt" "$ox/prompt_seen.txt"
check "the OpenCode prompt names git -C <checkout>" grep -qF "git -C $owt diff" "$ox/prompt_seen.txt"
expect_eq "" "$(cat "$ox/stdin_seen.txt")" "nothing is passed on stdin"
check "the OpenCode review gets no GitHub or Claude token and reviewer-owned HOME and XDG dirs" grep -qxF \
  "opencode-env GH_TOKEN=unset REVIEWER_GH_TOKEN=unset CLAUDE_CODE_OAUTH_TOKEN=unset HOME=$ox/state/review-home XDG_CONFIG_HOME=$oxh/config XDG_DATA_HOME=$oxh/data XDG_STATE_HOME=$oxh/state XDG_CACHE_HOME=$oxh/cache" \
  "$ox/calls.log"
expect_eq "opencode-vars HOME,NO_COLOR,OPENCODE_API_KEY,PATH,TERM,XDG_CACHE_HOME,XDG_CONFIG_HOME,XDG_DATA_HOME,XDG_STATE_HOME" \
  "$(grep '^opencode-vars ' "$ox/calls.log")" "the OpenCode review runs in an env -i environment"
expect_eq "opencode-key=secret-opencode" "$(grep '^opencode-key=' "$ox/calls.log")" "the OpenCode review gets OPENCODE_API_KEY"
expect_eq "opencode-files auth=no" "$(grep '^opencode-files ' "$ox/calls.log")" "the reviewer-owned home holds no auth.json"
check "no auth.json is linked into the reviewer-owned data dir" test ! -e "$oxh/data/opencode/auth.json" -a ! -L "$oxh/data/opencode/auth.json"
check "no opencode.db is linked into the reviewer-owned data dir" test ! -e "$oxh/data/opencode/opencode.db" -a ! -L "$oxh/data/opencode/opencode.db"
check "the key is never printed by the reviewer" bash -c "! grep -rqF secret-opencode '$ox/out.log' '$ox/state' '$ox/all_posted_7.md' && ! grep -v '^opencode-key=' '$ox/calls.log' | grep -qF secret-opencode"
cfg="$ox/opencode_config.json"
for scope in '.permission' '.agent["gabo-review"].permission'; do
  expect_eq "deny deny deny" "$(jq -r "$scope | \"\(.edit) \(.write) \(.patch)\"" "$cfg" 2>/dev/null)" \
    "the reviewer-owned config denies edit, write and patch ($scope)"
  for key in shell bash; do
    rules="$(jq -r "$scope.$key | to_entries | map(\"\(.key)=\(.value)\") | sort | join(\",\")" "$cfg" 2>/dev/null)"
    allowed=""
    for g in git "git -C $owt"; do
      for c in diff log show status; do allowed+=",$g $c *=allow,$g $c=allow"; done
    done
    expect_eq "*=deny$(tr ',' '\n' <<<"${allowed#,}" | LC_ALL=C sort | sed 's/^/,/' | tr -d '\n')" \
      "$(tr ',' '\n' <<<"$rules" | grep -v '=deny$' | sed '1i *=deny' | paste -sd, -)" \
      "$key is limited to git diff, git log, git show and git status, also as git -C <checkout> ($scope)"
    for g in git "git -C $owt"; do
      for c in diff log show status; do
        for o in --output --ext-diff --textconv; do
          check "$key denies $g $c $o ($scope)" grep -qxF "$g $c *$o*=deny" <<<"$(tr ',' '\n' <<<"$rules")"
        done
      done
      check "$key denies $g diff --no-index ($scope)" grep -qxF "$g diff *--no-index*=deny" <<<"$(tr ',' '\n' <<<"$rules")"
    done
    expect_eq true "$(jq "$scope.$key | [to_entries[1:][] | .value] | to_entries
      | ([.[] | select(.value == \"allow\") | .key] | max) < ([.[] | select(.value == \"deny\") | .key] | min)" "$cfg")" \
      "the $key denies come after the allows ($scope)"
  done
  expect_eq "*=deny,$owt/**=allow" \
    "$(jq -r "$scope.external_directory | to_entries | map(\"\(.key)=\(.value)\") | sort | join(\",\")" "$cfg" 2>/dev/null)" \
    "only the checkout is readable outside the run directory ($scope)"
done
expect_eq primary "$(jq -r '.agent["gabo-review"].mode' "$cfg" 2>/dev/null)" "the config holds one read-only primary agent"
expect_eq '["gabo-review"]' "$(jq -c '.agent | keys' "$cfg" 2>/dev/null)" "the config holds exactly one agent"
expect_eq "" "$(git -C "$owt" status --porcelain)" "git status of the checkout is unchanged"
gates="$(grep -nE '^go-argc=' "$ox/calls.log" | tail -n 1 | cut -d: -f1)"
review="$(grep -nE '^opencode run ' "$ox/calls.log" | head -n 1 | cut -d: -f1)"
check "the deterministic gates run before the agent review" test "${gates:-999999}" -lt "${review:-0}"
expect_eq 3 "$(grep -c '^go-argc=' "$ox/calls.log")" "the OpenCode review still runs the three checks"
expect_eq 1 "$(grep -c 'gbai-reviewer-bot sha=' "$ox/all_posted_7.md")" "one OpenCode verdict comment per head"
# The owner's opencode.json and .opencode/ in a parent of the state dir (the
# default state dir sits in the owner's home) stay out: the run directory is
# a git repository of its own, where OpenCode's upward config search stops.
op="$work/opencode_parent_config"
mkdir -p "$op/.opencode/agents"
echo '{"permission": {"bash": "allow"}}' >"$op/opencode.json"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=merged" "$(oc opencode_parent_config)" \
  "an OpenCode review with OpenCode config above the state dir still runs"
expect_eq "opencode-project=none" "$(grep '^opencode-project=' "$op/calls.log")" \
  "opencode.json and .opencode/ above the state dir are not loaded"
check "the run directory is the root of a git repository with a commit" \
  git -C "$op/state/opencode-run/example-org__example-repo__pr-7" rev-parse --verify -q HEAD
expect_eq "$op/state/opencode-run/example-org__example-repo__pr-7" "$(git -C "$op/state/opencode-run/example-org__example-repo__pr-7" rev-parse --show-toplevel)" \
  "the git root of the run is the run directory"
check "without REVIEWER_OPENCODE_MODEL the owner's default model is used" bash -c "! grep -qE '^opencode run .* -m ' '$ox/calls.log'"
oc opencode_model REVIEWER_OPENCODE_MODEL=openai/gpt-5.5 >/dev/null
check "REVIEWER_OPENCODE_MODEL picks the OpenCode model" grep -qE '^opencode run .* -m openai/gpt-5.5 ' "$work/opencode_model/calls.log"
check "the comment names the OpenCode model" grep -qF 'then an OpenCode review (`openai/gpt-5.5`).' "$work/opencode_model/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$(oc opencode_fail OPENCODE_MODE=fail)" "blocking OpenCode findings are blocking"
check "the OpenCode findings are posted" grep -qF 'nil dereference' "$work/opencode_fail/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(oc opencode_error OPENCODE_MODE=error)" "an OpenCode run that fails is an error"
expect_match 'opencode exit 1' "$(status_line opencode_error reviewer/review)" "the error status names the opencode engine"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(oc opencode_silent OPENCODE_MODE=silent)" \
  "an OpenCode run without assistant text is an error"
expect_match 'no verdict line in the opencode output' "$(status_line opencode_silent reviewer/review)" "the missing review text is reported"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(oc opencode_error0 OPENCODE_MODE=error0)" \
  "an OpenCode error event with exit 0 is an error"
expect_match 'the opencode run reported an error' "$(status_line opencode_error0 reviewer/review)" "the error event is reported"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(oc opencode_crash OPENCODE_MODE=crash)" \
  "an OpenCode exit 1 without an error event is an error, even with a verdict line"
expect_match 'opencode exit 1' "$(status_line opencode_crash reviewer/review)" "the exit code is reported"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario opencode_missing REVIEWER_OPENCODE=gabo-test-no-opencode)" \
  "opencode missing from PATH is an error"
check "the refusal names REVIEWER_OPENCODE" grep -qF 'no opencode binary (REVIEWER_OPENCODE=gabo-test-no-opencode)' "$work/opencode_missing/out.log"
check "nothing runs without opencode" bash -c "! grep -qE '^(opencode|go-argc)' '$work/opencode_missing/calls.log'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(oc opencode_unmarked XDG_CONFIG_HOME="$work/no-marker")" \
  "an OpenCode reviewer without an isolation pass marker never reviews"
check "the refusal names the missing isolation test" grep -qF 'the reviewer reran the isolation test and it failed: planted-file check' "$work/opencode_unmarked/out.log"
check "nothing runs without the isolation pass" bash -c "! grep -qE '^(opencode run|go-argc)' '$work/opencode_unmarked/calls.log'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(oc opencode_nokey OPENCODE_API_KEY=)" \
  "an OpenCode reviewer without OPENCODE_API_KEY never reviews"
check "the refusal names OPENCODE_API_KEY and reviewer.env" \
  grep -qE 'OPENCODE_API_KEY is empty and no OpenCode login database exists at .*: set OPENCODE_API_KEY in /nonexistent/gabo-reviewer-test-env \(mode 600\) or log in to OpenCode as the owner' "$work/opencode_nokey/out.log"
check "nothing runs without OPENCODE_API_KEY" bash -c "! grep -qE '^(opencode run|go-argc)' '$work/opencode_nokey/calls.log'"
oc_env="$work/opencode-reviewer.env"
printf 'OPENCODE_API_KEY=secret-from-file\n' >"$oc_env"
chmod 600 "$oc_env"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=merged" \
  "$(oc opencode_envfile OPENCODE_API_KEY= REVIEWER_ENV_FILE="$oc_env")" \
  "an OpenCode reviewer reads OPENCODE_API_KEY from reviewer.env when the environment has none"
expect_eq "opencode-key=secret-from-file" "$(grep '^opencode-key=' "$work/opencode_envfile/calls.log")" \
  "the key from reviewer.env reaches the OpenCode review"
check "the key from reviewer.env is never printed" bash -c "! grep -rqF secret-from-file '$work/opencode_envfile/out.log' '$work/opencode_envfile/state'"
expect_eq "opencode-key=secret-opencode" "$(oc opencode_envwins REVIEWER_ENV_FILE="$oc_env" >/dev/null; grep '^opencode-key=' "$work/opencode_envwins/calls.log")" \
  "OPENCODE_API_KEY in the environment wins over reviewer.env"
rm -f "$fake_home/.config/gabo/reviewer-isolation/opencode"

echo "# base version minimum"
origin stamped O_STAMP=0.4.0
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario old_cli GABO_VERSION=0.3.0)" "an older binary than the base stamp ends in error"
check "the refusal names the upgrade command" grep -qF 'go install github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo@v0.4.0' "$work/old_cli/out.log"
check "nothing runs with an older binary" bash -c "! grep -qE '^(claude|go-argc)' '$work/old_cli/calls.log'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(scenario new_cli GABO_VERSION=0.5.0)" "a newer binary reviews"

echo "# upgrade PR"
origin upgrade O_STAMP=0.4.0 O_PR=upgrade O_HEAD_STAMP=9.9.9 O_AUTO_MERGE=true O_CHECKS='go -C apps/cli test ./...
gabo check'
v="$(scenario upgrade GABO_VERSION=0.4.1)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=needs-human-merge" "$v" \
  "an upgrade PR is reviewed with the CLI it has (the head stamp is never the minimum) and never merged"
check "no merge call for an upgrade PR" no_merge upgrade
check "the CLI runs with GABO_UPGRADE_PR=1" grep -qE '^gabo-call check GABO_UPGRADE_PR=1 ' "$work/upgrade/calls.log"
check "the comment reports the upgrade PR" grep -qxF 'upgrade PR: only config validated, human merge required' "$work/upgrade/all_posted_7.md"
check "the output reports the upgrade PR" grep -qF 'upgrade PR: only config validated, human merge required' "$work/upgrade/out.log"
up="$(sed -n '/^### Upgrade PR/,/^### Code read/p' "$work/upgrade/all_posted_7.md")"
expect_match '`apps/cli/main.go`' "$up" "the report lists changed paths outside the catalog and agent directories"
expect_match '`.gabo/VERSION`' "$up" "the report lists the stamp"
check "the report leaves out the catalog subtree" bash -c "! grep -q '^- \`.gabo/skills/' <<<\"\$1\"" _ "$up"
check "the report leaves out the declared agent directory" bash -c "! grep -q '^- \`.claude/agents/' <<<\"\$1\"" _ "$up"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=error merge=none" "$(scenario upgrade_old GABO_VERSION=0.3.0)" \
  "an upgrade PR still needs the base minimum"

# line_no <name> <fixed text>: the first line of fixture <name>'s comment that holds the text.
line_no() { grep -nF -m1 -- "$2" "$work/$1/posted_7.md" | cut -d: -f1; }
# last_before_marker <name>: the last non-empty line before the marker and footer.
last_before_marker() { grep -v '^$' "$work/$1/posted_7.md" | tail -n 3 | head -n 1; }
# in_order <name> <first text> <second text>: both texts are present and the first starts on an earlier line.
in_order() {
  local a b
  a="$(line_no "$1" "$2")"
  b="$(line_no "$1" "$3")"
  [[ -n "$a" && -n "$b" ]] && ((a < b))
}

echo "# comment order and the code read line (S13, S14)"
expect_eq "No blocking issues found." "$(first_line clean)" "the comment opens with the VERDICT line"
check "the checks section comes before the code read section" in_order clean '### Checks (' '### Code read ('
expect_eq "code read: pass" "$(last_before_marker clean)" "a clean comment ends with the code read line"
expect_eq "<!-- gbai-reviewer-bot sha=$(jq -r .headRefOid "$work/clean/pr_7.json") -->|🤖 gabo reviewer" "$(footer clean)" \
  "the marker and footer follow the code read line"
check "the nits are listed above the code read line" in_order nits7 'Nits not listed: 2' 'code read: pass'
expect_eq "code read: pass" "$(last_before_marker nits7)" "a comment with only nits reads code read: pass"
expect_eq "code read: fail: [security] Important: apps/cli/main.go:3 secret in log" "$(last_before_marker imp_clean)" \
  "an Important finding is named on the code read line"
expect_eq "code read: fail: [bugs] Important: apps/cli/main.go:3 nil dereference" "$(last_before_marker review_fail)" \
  "a blocking review names its finding on the code read line"
check "a failed review.checks command is named above the code read section" \
  in_order failing '| `go -C apps/cli vet ./...` | failed' '### Code read ('
check "the failure output of a failed check sits in the checks section" in_order failing 'Failure output:' '### Code read ('
expect_eq "code read: not run: checks failed" "$(last_before_marker failing)" "a failed check makes the code read line not run (I0048V15, S13)"
expect_eq "code read: not run: no policy file on dev" "$(last_before_marker nopolicy)" \
  "a missing policy file reads code read: not run"
expect_eq "code read: not run: the review agent modified the checkout" "$(last_before_marker modify)" \
  "an agent that edits the checkout reads code read: not run"

# qa_scenario <name> [VAR=value...]: a scenario whose PR body links the task issue #789.
qa_scenario() {
  local name="$1"
  shift
  SCENARIO_PR_BODY='Refs #789' scenario "$name" "$@"
}
# qa_build_dir <name>: the scratch directory of the QA build of fixture <name>.
qa_build_dir() { grep -oE 'build -o [^ ]+' "$work/$1/calls.log" | head -n 1 | awk '{print $3}' | xargs -r dirname; }

echo "# product QA (intent 0027 S11, S12, S13)"
origin qa
v="$(qa_scenario qapass CLAUDE_MODE=qa_pass)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$v" \
  "a product QA line the reviewer did not run never blocks a clean head"
expect_eq "No blocking issues found." "$(first_line qapass)" "the comment still opens with the VERDICT line"
check "the QA section sits between the VERDICT line and the checks" in_order qapass '### Product QA' '### Checks ('
check "the QA section sits before the code read section" in_order qapass '### Product QA' '### Code read ('
check "S1 names its contract line and passes" grep -qF -- '- S1 (`gabo check` exits 0): pass' "$work/qapass/posted_7.md"
check "S2 names its contract line and passes" grep -qF -- '- S2 (`gabo version` prints the version): pass' "$work/qapass/posted_7.md"
check "S3 with no gabo command reads not run, never pass" grep -qxF -- '- S3 (no observable check on this line): not run: no runnable gabo command on the line' "$work/qapass/posted_7.md"
check "a neighboring flow the reviewer did not run never reads pass" grep -qxF -- '- neighbor 1 (gabo version): not run: the reviewer runs no neighboring flow' "$work/qapass/posted_7.md"
check "a neighboring flow with no command reads not run too" grep -qxF -- '- neighbor 2 (gabo check): not run: the reviewer runs no neighboring flow' "$work/qapass/posted_7.md"
check "the QA lines are not repeated in the code read section" bash -c "! grep -q '^\[qa\] ' '$work/qapass/posted_7.md'"
check "the contract command runs in the scratch project, not the checkout" grep -qE '^gabo-call version .*cwd=.*gabo-reviewer-qa\.' "$work/qapass/calls.log"
check "the build under test is built in a mktemp scratch project" grep -qE 'go-argc=.* args=go -C .*gabo-reviewer-qa\.[^ ]*/apps/cli build -o ' "$work/qapass/calls.log"
check "the scratch project is removed when the run ends" bash -c 'd="$1"; [[ -n "$d" && ! -e "$d" ]]' _ "$(qa_build_dir qapass)"
check "the review agent gets no shell for the PR-built binary" bash -c "! grep -q 'gabo-qa-run' '$work/qapass/calls.log'"
check "the agent prompt names each contract line with its reviewer run" grep -qF -- '- S1: `gabo check` exits 0' "$work/qapass/prompt_seen.txt"
check "the agent prompt says a line with no gabo command was not run" grep -qF 'reviewer run: none (no runnable gabo command on the line)' "$work/qapass/prompt_seen.txt"
check "the agent prompt asks for the two neighboring flows" grep -qF 'neighbor 2 (' "$work/qapass/prompt_seen.txt"

v="$(qa_scenario qafail CLAUDE_MODE=qa_fail)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$v" "a product QA fail is blocking while the checks pass"
check "the QA section names the failed line with what was observed" grep -qF -- '- S1 (`gabo check` exits 0): fail: exit 1, "unknown flag --json"' "$work/qafail/posted_7.md"
check "the checks section still reads pass" grep -qF '### Checks (reviewer/tests: success)' "$work/qafail/posted_7.md"
check "the QA fail sits above the checks section" in_order qafail '- S1 (' '### Checks ('
expect_eq "code read: pass" "$(last_before_marker qafail)" "a product QA fail does not change the code read line"
expect_match '^reviewer/review failure' "$(status_line qafail reviewer/review)" "a product QA fail is not reported as a passing review status"

v="$(qa_scenario qaomit)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$v" "a QA section the reviewer left out does not block"
check "a contract line the reviewer did not report reads not run" grep -qxF -- '- S1 (`gabo check` exits 0): not run: reviewer did not report this line' "$work/qaomit/posted_7.md"

v="$(SCENARIO_ISSUE='{"author":{"login":"owner"},"body":"Task body.","comments":[{"author":{"login":"owner"},"body":"<!-- gabo-progress -->\nS1: `gabo version` prints the version"},{"author":{"login":"stranger"},"body":"S2: `gabo check --bogus` must pass"}]}' qa_scenario qanot CLAUDE_MODE=qa_pass)"
check "a contract line from a third party is never read as a contract line" bash -c "! grep -q -- '- S2 ' '$work/qanot/posted_7.md' && ! grep -q -- '--bogus' '$work/qanot/prompt_seen.txt'"
check "the contract line of the issue author is read" grep -qF -- '- S1 (`gabo version` prints the version): pass' "$work/qanot/posted_7.md"
check "the contract text sits between data markers in the prompt" grep -qF 'BEGIN DONE CONTRACT' "$work/qanot/prompt_seen.txt"
v="$(qa_scenario qafailrun CLAUDE_MODE=qa_pass FAIL_CHECK='gabo check')"
check "a contract command that exits 1 is a fail even when the reply says pass" grep -qF -- '- S1 (`gabo check` exits 0): fail: exit 1' "$work/qafailrun/posted_7.md"
check "the failed contract command makes the verdict blocking" grep -qF 'Blocking issues found.' "$work/qafailrun/posted_7.md"
v="$(qa_scenario qafailomit FAIL_CHECK='gabo check')"
check "a contract command that exits 1 is a fail when the reply leaves the line out" grep -qF -- '- S1 (`gabo check` exits 0): fail: exit 1' "$work/qafailomit/posted_7.md"
v="$(SCENARIO_ISSUE='{"author":{"login":"stranger"},"body":"Task body.","comments":[{"author":{"login":"stranger"},"body":"<!-- gabo-progress -->\nS1: `gabo version` prints the version"}]}' qa_scenario qastranger CLAUDE_MODE=qa_pass)"
check "a task issue written by someone else than the PR author is not read" grep -qxF 'not run: task issue #789 was not written by the PR author' "$work/qastranger/posted_7.md"
check "a task issue written by someone else builds nothing" bash -c "! grep -q 'build -o' '$work/qastranger/calls.log'"
long="$(printf 'x%.0s' {1..300})"
v="$(SCENARIO_CONTRACT="$(printf '%s\nS1: `gabo version` prints %s' '<!-- gabo-progress -->' "$long")" qa_scenario qalong CLAUDE_MODE=qa_pass)"
check "a long contract line is cut in the comment" bash -c "! grep -q 'x\{250\}' '$work/qalong/posted_7.md'"
v="$(qa_scenario qafailexit1 CLAUDE_MODE=qa_exit1 FAIL_CHECK='gabo check')"
check "a reply of pass with exit 1 for a command that exited 1 is a fail" grep -qF -- '- S1 (`gabo check` exits 0): fail: exit 1' "$work/qafailexit1/posted_7.md"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=blocking merge=none" "$v" "a reply that hides a failed contract command is blocking"
v="$(qa_scenario qaneighborfail CLAUDE_MODE=qa_neighbor_fail)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$v" "a neighboring flow the reviewer did not run cannot block a clean head"
check "a neighboring flow's claimed fail reads not run" grep -qxF -- '- neighbor 1 (gabo version): not run: the reviewer runs no neighboring flow' "$work/qaneighborfail/posted_7.md"
v="$(qa_scenario qawrongcmd CLAUDE_MODE=qa_wrongcmd)"
check "a pass row names the command the reviewer ran, not the one the reply named" grep -qF -- '- S2 (`gabo version` prints the version): pass `gabo version` exit 0' "$work/qawrongcmd/posted_7.md"
v="$(SCENARIO_CONTRACT=$'<!-- gabo-progress -->\nS1: `gabo check; touch x`\nS2: `gabo version`' qa_scenario qanotplain CLAUDE_MODE=qa_pass)"
check "a contract command that is not a plain gabo invocation is never run" grep -qxF -- '- S1 (`gabo check; touch x`): not run: the gabo command is not a plain invocation' "$work/qanotplain/posted_7.md"
long_contract=$'<!-- gabo-progress -->'
for k in 1 2 3 4 5 6 7 8 9 10 11 12; do long_contract+=$'\n'"S$k: \`gabo version\` prints the version"; done
v="$(SCENARIO_CONTRACT="$long_contract" qa_scenario qacap)"
expect_eq 10 "$(grep -c '^- S[0-9]* (' "$work/qacap/posted_7.md")" "at most ten contract lines are read"
v="$(SCENARIO_CONTRACT=$'<!-- gabo-progress -->\nS1: `gabo version`\nS1: `gabo check`' qa_scenario qadup)"
check "a repeated S# gets its own line with a suffix" grep -qF -- '- S1.2 (`gabo check`): ' "$work/qadup/posted_7.md"
v="$(qa_scenario qabare CLAUDE_MODE=qa_bare)"
check "a pass without its command reads not run, for a contract line too" grep -qxF -- '- S1 (`gabo check` exits 0): not run: no command recorded' "$work/qabare/posted_7.md"
v="$(SCENARIO_CONTRACT=$'S1: `gabo version` prints the version\nS4: not provable: the wording is a judgment' qa_scenario qanot2)"
check "a requirement no check can prove reads not run with its reason" grep -qxF -- '- S4 (not provable: the wording is a judgment): not run: the wording is a judgment' "$work/qanot2/posted_7.md"

origin qadocs O_PR=docs
v="$(qa_scenario qadocs)"
check "a docs-only head reads not applicable: no product behavior change" grep -qxF 'not applicable: no product behavior change' "$work/qadocs/posted_7.md"
check "a docs-only head builds nothing" bash -c "! grep -q 'build -o' '$work/qadocs/calls.log'"

origin qabuild
v="$(qa_scenario qabuild FAIL_CHECK='build -o')"
check "a build under test that fails names every line not run" grep -qF -- '- S1 (`gabo check` exits 0): not run: the build under test failed' "$work/qabuild/posted_7.md"
check "a failed build under test is named in the QA section" grep -qxF 'build under test: failed' "$work/qabuild/posted_7.md"

origin qanoref
v="$(scenario qanoref CLAUDE_MODE=qa_pass)"
check "a PR that links no task issue reads QA not run" grep -qxF 'not run: no task issue linked (no Refs #<n> in the PR body)' "$work/qanoref/posted_7.md"
check "a PR that links no task issue builds nothing" bash -c "! grep -q 'build -o' '$work/qanoref/calls.log'"

echo "# resume: the continuation of a pending skip (intent 0031 S1-S4)"

origin resume O_AUTO_MERGE=true

# resume_case <name> [VAR=value...]: resumes PR 7 at HEAD_SHA of ORIGIN from
# CALLER on a head that already carries a final reviewer/review status and a
# signed clean verdict comment (the pending-skip state of #908); prints the
# VERDICT line. Knobs: R_HEAD (the PR head now), R_TESTS/R_REVIEW (the seeded
# newest statuses), R_FILES (the PR file list), R_EXTRA (further comments).
resume_case() {
  local name="$1"
  shift
  local fx="$work/$name"
  mkdir -p "$fx"
  echo "owner" >"$fx/user_login"
  jq -n --arg s "${R_HEAD:-$HEAD_SHA}" \
    '{number:7, state:"OPEN", headRefOid:$s, baseRefName:"dev", isDraft:false, isCrossRepository:false, mergeable:"MERGEABLE", body:"", author:{login:"owner"}}' >"$fx/pr_7.json"
  if [[ -n "${R_FILES:-}" ]]; then printf '%s\n' "$R_FILES" >"$fx/files_7"; else pr_files_json "$ORIGIN" >"$fx/files_7"; fi
  jq -n --arg t "${R_TESTS:-success}" --arg r "${R_REVIEW:-success}" \
    '[{context:"reviewer/tests",state:$t,creator:{login:"owner"}},{context:"reviewer/review",state:$r,creator:{login:"owner"}}]' >"$fx/statuses_$HEAD_SHA.json"
  echo '{"commit":{"committer":{"date":"2026-10-20T11:00:00Z"}}}' >"$fx/commit_$HEAD_SHA.json"
  jq -n --arg b $'No blocking issues found.\n\n<!-- gbai-reviewer-bot sha='"$HEAD_SHA"$' -->\n\U0001F916 gabo reviewer' \
    --argjson x "${R_EXTRA:-[]}" \
    '[{user:{login:"owner"}, created_at:"2026-10-20T12:00:00Z", body:$b}] + $x' >"$fx/comments_7.json"
  (
    cd "$CALLER" || exit 1
    export HOME="$fake_home" PATH="$work/bin:$PATH" STUB_LOG="$fx/calls.log" FIXTURE="$fx" \
      REVIEWER_GH="$work/bin/gh" REVIEWER_GABO_BIN="$work/bin/gabo" GABO_REVIEWER_STATE_DIR="$fx/state" REVIEWER_REMOTE_URL="$ORIGIN" \
      REVIEWER_NOW=2026-10-20T13:00:00Z REVIEWER_MERGE_DELAY=0 REVIEWER_MERGE_TRIES=2
    for kv in "$@"; do export "${kv?}"; done
    write_stub_context "$work/bin"
    bash "$skill/reviewer.sh" resume 7 "$HEAD_SHA" >"$fx/out.log" 2>&1
    echo "exit=$?" >>"$fx/out.log"
    tail -n 2 "$fx/out.log" | head -n 1
  )
}

# resume_again <name>: resumes PR 7 at HEAD_SHA on the existing fixture again;
# prints the VERDICT line (for the S4 repeat after the merge).
resume_again() {
  local fx="$work/$1"
  (
    cd "$CALLER" || exit 1
    export HOME="$fake_home" PATH="$work/bin:$PATH" STUB_LOG="$fx/calls.log" FIXTURE="$fx" \
      REVIEWER_GH="$work/bin/gh" REVIEWER_GABO_BIN="$work/bin/gabo" GABO_REVIEWER_STATE_DIR="$fx/state" REVIEWER_REMOTE_URL="$ORIGIN" \
      REVIEWER_NOW=2026-10-20T13:00:00Z REVIEWER_MERGE_DELAY=0 REVIEWER_MERGE_TRIES=2
    write_stub_context "$work/bin"
    bash "$skill/reviewer.sh" resume 7 "$HEAD_SHA" >"$fx/out2.log" 2>&1
    echo "exit=$?" >>"$fx/out2.log"
    tail -n 2 "$fx/out2.log" | head -n 1
  )
}

merges_of() { grep -c '^gh pr merge' "$work/$1/calls.log"; }

echo "## S1: a skipped-clean head resumes once both checks are success"
v="$(resume_case resumed)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=merged" "$v" "S1: the continuation merges only the pinned head"
expect_eq 1 "$(merges_of resumed)" "S1: exactly one merge call"
check "S1: the merge is pinned with --match-head-commit" grep -qF "gh pr merge 7 --repo example-org/example-repo --merge --match-head-commit $HEAD_SHA" "$work/resumed/calls.log"
check "S1: the gate outcome precedes the VERDICT line" grep -qF "MERGED #7 $HEAD_SHA" "$work/resumed/out.log"
# The normal path still skips the already-reviewed head: that dead end is why the continuation exists.
resume_case deadend >/dev/null
out="$(cd "$CALLER" && HOME="$fake_home" PATH="$work/bin:$PATH" STUB_LOG="$work/deadend/calls2.log" FIXTURE="$work/deadend" \
  REVIEWER_GH="$work/bin/gh" REVIEWER_GABO_BIN="$work/bin/gabo" GABO_REVIEWER_STATE_DIR="$work/deadend/state2" REVIEWER_REMOTE_URL="$ORIGIN" \
  REVIEWER_NOW=2026-10-20T13:00:00Z bash "$skill/reviewer.sh" head 7 "$HEAD_SHA" 2>&1 | tail -n 1)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=skipped merge=none" "$out" "S1: the normal path still skips the already-reviewed head"
check "S1: the skipped head issues no merge" bash -c "! grep -q '^gh pr merge' '$work/deadend/calls2.log'"

echo "## S2: the continuation never re-runs the model review"
v="$(resume_case resumed_clean CLAUDE_MODE=error PI_MODE=error CODEX_MODE=error OPENCODE_MODE=error)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=merged" "$v" "S2: the continuation merges while every review engine would fail"
check "S2: no model review runs" bash -c "! grep -qE '^(claude|pi|codex|opencode) ' '$work/resumed_clean/calls.log'"
check "S2: no new verdict comment is posted" bash -c "! test -f '$work/resumed_clean/posted_7.md'"

echo "## S3: the continuation refuses exactly where the gate refuses"
other=fedcba9876543210fedcba9876543210fedcba98
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(R_HEAD=$other resume_case moved)" "S3: a moved head stays unmerged"
check "S3: the gate names the moved head" grep -qF "MERGE-SKIPPED #7 $HEAD_SHA head moved since the review" "$work/moved/out.log"
check "S3: no merge call for a moved head" bash -c "! grep -q '^gh pr merge' '$work/moved/calls.log'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(R_TESTS=pending resume_case pending)" "S3: a still-pending tests status stays unmerged"
check "S3: the gate names the pending check" grep -qF "reviewer/tests is pending" "$work/pending/out.log"
check "S3: no merge call for a pending check" bash -c "! grep -q '^gh pr merge' '$work/pending/calls.log'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(R_REVIEW=failure resume_case failed)" "S3: a failed review status stays unmerged"
check "S3: the gate names the failed check" grep -qF "reviewer/review is failure" "$work/failed/out.log"
check "S3: no merge call for a failed check" bash -c "! grep -q '^gh pr merge' '$work/failed/calls.log'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$(resume_case off REVIEWER_AUTO_MERGE=false)" "S3: disabled automerge stays unmerged"
check "S3: the gate names the disabled automerge" grep -qF "REVIEWER_AUTO_MERGE is not true" "$work/off/out.log"
check "S3: no merge call when automerge is off" bash -c "! grep -q '^gh pr merge' '$work/off/calls.log'"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=needs-human-merge" "$(R_FILES='[{"filename":"AGENTS.md"}]' resume_case human)" "S3: human-only paths need a human merge"
check "S3: no merge call for human-only paths" bash -c "! grep -q '^gh pr merge' '$work/human/calls.log'"
notice="$(jq -cn --arg s "$HEAD_SHA" '[{user:{login:"owner"}, created_at:"2026-10-20T12:30:00Z", body:("<!-- gabo-eval-notice sha=" + $s + " -->\n\nEval run below the threshold.")}]')"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=needs-human-merge" "$(R_EXTRA="$notice" resume_case notice)" "S3: an eval notice holds the head"
check "S3: no merge call for a held head" bash -c "! grep -q '^gh pr merge' '$work/notice/calls.log'"

echo "## S4: resuming a merged PR changes nothing"
resume_case repeat >/dev/null
expect_eq 1 "$(merges_of repeat)" "S4: the first continuation merges once"
jq '.state = "MERGED"' "$work/repeat/pr_7.json" >"$work/repeat/pr_7.json.new" && mv "$work/repeat/pr_7.json.new" "$work/repeat/pr_7.json"
v="$(resume_again repeat)"
expect_eq "VERDICT PR #7 head $HEAD_SHA verdict=clean merge=skipped" "$v" "S4: resuming a merged PR merges nothing more"
expect_eq 1 "$(merges_of repeat)" "S4: still exactly one merge call"
check "S4: no new comment after the merge" bash -c "! test -f '$work/repeat/posted_7.md'"
check "S4: no new status after the merge" bash -c "! grep -q '^STATUS ' '$work/repeat/calls.log'"

echo "## resume usage and docs"
check "resume without arguments prints the usage" bash -c "bash '$skill/reviewer.sh' resume 2>&1 | grep -q '^usage: reviewer.sh'"
check "resume with a short sha is refused" bash -c "! bash '$skill/reviewer.sh' resume 7 deadbeef >/dev/null 2>&1"
check "resume with a non-numeric PR is refused" bash -c "! bash '$skill/reviewer.sh' resume seven '$HEAD_SHA' >/dev/null 2>&1"
check "SKILL.md documents the resume continuation" grep -qF 'resume <n> <sha>' "$src/../SKILL.md"
check "README.md documents the resume continuation" grep -qF 'resume <pr> <sha>' "$src/../README.md"


echo "## I0046 T7: the runner consumes the review plan (S2, S5, S8, S9, S14, S17, S18)"
origin t7docs O_PR=docsproduct
mkdir -p "$work/t7docs"
jq -n '{version: 1, full: false, full_reason: "", profiles: ["docs"], rubrics: ["docs"], checks: [{command: "go -C apps/cli vet ./..."}], skipped: []}' >"$work/t7docs/plan.json"
v="$(scenario t7docs)"
expect_match 'verdict=clean merge=' "$v" "S18: a docs-only PR still gets its review and a verdict"
expect_eq 1 "$(grep -c '^go-argc=' "$work/t7docs/calls.log")" "S17: only the planned check runs"
check "S17: the planned check is go vet" grep -qF "args=go -C apps/cli vet ./..." "$work/t7docs/calls.log"
check "S18: no build or test runs for a docs-only PR" bash -c "! grep -qE 'args=go -C apps/cli (build|test)' '$work/t7docs/calls.log'"
check "S18: nothing outside the plan is started" bash -c "! grep -vE '^(gh |claude |cc-env |go-argc=|STATUS |gabo-call |check-env|check-vars|cc-vars)' '$work/t7docs/calls.log' | grep -q ."

origin t7bad O_PR=docsproduct
mkdir -p "$work/t7bad"
echo "not json" >"$work/t7bad/plan.json"
scenario t7bad >/dev/null
expect_eq 3 "$(grep -c '^go-argc=' "$work/t7bad/calls.log")" "S8: an unreadable plan runs the whole review.checks list"
expect_match '^plan unavailable \(unreadable' "$(cat "$work"/t7bad/state/state/logs/*/plan.log)" "S8: the fallback reason is recorded"

origin t7missing O_PR=docsproduct
scenario t7missing REVIEWER_GABO_BIN="$work/no-such-gabo" >/dev/null
expect_eq 3 "$(grep -c '^go-argc=' "$work/t7missing/calls.log")" "S8: a missing binary runs the whole review.checks list"
expect_match '^plan unavailable \(exit ' "$(cat "$work"/t7missing/state/state/logs/*/plan.log)" "S8: the reason names the failed plan command"

origin t7slow O_PR=docsproduct
mkdir -p "$work/t7slow"
jq -n '{version: 1, full: false, full_reason: "", profiles: ["docs"], rubrics: ["docs"], checks: [{command: "sleep 3", timeout: 1}], skipped: []}' >"$work/t7slow/plan.json"
v="$(scenario t7slow)"
expect_eq 0 "$(grep -c '^go-argc=' "$work/t7slow/calls.log")" "S17: a planned check replaces the whole list"
check "S9: a planned check runs with its own timeout" grep -rqF "timed out after 1s" "$work/t7slow/state/state/logs"
expect_match 'verdict=blocking' "$v" "a planned check that times out blocks the head"

origin t7script O_PR=docsproduct O_CHECK_SCRIPT=1
mkdir -p "$work/t7script"
jq -n '{version: 1, full: false, full_reason: "", profiles: ["docs"], rubrics: ["docs"], checks: [{script: "check-links --strict"}], skipped: []}' >"$work/t7script/plan.json"
v="$(scenario t7script)"
check "S9: a script check runs the integration-branch copy with its arguments" grep -rqF "script-check base args=--strict" "$work/t7script/state/state/logs"
check "S5: the PR head copy of the script never runs" bash -c "! grep -rqF --include='check-*.log' 'script-check pr' '$work/t7script/state/state/logs'"
expect_eq 0 "$(grep -c '^go-argc=' "$work/t7script/calls.log")" "S17: a script check replaces the list, no go check runs"

mkdir -p "$work/t7noscript"
jq -n '{version: 1, full: false, full_reason: "", profiles: ["docs"], rubrics: ["docs"], checks: [{script: "absent-check"}], skipped: []}' >"$work/t7noscript/plan.json"
v="$(scenario t7noscript)"
expect_match 'verdict=blocking' "$v" "S9: a planned script missing on the integration branch blocks the head"


echo "## I0046 T7 review: the plan fallbacks are pinned (S8, S17)"
origin t7full O_PR=docsproduct
mkdir -p "$work/t7full"
jq -n '{version: 1, full: true, full_reason: "unmatched path: Makefile", profiles: [], rubrics: [], checks: [], skipped: []}' >"$work/t7full/plan.json"
scenario t7full >/dev/null
expect_eq 3 "$(grep -c '^go-argc=' "$work/t7full/calls.log")" "S17: a full plan runs the whole review.checks list"
expect_match '^full list: unmatched path: Makefile' "$(cat "$work"/t7full/state/state/logs/*/plan.log)" "S8: a full plan records its reason"

origin t7version O_PR=docsproduct
mkdir -p "$work/t7version"
jq -n '{version: 2, full: false, full_reason: "", profiles: [], rubrics: [], checks: [{command: "go -C apps/cli vet ./..."}], skipped: []}' >"$work/t7version/plan.json"
scenario t7version >/dev/null
expect_eq 3 "$(grep -c '^go-argc=' "$work/t7version/calls.log")" "S8: an unknown plan version runs the whole list"
expect_match '^plan unavailable \(unreadable' "$(cat "$work"/t7version/state/state/logs/*/plan.log)" "S8: an unknown version records the fallback"

origin t7frac O_PR=docsproduct
mkdir -p "$work/t7frac"
jq -n '{version: 1, full: false, full_reason: "", profiles: [], rubrics: [], checks: [{command: "go -C apps/cli vet ./...", timeout: 1.5}], skipped: []}' >"$work/t7frac/plan.json"
scenario t7frac >/dev/null
expect_eq 3 "$(grep -c '^go-argc=' "$work/t7frac/calls.log")" "S8: a non-integer timeout runs the whole list"

echo "## I0046 T8: the review plan section and the rubrics in the prompt (S6, S7, S18)"
origin t8docs O_PR=docsproduct
mkdir -p "$work/t8docs"
jq -n '{version: 1, full: false, full_reason: "", profiles: ["docs"], rubrics: ["gabo-review-rubric"], checks: [{command: "go -C apps/cli vet ./..."}], skipped: [{check: "go -C apps/cli build ./...", reason: "no matched profile needs it"}, {check: "go -C apps/cli test ./...", reason: "no matched profile needs it"}]}' >"$work/t8docs/plan.json"
v="$(scenario t8docs)"
expect_match 'verdict=clean merge=' "$v" "S7: a docs-only PR still gets its model review and a verdict"
plan_order_ok() { local p c; p="$(grep -n -m1 '^### Review plan' "$1" | cut -d: -f1)"; c="$(grep -n -m1 '^### Checks' "$1" | cut -d: -f1)"; [[ -n "$p" && -n "$c" ]] && ((p > 1 && p < c)); }
check "S6: the review plan follows the verdict line and precedes the checks" plan_order_ok "$work/t8docs/posted_7.md"
check "S6: the plan names the matched profile" grep -qxF -- '- profiles: `docs`' "$work/t8docs/posted_7.md"
check "S6: the plan names the rubric in effect" grep -qxF -- '- rubrics: `gabo-review-rubric`' "$work/t8docs/posted_7.md"
check "S6: each check run is listed with its result" grep -qxF -- '- check run: `go -C apps/cli vet ./...` (passed)' "$work/t8docs/posted_7.md"
check "S6: a skipped check is listed with its reason" grep -qxF -- '- skipped: `go -C apps/cli build ./...` (no matched profile needs it)' "$work/t8docs/posted_7.md"
check "S6: a skipped test check never disappears" grep -qxF -- '- skipped: `go -C apps/cli test ./...` (no matched profile needs it)' "$work/t8docs/posted_7.md"
check "S7: the prompt names the matched rubric skill" grep -qxF -- '- gabo-review-rubric' "$work/t8docs/prompt_seen.txt"
check "S18: the prompt says the model runs nothing outside the review plan" grep -qF 'you run, start and install nothing outside the review plan' "$work/t8docs/prompt_seen.txt"
check "S18: the prompt carries the executed checks and results as data" bash -c "sed -n '/^----- BEGIN REVIEW PLAN CHECKS/,/^----- END REVIEW PLAN CHECKS/p' '$work/t8docs/prompt_seen.txt' | grep -qxF -- '- go -C apps/cli vet ./...: passed'"
check "S18: the Claude argv stays Read, Grep, Glob and Bash" grep -qE '^claude .*--tools Read,Grep,Glob,Bash ' "$work/t8docs/calls.log"
expect_eq 4 "$(grep -o 'Bash(' "$work/t8docs/calls.log" | wc -l)" "S18: Claude still allows only the four git commands"

origin t8mixed O_PR=docsproduct
mkdir -p "$work/t8mixed"
jq -n '{version: 1, full: false, full_reason: "", profiles: ["docs", "frontend"], rubrics: ["gabo-review-rubric", "gabo-review-design"], checks: [{command: "go -C apps/cli vet ./..."}], skipped: []}' >"$work/t8mixed/plan.json"
scenario t8mixed >/dev/null
check "S7: a mixed PR names every matched rubric skill" bash -c "grep -qxF -- '- gabo-review-rubric' '$work/t8mixed/prompt_seen.txt' && grep -qxF -- '- gabo-review-design' '$work/t8mixed/prompt_seen.txt'"
check "S6: a mixed plan names both rubrics" grep -qxF -- '- rubrics: `gabo-review-rubric, gabo-review-design`' "$work/t8mixed/posted_7.md"

origin t8full O_PR=docsproduct O_PROFILES=1
mkdir -p "$work/t8full"
jq -n '{version: 1, full: true, full_reason: "unmatched path: Makefile", profiles: [], rubrics: ["gabo-review-rubric"], checks: [], skipped: []}' >"$work/t8full/plan.json"
v="$(scenario t8full)"
check "S6: a fail-closed plan says full list with its reason" grep -qxF -- '- full list: unmatched path: Makefile' "$work/t8full/posted_7.md"
expect_match 'verdict=clean merge=' "$v" "S7: a fail-closed plan still runs the model review"

origin t8bad O_PR=docsproduct O_PROFILES=1
mkdir -p "$work/t8bad"
echo "not json" >"$work/t8bad/plan.json"
v="$(scenario t8bad)"
check "S6: an unavailable plan says full list with the fallback reason" grep -qE -- '^- full list: plan unavailable \(unreadable' "$work/t8bad/posted_7.md"
check "S7: an unavailable plan still names the code rubric" grep -qxF -- '- gabo-review-rubric' "$work/t8bad/prompt_seen.txt"
expect_match 'verdict=clean merge=' "$v" "S7: an unavailable plan still runs the model review"

echo "# I0046 T8: each engine's prompt carries the S18 paragraph and its argv stays as today"
origin t8pi O_REVIEWER=session O_ASSISTANT='[claude, pi]' O_PR=docsproduct
mkdir -p "$work/t8pi"
jq -n '{version: 1, full: false, full_reason: "", profiles: ["docs"], rubrics: ["gabo-review-rubric"], checks: [{command: "go -C apps/cli vet ./..."}], skipped: []}' >"$work/t8pi/plan.json"
SCENARIO_ENGINE=pi scenario t8pi >/dev/null
check "S18: the Pi prompt says the model runs nothing outside the plan" grep -qF 'you run, start and install nothing outside the review plan' "$work/t8pi/prompt_seen.txt"
check "S18: Pi has no bash tool" grep -qE '^pi .* --tools read,grep,find,ls --exclude-tools bash,edit,write,mcp__\* ' "$work/t8pi/calls.log"

origin t8cx O_REVIEWER=codex O_PR=docsproduct
mkdir -p "$work/t8cx"
jq -n '{version: 1, full: false, full_reason: "", profiles: ["docs"], rubrics: ["gabo-review-rubric"], checks: [{command: "go -C apps/cli vet ./..."}], skipped: []}' >"$work/t8cx/plan.json"
scenario t8cx >/dev/null
check "S18: the Codex prompt says the model runs nothing outside the plan" grep -qF 'you run, start and install nothing outside the review plan' "$work/t8cx/prompt_seen.txt"
check "S18: Codex stays read-only" grep -qE '^codex exec .* -s read-only ' "$work/t8cx/calls.log"

echo "1.0.0" >"$fake_home/.config/gabo/reviewer-isolation/opencode"
mkdir -p "$fake_home/.local/share/opencode"
echo '{"openai": {"type": "oauth"}}' >"$fake_home/.local/share/opencode/auth.json"
origin t8ox O_REVIEWER=opencode O_PR=docsproduct
mkdir -p "$work/t8ox"
jq -n '{version: 1, full: false, full_reason: "", profiles: ["docs"], rubrics: ["gabo-review-rubric"], checks: [{command: "go -C apps/cli vet ./..."}], skipped: []}' >"$work/t8ox/plan.json"
scenario t8ox REVIEWER_OPENCODE="$work/bin/opencode" >/dev/null
check "S18: the OpenCode prompt says the model runs nothing outside the plan" grep -qF 'you run, start and install nothing outside the review plan' "$work/t8ox/prompt_seen.txt"
check "S18: the OpenCode run keeps its argv" grep -qE '^opencode run --standalone --format json --agent gabo-review --file ' "$work/t8ox/calls.log"

echo "## #1515: a full list keeps the checks of the matched profiles (S4)"
go_runs() { grep '^go-argc=' "$work/$1/calls.log" | sed -E 's/^go-argc=[0-9]+ args=//; s/ (cwd|head|HOME)=.*$//' | paste -sd'|'; }
origin f1full O_PR=docsproduct O_PROFILES=1 O_CHECK_SCRIPT=1
mkdir -p "$work/f1full"
jq -n '{version: 1, full: true, full_reason: "unmatched path: Makefile", profiles: ["docs"], rubrics: ["gabo-review-rubric"], checks: [{command: "go -C apps/cli build ./..."}, {command: "go  -C apps/cli vet ./..."}, {command: "go -C apps/cli test ./..."}, {command: "go -C apps/cli version"}, {script: "check-links --strict", timeout: 7}], skipped: []}' >"$work/f1full/plan.json"
v="$(scenario f1full)"
expect_eq "go -C apps/cli build ./...|go -C apps/cli vet ./...|go -C apps/cli test ./...|go -C apps/cli version" "$(go_runs f1full)" "S4: review.checks in order, then the profile command, each once"
check "S4: the profile's script check runs on a full list" grep -rqF "script-check base args=--strict" "$work/f1full/state/state/logs"
check "S6: the profile's script check is listed as run" grep -qxF -- '- check run: `script check-links --strict` (passed)' "$work/f1full/posted_7.md"
expect_match 'verdict=clean merge=' "$v" "S4: a full list with passing profile checks is clean"

origin f1short O_PR=docsproduct O_PROFILES=1
mkdir -p "$work/f1short"
jq -n '{version: 1, full: true, full_reason: "unmatched path: Makefile", profiles: ["docs"], rubrics: ["gabo-review-rubric"], checks: [{command: "go -C apps/cli version"}], skipped: []}' >"$work/f1short/plan.json"
scenario f1short >/dev/null
expect_eq 4 "$(grep -c '^go-argc=' "$work/f1short/calls.log")" "S4: a full plan that omits review.checks still runs the whole list"

mkdir -p "$work/f1fail"
jq -n '{version: 1, full: true, full_reason: "unmatched path: Makefile", profiles: ["docs"], rubrics: ["gabo-review-rubric"], checks: [{script: "absent-check"}], skipped: []}' >"$work/f1fail/plan.json"
expect_match 'verdict=blocking' "$(scenario f1fail)" "S4: a failing profile check blocks a full-list head"

mkdir -p "$work/f1bad"
jq -n '{version: 1, full: true, full_reason: "unmatched path: Makefile", profiles: ["docs"], rubrics: [], checks: [{command: "go -C apps/cli version", timeout: 0}], skipped: []}' >"$work/f1bad/plan.json"
scenario f1bad >/dev/null
expect_eq "go -C apps/cli build ./...|go -C apps/cli vet ./...|go -C apps/cli test ./..." "$(go_runs f1bad)" "S8: an invalid full plan runs the whole review.checks list and nothing of the plan"

mkdir -p "$work/f1type"
jq -n '{version: 1, full: false, full_reason: "", profiles: ["docs"], rubrics: [], checks: [{command: "go -C apps/cli vet ./..."}, {command: 7}], skipped: []}' >"$work/f1type/plan.json"
scenario f1type >/dev/null
expect_eq "go -C apps/cli build ./...|go -C apps/cli vet ./...|go -C apps/cli test ./..." "$(go_runs f1type)" "S8: a plan with a check that is not text runs the whole review.checks list"

echo "## #1515: no review plan section without review.profiles (S14)"
no_plan_section() { [[ -f "$work/$1/posted_7.md" ]] && ! grep -qF '### Review plan' "$work/$1/posted_7.md"; }
origin f2none O_PR=docsproduct
mkdir -p "$work/f2none"
jq -n '{version: 1, full: true, full_reason: "no review.profiles", profiles: [], rubrics: ["gabo-review-rubric"], checks: [{command: "go -C apps/cli build ./..."}, {command: "go -C apps/cli vet ./..."}, {command: "go -C apps/cli test ./..."}], skipped: []}' >"$work/f2none/plan.json"
v="$(scenario f2none)"
expect_match 'verdict=clean merge=' "$v" "S14: a project without profiles still gets its verdict"
check "S14: no review plan section without profiles" no_plan_section f2none
expect_eq 3 "$(grep -c '^go-argc=' "$work/f2none/calls.log")" "S14: the same three checks run, each once"
mkdir -p "$work/f2bad"
echo "not json" >"$work/f2bad/plan.json"
scenario f2bad >/dev/null
check "S14: no review plan section without profiles when the plan is unavailable" no_plan_section f2bad
expect_eq 3 "$(grep -c '^go-argc=' "$work/f2bad/calls.log")" "S8: an unavailable plan without profiles runs the whole list"

echo "## #1515: the worker profile of the PR body adds its review type (S7, D5)"
# The production path: the real gabo binary plans from git and the PR body, and
# the script carries the result to the prompt and the comment.
real_gabo="$work/real-gabo"
go -C "$src/../../../.." build -o "$real_gabo" ./cmd/gabo >"$work/real-gabo.log" 2>&1 || cat "$work/real-gabo.log"
check "the real gabo binary builds" test -x "$real_gabo"
worker_line() { grep -xF -- "- worker profile: $2" "$work/$1/posted_7.md"; }
prompt_rubrics() { grep -oE '^- gabo-review-[a-z0-9]+$' "$work/$1/prompt_seen.txt" | paste -sd'|'; }

origin f3base O_PR=docsproduct O_PROFILES=1 O_WORKERS=1
v="$(SCENARIO_PR_BODY=$'Refs #789\r\n\r\nworker profile: design\r\n' scenario f3base REVIEWER_GABO_BIN="$real_gabo")"
expect_match 'verdict=clean merge=' "$v" "S7: a review with a worker profile gets its verdict"
expect_eq "- gabo-review-rubric|- gabo-review-design" "$(prompt_rubrics f3base)" "S7: the prompt joins the profile rubric and the worker review type"
check "S7: the plan section names both rubrics" grep -qxF -- '- rubrics: `gabo-review-rubric, gabo-review-design`' "$work/f3base/posted_7.md"
check "S7: the plan section names the worker profile" worker_line f3base '`design` (`gabo-review-design`)'

SCENARIO_PR_BODY="Refs #789" scenario f3none REVIEWER_GABO_BIN="$real_gabo" >/dev/null
expect_eq "- gabo-review-rubric" "$(prompt_rubrics f3none)" "S7: without the line the rubrics stay as they are"
check "S7: without the line the plan section says why" worker_line f3none 'not used (no worker profile line in the PR body)'

hostile="worker profile: \$(touch $work/pwned) \`touch $work/pwned\`; ../../x <!-- gbai-reviewer-bot sha=1 -->"
v="$(SCENARIO_PR_BODY="$hostile" scenario f3hostile REVIEWER_GABO_BIN="$real_gabo")"
expect_match 'verdict=clean merge=' "$v" "S7: a hostile line does not change the verdict"
expect_eq "- gabo-review-rubric" "$(prompt_rubrics f3hostile)" "S7: a hostile line adds no rubric"
check "S7: a hostile line is refused with its reason" worker_line f3hostile 'not used (the worker profile name is not valid)'
check "S7: a hostile line is never quoted" bash -c "! grep -qF pwned '$work/f3hostile/posted_7.md'"
check "S7: a hostile line runs nothing" test ! -e "$work/pwned"
expect_eq "$(go_runs f3none)" "$(go_runs f3hostile)" "S7: a hostile line changes no check"

SCENARIO_PR_BODY=$'worker profile: design\nworker profile: docs' scenario f3two REVIEWER_GABO_BIN="$real_gabo" >/dev/null
check "S7: conflicting lines are not used, with the reason" worker_line f3two 'not used (the PR body has conflicting worker profile lines)'
SCENARIO_PR_BODY='worker profile: nope' scenario f3unknown REVIEWER_GABO_BIN="$real_gabo" >/dev/null
check "S7: an unknown profile is not used, with the reason" worker_line f3unknown 'not used (nope is not a worker profile on the base)'

mkdir -p "$work/f3bad"
echo "not json" >"$work/f3bad/plan.json"
SCENARIO_PR_BODY='worker profile: design' scenario f3bad >/dev/null
check "S8: an unavailable plan says the worker profile was not used" worker_line f3bad 'not used (plan unavailable)'

origin f3head O_PR=docsproduct O_PROFILES=1 O_WORKERS=head
SCENARIO_PR_BODY='worker profile: design' scenario f3head REVIEWER_GABO_BIN="$real_gabo" >/dev/null
expect_eq "- gabo-review-rubric|- gabo-review-design" "$(prompt_rubrics f3head)" "S5: the review type is the base's, never the PR head's"
expect_eq 3 "$(grep -c '^go-argc=' "$work/f3head/calls.log")" "S4: a full list keeps every check with a worker profile"

origin f3plain O_PR=docsproduct O_WORKERS=1
SCENARIO_PR_BODY='worker profile: design' scenario f3plain REVIEWER_GABO_BIN="$real_gabo" >/dev/null
check "S14: a worker profile adds no plan section without review.profiles" no_plan_section f3plain
expect_eq "- gabo-review-rubric" "$(prompt_rubrics f3plain)" "S14: a project without review.profiles keeps its rubrics"


echo "## T8 (intent 0049 S14): the reviewer keeps a record of each check that ran"
record_calls() { grep '^gabo-call reviewer record ' "$work/$1/calls.log"; }
origin f8rec O_PR=docsproduct
mkdir -p "$work/f8rec"
jq -n '{version: 1, full: true, full_reason: "no review.profiles", profiles: [], rubrics: ["gabo-review-rubric"], checks: [{command: "go -C apps/cli build ./..."}, {command: "go -C apps/cli vet ./..."}, {command: "go -C apps/cli test ./..."}], skipped: []}' >"$work/f8rec/plan.json"
v8="$(scenario f8rec)"
expect_match 'verdict=clean merge=' "$v8" "S14: the review gets its verdict with the records"
expect_eq 3 "$(record_calls f8rec | wc -l)" "S14: one record for each check that ran"
expect_eq 3 "$(record_calls f8rec | grep -c -- "--commit $MERGE_SHA ")" "S14: each record names the merge commit"
expect_eq 3 "$(record_calls f8rec | grep -c -- '--kind command --entry go -C apps/cli ')" "S14: each record names its kind and entry"
check "S14: the record of vet names its entry" bash -c "grep '^gabo-call reviewer record ' '$work/f8rec/calls.log' | grep -qF -- '--entry go -C apps/cli vet ./...'"
expect_eq 3 "$(record_calls f8rec | grep -cE -- '--exit 0 --seconds [0-9]+ --output ')" "S14: each record names its exit, seconds and output"

# A gabo that refuses the record (an older gabo, or a failed write) changes neither the verdict nor the comment.
v8r="$(scenario f8refuse FAIL_RECORD=1)"
expect_eq "$v8" "$v8r" "S14: a refused record leaves the verdict line as it is"
# The time column of a check (whole seconds) differs from run to run; the rest of the comment must not.
comment_without_times() { sed -E 's/ [0-9]+s \|/ Ns |/g' "$work/$1/posted_7.md"; }
same_comment_without_times() { diff -q <(comment_without_times "$1") <(comment_without_times "$2") >/dev/null; }
check "S14: a refused record leaves the posted comment as it is" same_comment_without_times f8rec f8refuse
expect_eq 3 "$(record_calls f8refuse | wc -l)" "S14: the refused record is still attempted once per check"

# The real gabo writes the record in the state folder of the reviewer, as reviewer.
origin f8real O_PR=docsproduct
v8real="$(scenario f8real REVIEWER_GABO_BIN="$real_gabo")"
expect_match 'verdict=clean merge=' "$v8real" "S14: the real gabo keeps the review verdict"
check "S14: the real gabo writes the record with the merge commit" grep -qF "\"commit\": \"$MERGE_SHA\"" "$fake_home/.local/state/gabo/checks.json"
check "S14: the record of the real gabo names the reviewer as its author" grep -qF '"by": "reviewer"' "$fake_home/.local/state/gabo/checks.json"


# An upgrade PR runs its checks with GABO_UPGRADE_PR=1 (gabo check only validates there): none is recorded.
origin f8upgrade O_STAMP=0.4.0 O_PR=upgrade O_HEAD_STAMP=9.9.9 O_AUTO_MERGE=true O_CHECKS='go -C apps/cli test ./...
gabo check'
scenario f8upgrade GABO_VERSION=0.4.1 >/dev/null
check "S14: an upgrade PR keeps no record of its checks" bash -c "! grep -q '^gabo-call reviewer record ' '$work/f8upgrade/calls.log'"

# review.check_env: a listed name reaches the record by name, never with its value.
origin f8env O_PR=docsproduct O_CHECK_ENV='TEST_DB_URL'
mkdir -p "$work/f8env"
jq -n '{version: 1, full: true, full_reason: "no review.profiles", profiles: [], rubrics: ["gabo-review-rubric"], checks: [{command: "go -C apps/cli build ./..."}], skipped: []}' >"$work/f8env/plan.json"
scenario f8env TEST_DB_URL=listed-value >/dev/null
check "S14: a listed check_env name is passed to the record by name" bash -c "grep '^gabo-call reviewer record ' '$work/f8env/calls.log' | grep -qF -- '--env TEST_DB_URL'"
check "S14: the value of a listed name is not in any record call" bash -c "! grep '^gabo-call reviewer record ' '$work/f8env/calls.log' | grep -q listed-value"

# A passing result of the coder is a record the reviewer never reads: the whole plan still runs.
origin f8coder O_PR=docsproduct
mkdir -p "$work/f8coder" "$work/f8coder-state/gabo"
jq -n '{version: 1, full: true, full_reason: "no review.profiles", profiles: [], rubrics: ["gabo-review-rubric"], checks: [{command: "go -C apps/cli build ./..."}, {command: "go -C apps/cli vet ./..."}, {command: "go -C apps/cli test ./..."}], skipped: []}' >"$work/f8coder/plan.json"
f8tree="$(git -C "$ORIGIN" rev-parse "$MERGE_SHA^{tree}")"
jq -n --arg at "$(date -u +%Y-%m-%dT%H:%M:%SZ)" --arg tree "$f8tree" --arg commit "$MERGE_SHA" --arg machine "$(hostname)" '{schema: 1, records: [{tree: $tree, command: "go -C apps/cli build ./...", machine: $machine, gabo_version: "0.4.0", commit: $commit, by: "coder", exit: 0, output: "ok", seconds: 1, at: $at}]}' >"$work/f8coder-state/gabo/checks.json"
v8coder="$(scenario f8coder XDG_STATE_HOME="$work/f8coder-state")"
expect_match 'verdict=clean merge=' "$v8coder" "S14: a passing result of the coder gets its verdict"
expect_eq 3 "$(grep -c '^go-argc=' "$work/f8coder/calls.log")" "S14: a passing result of the coder still runs the whole plan"

# The checks share the merge worktree: a check that leaves it changed keeps no record, nor the next one.
origin f8dirty O_PR=docsproduct
mkdir -p "$work/f8dirty"
jq -n '{version: 1, full: true, full_reason: "no review.profiles", profiles: [], rubrics: ["gabo-review-rubric"], checks: [{command: "go -C apps/cli build ./..."}, {command: "go -C apps/cli vet ./..."}, {command: "go -C apps/cli test ./..."}], skipped: []}' >"$work/f8dirty/plan.json"
scenario f8dirty DIRTY_CHECK='go -C apps/cli vet' >/dev/null
expect_eq 1 "$(record_calls f8dirty | wc -l)" "S14: only the check that left the merge worktree as it found it is recorded"
check "S14: the check that changed the worktree is not recorded" bash -c "! grep '^gabo-call reviewer record ' '$work/f8dirty/calls.log' | grep -qF -- '--entry go -C apps/cli vet'"
check "S14: the check after a changed worktree is not recorded" bash -c "! grep '^gabo-call reviewer record ' '$work/f8dirty/calls.log' | grep -qF -- '--entry go -C apps/cli test'"


# A script check records its kind, entry and the content of the base copy that ran.
origin f8script O_PR=docsproduct O_CHECK_SCRIPT=1
mkdir -p "$work/f8script"
jq -n '{version: 1, full: false, full_reason: "", profiles: ["docs"], rubrics: ["docs"], checks: [{script: "check-links --strict"}], skipped: []}' >"$work/f8script/plan.json"
scenario f8script >/dev/null
check "S14: a script check record names its kind and entry" bash -c "grep '^gabo-call reviewer record ' '$work/f8script/calls.log' | grep -qF -- '--kind script --entry check-links --strict '"
check "S14: a script check record names the base copy that ran" bash -c "grep '^gabo-call reviewer record ' '$work/f8script/calls.log' | grep -qE -- ' --script [^ ]+'"

# I0048V17: review.product_qa (intent 0048 S14). The reviewer reads the key from the plan of the base commit
# (gabo reviewer plan --json, object product_qa); the loader and the glob matcher are tested in Go. Here the
# fixture plan is written by hand: scenario takes it from SCENARIO_PLAN.
pq_plan() { # pq_plan <applies true|false> <build json> <program>: a plan with review.product_qa configured
  jq -n --argjson applies "$1" --argjson build "$2" --arg program "$3" \
    '{version: 1, base: "dev", head: "head", base_commit: "b", head_commit: "h", profiles: [], full: true, full_reason: "fixture", rubrics: ["gabo-review-rubric"], checks: [], skipped: [], product_qa: {configured: true, applies: $applies, paths: ["src/**"], exclude: [], build: $build, program: $program}}'
}
pq_old='{"version": 1, "base": "dev", "head": "head", "base_commit": "b", "head_commit": "h", "profiles": [], "full": true, "full_reason": "fixture", "rubrics": ["gabo-review-rubric"], "checks": [], "skipped": []}'
pq_text=$'    paths: ["src/**"]\n    build: git --version\n    program: git'
pq_contract=$'S1: `git --version` prints the version\nS2: `gabo version` prints the version'
origin pqkey O_PR=productqa O_PRODUCT_QA="$pq_text"
SCENARIO_PLAN="$(pq_plan true '{"command": "git --version"}' git)" SCENARIO_CONTRACT="$pq_contract" qa_scenario pqkey CLAUDE_MODE=qa_pass >/dev/null
check "I0048V17: S1 runs the program of the plan's key and passes" grep -qxF -- '- S1 (`git --version` prints the version): pass `git --version` exit 0' "$work/pqkey/posted_7.md"
check "I0048V17: S2 does not start with the program and is not run" grep -qxF -- '- S2 (`gabo version` prints the version): not run: the command does not start with review.product_qa.program' "$work/pqkey/posted_7.md"
check "I0048V17: the Product QA section reads not run while a line is not run" grep -qxF '### Product QA (not run)' "$work/pqkey/posted_7.md"
check "I0048V17: no gabo CLI is built for a product key" bash -c "! grep -q 'build -o' '$work/pqkey/calls.log'"

origin pqnoapply O_PR=productqa O_PRODUCT_QA="$pq_text"
SCENARIO_PLAN="$(pq_plan false '{"command": "git --version"}' git)" SCENARIO_CONTRACT="$pq_contract" qa_scenario pqnoapply CLAUDE_MODE=qa_pass >/dev/null
check "I0048V17: a change the plan does not apply to reads not applicable" grep -qxF '### Product QA (not applicable)' "$work/pqnoapply/posted_7.md"

origin pqbuild O_PR=productqa O_PRODUCT_QA="$pq_text"
SCENARIO_PLAN="$(pq_plan true '{"command": "git --no-such-option"}' git)" SCENARIO_CONTRACT="$pq_contract" qa_scenario pqbuild CLAUDE_MODE=qa_pass >/dev/null
check "I0048V17: a failed build of the plan's key reads build under test: failed" grep -qxF 'build under test: failed' "$work/pqbuild/posted_7.md"

origin pqscript O_PR=productqa O_CHECK_SCRIPT=1 O_PRODUCT_QA="$pq_text"
SCENARIO_PLAN="$(pq_plan true '{"script": "check-links", "timeout": 60}' git)" SCENARIO_CONTRACT="$pq_contract" qa_scenario pqscript CLAUDE_MODE=qa_pass >/dev/null
check "I0048V17: a build that is a base check script runs and passes" grep -qxF 'build under test: passed' "$work/pqscript/posted_7.md"

origin pqfail O_PR=productqa O_PRODUCT_QA="$pq_text"
SCENARIO_PLAN="$(pq_plan true '{"command": "git --version"}' git)" SCENARIO_CONTRACT="$pq_contract" qa_scenario pqfail FAIL_CHECK=vet CLAUDE_MODE=qa_pass >/dev/null
check "I0048V17: a failed check skips the product key run (S13)" grep -qxF 'not run: checks failed' "$work/pqfail/posted_7.md"

origin pqutf8 O_PR=utf8 O_PRODUCT_QA="$pq_text"
SCENARIO_PLAN="$(pq_plan true '{"command": "git --version"}' git)" SCENARIO_CONTRACT="$pq_contract" qa_scenario pqutf8 CLAUDE_MODE=qa_pass >/dev/null
check "I0048V17: a non-ASCII path the plan applies to runs the contract" grep -qxF 'build under test: passed' "$work/pqutf8/posted_7.md"

# Silent skip: the base has the key, and the plan gives no readable object: never "not applicable", never a clean skip.
origin pqnoplan O_PR=productqa O_PRODUCT_QA="$pq_text"
qa_scenario pqnoplan CLAUDE_MODE=qa_pass >/dev/null
check "I0048V17: a key with no plan (plan unavailable) reads not run, never skipped" grep -qxF '### Product QA (not run)' "$work/pqnoplan/posted_7.md"
check "I0048V17: the not run reason names the key and the plan" grep -qF 'not run: review.product_qa is in the base gabo.yaml and the reviewer plan gives no usable product_qa' "$work/pqnoplan/posted_7.md"
origin pqold O_PR=productqa O_PRODUCT_QA="$pq_text"
SCENARIO_PLAN="$pq_old" qa_scenario pqold CLAUDE_MODE=qa_pass >/dev/null
check "I0048V17: a plan of an older gabo with no product_qa object reads not run" grep -qF 'not run: review.product_qa is in the base gabo.yaml' "$work/pqold/posted_7.md"
origin pqbadobj O_PR=productqa O_PRODUCT_QA="$pq_text"
SCENARIO_PLAN='{"version": 1, "full": true, "checks": [], "product_qa": "yes"}' qa_scenario pqbadobj CLAUDE_MODE=qa_pass >/dev/null
check "I0048V17: an unreadable product_qa object reads not run" grep -qF 'not run: review.product_qa is in the base gabo.yaml' "$work/pqbadobj/posted_7.md"

# Without the key: gabo's own source counts only with apps/cli/cmd/gabo; a project without it reads not configured.
origin pqnocli O_NO_CLI=1 O_PR=skills
qa_scenario pqnocli >/dev/null
check "I0048V17: a project without gabo CLI source and without the key reads not configured" grep -qxF '### Product QA (not configured)' "$work/pqnocli/posted_7.md"
origin pqnocli2 O_NO_CLI=1 O_PR=productqa
qa_scenario pqnocli2 >/dev/null
check "I0048V17: a product change in such a project reads not configured too" grep -qxF '### Product QA (not configured)' "$work/pqnocli2/posted_7.md"

# A failed read of the merge tree is not run, never not configured.
real_git="$(command -v git)"
mkdir -p "$work/gitwrap"
printf '#!/usr/bin/env bash\nif [[ -n "${FAIL_LS_TREE:-}" && " $* " == *" ls-tree "* ]]; then echo "fatal: simulated" >&2; exit 128; fi\nexec %s "$@"\n' "$real_git" >"$work/gitwrap/git"
chmod +x "$work/gitwrap/git"
origin pqlsfail O_NO_CLI=1 O_PR=productqa
( PATH="$work/gitwrap:$PATH"; qa_scenario pqlsfail FAIL_LS_TREE=1 CLAUDE_MODE=qa_pass >/dev/null )
check "I0048V17: a failed git ls-tree reads Product QA not run" grep -qxF '### Product QA (not run)' "$work/pqlsfail/posted_7.md"
check "I0048V17: a failed git ls-tree names its reason, never not configured" grep -qF 'not run: could not read the merge tree to look for gabo CLI source (apps/cli/cmd/gabo)' "$work/pqlsfail/posted_7.md"

echo "# I0048V14: an intent pull request runs its scripted close rows on the merge result (intent 0048 S11)"
# intent_plan <slug> <check...>: the fixture of gabo reviewer plan --intent, one close row per check.
intent_plan() {
  local slug="$1"
  shift
  printf '%s\n' "$@" | jq -R . | jq -sc --arg i "$slug" '{version: 1, intent: $i, base: "dev", head: "head", base_commit: "b", head_commit: "h", rows: [to_entries[] | {id: ("V" + ((.key + 1) | tostring)), when: "close", kind: "script", check: .value, new: false, status: "runs"}], failing: 0}'
}
# intent_scenario <name>: a review of PR 7 whose head branch is the intent 0048-close-fixture.
intent_scenario() {
  local name="$1"
  shift
  SCENARIO_HEAD_BRANCH=0048-close-fixture scenario "$name" "$@"
}
origin v14fail O_INTENT=0048-close-fixture O_CLOSE_EXIT=1
SCENARIO_INTENT_PLAN="$(intent_plan 0048-close-fixture check-close)" intent_scenario v14fail >/dev/null
check "I0048V14: a close script that exits 1 on the integration branch fails reviewer/tests" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/v14fail/calls.log"
check "I0048V14: a failed close script is no merge" no_merge v14fail
check "I0048V14: the comment names the close script" grep -qF "check-close" "$work/v14fail/posted_7.md"

origin v14pass O_INTENT=0048-close-fixture
SCENARIO_INTENT_PLAN="$(intent_plan 0048-close-fixture check-close)" intent_scenario v14pass >/dev/null
check "I0048V14: a close script that exits 0 leaves reviewer/tests success" grep -q "^STATUS $HEAD_SHA reviewer/tests success" "$work/v14pass/calls.log"
check "I0048V14: the comment names the passed close script" grep -qF "check-close" "$work/v14pass/posted_7.md"

origin v14missing O_INTENT=0048-close-fixture
SCENARIO_INTENT_PLAN='{"version": 1, "intent": "0048-close-fixture", "rows": [{"id":"V25","when":"close","kind":"script","check":"check-gone","new":false,"status":"missing script"}], "failing": 1}' INTENT_PLAN_EXIT=1 intent_scenario v14missing >/dev/null
check "I0048V14 M1: the comment names the close row V25 of the missing script" grep -qF "close row V25" "$work/v14missing/posted_7.md"
check "I0048V14: a close script missing on the integration branch fails reviewer/tests" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/v14missing/calls.log"
check "I0048V14: the comment names the missing close script" grep -qF "check-gone" "$work/v14missing/posted_7.md"

origin v14name O_INTENT=0048-close-fixture
SCENARIO_INTENT_PLAN="$(intent_plan 0048-close-fixture 'check clöse')" intent_scenario v14name >/dev/null
check "I0048V14: a close script name with a space or non-ASCII fails closed" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/v14name/calls.log"

origin v14edit O_INTENT=0048-close-fixture O_CLOSE_EXIT=1 O_PR=intentedit
SCENARIO_INTENT_PLAN="$(intent_plan 0048-close-fixture check-close)" intent_scenario v14edit >/dev/null
check "I0048V14: a head that edits the close script to exit 0 still fails (the base copy judges)" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/v14edit/calls.log"
check "I0048V14: a head that edits the close script is no merge" no_merge v14edit

origin v14task
SCENARIO_INTENT_PLAN="$(intent_plan 0048-close-fixture check-close)" scenario v14task >/dev/null
check "I0048V14: a task pull request runs no close script and asks gabo for no intent plan" bash -c "! grep -q 'reviewer plan --intent' '$work/v14task/calls.log'"
check "I0048V14: a task pull request names no close script" bash -c "! grep -qF check-close '$work/v14task/posted_7.md'"

origin v14oldintent
SCENARIO_INTENT_PLAN="$(intent_plan 0048-close-fixture check-close)" intent_scenario v14oldintent >/dev/null
check "I0048V14: an intent with no proof.md on the base (an old intent) runs no close row" bash -c "! grep -q 'reviewer plan --intent' '$work/v14oldintent/calls.log'"
check "I0048V14: an old intent keeps reviewer/tests success" grep -q "^STATUS $HEAD_SHA reviewer/tests success" "$work/v14oldintent/calls.log"

origin v14proof O_INTENT=0048-close-fixture
intent_scenario v14proof >/dev/null
check "I0048V14: a proof.md that cannot be read fails reviewer/tests" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/v14proof/calls.log"
check "I0048V14: the reason names the error that gabo printed" grep -qF "read proof.md of intent" "$work/v14proof/posted_7.md"

echo "# I0048V17: the product QA not run reason names the error gabo printed"
origin pqerr O_PR=productqa O_PRODUCT_QA="$pq_text"
PLAN_ERROR='Error: review.product_qa: path pattern "src/[" cannot be read' qa_scenario pqerr CLAUDE_MODE=qa_pass >/dev/null
check "I0048V17: the not run reason names the key and the error of the plan" grep -qF 'review.product_qa: path pattern "src/[" cannot be read' "$work/pqerr/posted_7.md"

origin v14tree O_INTENT=0048-close-fixture
( PATH="$work/gitwrap:$PATH"; SCENARIO_INTENT_PLAN="$(intent_plan 0048-close-fixture check-close)" intent_scenario v14tree FAIL_LS_TREE=1 >/dev/null )
check "I0048V14: a base tree that cannot be read fails reviewer/tests, never a silent skip" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/v14tree/calls.log"
check "I0048V14: the reason names the failed read of the base tree" grep -qF "could not read the base tree" "$work/v14tree/posted_7.md"

echo "# I0048V14 follow-up: close command rows, refused plans, wrong row types, pipes in names, head names"
# once_in_calls <name> <pattern> <count>: the fixture's calls.log holds the pattern that many times.
once_in_calls() { [[ "$(grep -c -- "$2" "$work/$1/calls.log")" -eq "$3" ]]; }
# intent_rows <rows json>: the plan of gabo reviewer plan --intent with these rows.
intent_rows() {
  jq -nc --argjson rows "$1" '{version: 1, intent: "0048-close-fixture", base: "dev", head: "head", base_commit: "b", head_commit: "h", rows: $rows, failing: 0}'
}
vet_row='[{"id":"V1","when":"close","kind":"command","check":"go -C apps/cli vet ./...","new":false,"status":"runs","runs":"review.checks"}]'
origin v14cmd O_INTENT=0048-close-fixture
SCENARIO_INTENT_PLAN="$(intent_rows "$vet_row")" intent_scenario v14cmd >/dev/null
check "I0048V14: a close command that review.checks runs runs once, not twice" once_in_calls v14cmd "args=go -C apps/cli vet" 1
check "I0048V14: a close command that review.checks runs leaves reviewer/tests success" grep -q "^STATUS $HEAD_SHA reviewer/tests success" "$work/v14cmd/calls.log"

origin v14cmdnarrow O_INTENT=0048-close-fixture
SCENARIO_PLAN='{"version": 1, "full": false, "checks": [], "profiles": [], "rubrics": [], "skipped": []}' SCENARIO_INTENT_PLAN="$(intent_rows "$vet_row")" intent_scenario v14cmdnarrow >/dev/null
check "I0048V14: a close command the narrowed plan left out runs once, from the close row" once_in_calls v14cmdnarrow "args=go -C apps/cli vet" 1
check "I0048V14: the comment names the close command that ran" grep -qF "go -C apps/cli vet" "$work/v14cmdnarrow/posted_7.md"

# I0048V14: a close script that two rows name, or that the plan already runs, runs once (intent 0048 S11, T12).
origin v14dupscript O_INTENT=0048-close-fixture
SCENARIO_INTENT_PLAN="$(intent_plan 0048-close-fixture check-close check-close)" intent_scenario v14dupscript >/dev/null
check "I0048V14: a close script that two rows name runs once, not twice" once_in_calls v14dupscript "--kind script --entry check-close" 1
check "I0048V14: a close script that two rows name leaves reviewer/tests success" grep -q "^STATUS $HEAD_SHA reviewer/tests success" "$work/v14dupscript/calls.log"

origin v14planscript O_INTENT=0048-close-fixture
SCENARIO_PLAN='{"version": 1, "full": false, "checks": [{"script": "check-close"}], "profiles": [], "rubrics": [], "skipped": []}' SCENARIO_INTENT_PLAN="$(intent_plan 0048-close-fixture check-close)" intent_scenario v14planscript >/dev/null
check "I0048V14: a close script the plan already runs runs once, not twice" once_in_calls v14planscript "--kind script --entry check-close" 1
check "I0048V14: a close script the plan already runs leaves reviewer/tests success" grep -q "^STATUS $HEAD_SHA reviewer/tests success" "$work/v14planscript/calls.log"

npm_row='[{"id":"V1","when":"close","kind":"command","check":"npm test","new":false,"status":"not configured"}]'
origin v14nc O_INTENT=0048-close-fixture
SCENARIO_INTENT_PLAN="$(intent_rows "$npm_row")" intent_scenario v14nc >/dev/null
check "I0048V14: a close command no configured check runs fails reviewer/tests" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/v14nc/calls.log"
check "I0048V14: the reason names the close row that no configured check runs" grep -qF "npm test" "$work/v14nc/posted_7.md"

origin v14refuse O_INTENT=0048-close-fixture
SCENARIO_INTENT_PLAN='{"version": 1, "rows": [], "failing": 0, "problems": ["line 3: a pipe line belongs to no table"]}' INTENT_PLAN_EXIT=1 intent_scenario v14refuse >/dev/null
check "I0048V14: a plan that refuses the proof fails reviewer/tests" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/v14refuse/calls.log"
check "I0048V14: the reason names each problem the plan printed" grep -qF "belongs to no table" "$work/v14refuse/posted_7.md"

origin v14type O_INTENT=0048-close-fixture
SCENARIO_INTENT_PLAN='{"version": 1, "rows": ["x"]}' intent_scenario v14type >/dev/null
check "I0048V14: a row of the wrong type fails reviewer/tests" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/v14type/calls.log"
check "I0048V14: the reason says the plan cannot be read" grep -qF "cannot be read" "$work/v14type/posted_7.md"

origin v14pipe O_INTENT=0048-close-fixture
SCENARIO_INTENT_PLAN="$(intent_plan 0048-close-fixture 'check-a|b')" intent_scenario v14pipe >/dev/null
check "I0048V14: a check name with a pipe fails and its cell is escaped" grep -qF "check-a&#124;b" "$work/v14pipe/posted_7.md"

origin v14head O_INTENT=0048-close.x_1 O_CLOSE_EXIT=1
SCENARIO_HEAD_BRANCH=0048-close.x_1 SCENARIO_INTENT_PLAN="$(intent_plan 0048-close.x_1 check-close)" scenario v14head >/dev/null
check "I0048V14: an intent branch with dots and underscores runs its close row" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/v14head/calls.log"
check "I0048V14: that intent's close row is named in the comment" grep -qF "check-close" "$work/v14head/posted_7.md"

echo "# I0048V14 follow-up: the real plan (missing script, pr rows, refusal, fenced rows) and the timeout of the entry"
cli_dir="$(cd "$(dirname "$0")/../../../../.." && pwd)"
REAL_GABO_BIN="$work/bin/gabo-real"
( cd "$cli_dir" && go build -o "$REAL_GABO_BIN" ./cmd/gabo ) || { echo "FAIL: cannot build the real gabo in $cli_dir"; exit 1; }
export REAL_GABO_BIN
origin realmissing O_REAL_YAML=1 O_INTENT=0048-close-fixture O_INTENT_ROWS='| V25 | S1.1 | code | - | - | Run the close script. | It exits 0. | script | close | script: check-gone |'
intent_scenario realmissing REAL_GABO_PLAN=1 >/dev/null
check "I0048V14 M1: a close script missing on the integration branch fails reviewer/tests (real gabo)" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/realmissing/calls.log"
check "I0048V14 M1: the comment names the close row V25 and its script check-gone (real gabo)" bash -c "grep -qF 'close row V25' '$work/realmissing/posted_7.md' && grep -qF check-gone '$work/realmissing/posted_7.md'"

origin realpr O_REAL_YAML=1 O_INTENT=0048-close-fixture O_INTENT_ROWS='| V1 | S1.1 | code | - | - | Run the close script. | It exits 0. | script | close | script: check-close |\n| V2 | S1.2 | code | - | - | Run npm. | ok | script | pr | npm test |'
intent_scenario realpr REAL_GABO_PLAN=1 >/dev/null
check "I0048V14 M2: a pr row no entry runs does not fail an intent's close rows (real gabo exits 1)" grep -q "^STATUS $HEAD_SHA reviewer/tests success" "$work/realpr/calls.log"
check "I0048V14 M2: the close script still runs next to the pr row (real gabo)" grep -qF check-close "$work/realpr/posted_7.md"

origin realrefuse O_REAL_YAML=1 O_INTENT=0048-close-fixture O_INTENT_ROWS='| V1 | S1.1 | code | - | - | Run the close script. | It exits 0. | scritp | close | script: check-close |'
intent_scenario realrefuse REAL_GABO_PLAN=1 >/dev/null
check "I0048V14 M3: a refused proof fails reviewer/tests and names its problem (real gabo)" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/realrefuse/calls.log"
check "I0048V14 M3: the comment names the problem (real gabo)" grep -qF 'has who "scritp"' "$work/realrefuse/posted_7.md"

origin realfence O_REAL_YAML=1 O_INTENT=0048-close-fixture O_INTENT_ROWS='| V1 | S1.1 | code | - | - | Run the close script. | It exits 0. | script | close | script: check-close |\n\n```markdown\n| example | x |\n```\n\nUse a | b in the text.'
intent_scenario realfence REAL_GABO_PLAN=1 >/dev/null
check "I0048V14 M3: a fenced example and a pipe in prose are read as today (real gabo)" grep -q "^STATUS $HEAD_SHA reviewer/tests success" "$work/realfence/calls.log"

origin realnew O_REAL_YAML=1 O_INTENT=0048-close-fixture O_INTENT_ROWS='| V1 | S1.1 | code | - | - | Run the close script. | It exits 0. | script | close | script: check-close (new) |'
intent_scenario realnew REAL_GABO_PLAN=1 >/dev/null
check "I0048V14: a close script marked new that is on the integration branch runs (real gabo)" grep -q "^STATUS $HEAD_SHA reviewer/tests success" "$work/realnew/calls.log"
check "I0048V14: that script is a check of the comment (real gabo)" grep -qF "check-close" "$work/realnew/posted_7.md"

origin realhide O_REAL_YAML=1 O_CLOSE_EXIT=1 O_INTENT=0048-close-fixture O_INTENT_ROWS='| V1 | S1.1 | code | - | - | Run npm. | ok | script | pr | npm test |\n```code``` word\n| V2 | S1.1 | code | - | - | Run the close script. | It exits 0. | script | close | script: check-close |'
intent_scenario realhide REAL_GABO_PLAN=1 >/dev/null
check "I0048V14: a close row after a line that looks like a fence is never skipped (real gabo)" grep -q "^STATUS $HEAD_SHA reviewer/tests failure" "$work/realhide/calls.log"

origin v14timeout O_INTENT=0048-close-fixture O_CLOSE_SLEEP=1
SCENARIO_INTENT_PLAN="$(intent_rows '[{"id":"V1","when":"close","kind":"script","check":"check-close","new":false,"status":"runs","runs":"profile docs","timeout":1}]')" intent_scenario v14timeout >/dev/null
check "I0048V14 B1: a close script runs with the timeout of its own entry" grep -qF "timed out after 1s" "$work/v14timeout/posted_7.md"

origin v14prfail O_INTENT=0048-close-fixture
SCENARIO_INTENT_PLAN="$(intent_rows '[{"id":"V2","when":"pr","kind":"command","check":"npm test","new":false,"status":"not configured"},{"id":"V1","when":"close","kind":"script","check":"check-close","new":false,"status":"runs","runs":"review.checks"}]')" INTENT_PLAN_EXIT=1 intent_scenario v14prfail >/dev/null
check "I0048V14 M2: exit 1 with no problem and no failing close row is no failure (stub)" grep -q "^STATUS $HEAD_SHA reviewer/tests success" "$work/v14prfail/calls.log"

finish
