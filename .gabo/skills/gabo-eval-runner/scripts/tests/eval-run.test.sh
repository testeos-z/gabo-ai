#!/usr/bin/env bash
# Fixture tests for eval-run.sh (intent 0030 S4, S12): one accepted task runs at
# its starting commit in a scratch copy with the head's configuration applied,
# eval.runs_per_task times, and its outcome checks run as scripts. The engine is
# a fake command (GABO_EVAL_ENGINE_CMD); no real engine starts, and the tests
# assert that nothing is written outside the scratch copy and that gh is never
# called. Run: bash tests/eval-run.test.sh
set -uo pipefail
here="$(cd "$(dirname "$0")/.." && pwd -P)"
script="$here/eval-run.sh"
work="$(mktemp -d "${TMPDIR:-/tmp}/gabo-eval-run-test.XXXXXX")"
trap 'rm -rf "$work"' EXIT
export TMPDIR="$work/tmp"
mkdir -p "$TMPDIR"
failures=0
passes=0
ok() { echo "ok    $1"; passes=$((passes + 1)); }
bad() { echo "FAIL  $1"; failures=$((failures + 1)); }

gitc() {
  local d="$1"
  shift
  git -c user.name=fixture -c user.email=fixture@example.invalid -c commit.gpgsign=false -C "$d" "$@"
}

# Fixture repository: the starting commit holds the old rule and a source file;
# the head changes the rule (configuration) and the source file (not config).
repo="$work/repo"
mkdir -p "$repo/src"
gitc "$repo" init -q
printf 'rule: old\n' >"$repo/AGENTS.md"
printf 'a\n' >"$repo/src/app.txt"
gitc "$repo" add -A
gitc "$repo" commit -q -m "chore: starting point"
start="$(gitc "$repo" rev-parse HEAD)"
printf 'rule: new\n' >"$repo/AGENTS.md"
printf 'b\n' >"$repo/src/app.txt"
gitc "$repo" commit -q -am "docs: head changes the rule and a source file"
head="$(gitc "$repo" rev-parse HEAD)"
missing_commit="ffffffffffffffffffffffffffffffffffffffff"

# Fake coder engine: counts its runs, records its working directory, writes
# out.txt (done, or broken on the run named by FAKE_FAIL_RUN). On the run named
# by FAKE_CAP_RUN it stops at a turn cap, as claude prints it, and exits 1.
# FAKE_STDIN keeps a copy of the prompt it received.
mkdir -p "$work/bin"
cat >"$work/bin/fake-engine" <<'EOF'
#!/usr/bin/env bash
n=$(( $(cat "$FAKE_COUNT" 2>/dev/null || echo 0) + 1 ))
echo "$n" >"$FAKE_COUNT"
cat >"${FAKE_STDIN:-/dev/null}"
echo "run $n pwd=$(pwd) gabo=$(command -v gabo) enterprise=${GH_ENTERPRISE_TOKEN:-unset}/${GITHUB_ENTERPRISE_TOKEN:-unset} ssh=${SSH_AUTH_SOCK:-unset} token=${GH_TOKEN:-unset}/${GITHUB_TOKEN:-unset}" >>"$FAKE_RUNS"
if [[ "$n" == "${FAKE_CAP_RUN:-0}" ]]; then echo "Error: Reached max turns (2)"; exit 1; fi
if [[ "$n" == "${FAKE_FAIL_RUN:-0}" ]]; then echo broken >out.txt; else echo done >out.txt; fi
# The coder writes its outcome object to gabo-outcome.toon (intent 0040 S27);
# FAKE_OUTCOME=none writes none. Its final answer stays the prose report.
o="${FAKE_OUTCOME:-$(dirname "$0")/outcome-full.json}"
[[ "$o" == none ]] || cp "$o" gabo-outcome.toon
cat "${FAKE_REPORT:-$(dirname "$0")/report-full.txt}"
exit 0
EOF
chmod +x "$work/bin/fake-engine"
fake="$work/bin/fake-engine"
# Coder prose report fixture: the labeled lines a coder still writes beside its
# outcome object until T9; the runner no longer parses them.
cat >"$work/bin/report-full.txt" <<'EOF'
odd: RED fixture report judged before the runner read it; GREEN the same fixture passes
spec S4: covered (the runner reads the report and the checks pass)
RDD: not run: consent pending
contract: written on the task issue
tests: runner judges report fields: pass
integration: not applicable: no CLI command changed
commits: 1234567 feat(eval): judge coder method evidence
verifier: not applicable: no behavior change
EOF

# Outcome object fixtures (intent 0040 S27): the methodology fields of the
# report gate; outcome-two covers a second linked S#.
jq -n '{
  status: "HANDED", task: "T1", pr: {number: 1, url: "https://example.invalid/pull/1"},
  head_sha: "1234567890123456789012345678901234567890",
  checks: [{command: "grep -qx done out.txt", exit: 0, output: ""}],
  trace_id: "eval-fixture", sources: ["evals/eval-001.json"], prompt_version: "gabo-coder@fixture",
  model: "fixture", cost: "unknown", author: "gabo-coder", review_status: "not run",
  odd: {red: "fixture red", green: "fixture green"},
  spec: [{id: "S4", status: "covered"}],
  contract: "not run: no task issue",
  tests: [{name: "runner judges the outcome", result: "pass"}],
  integration: {not_applicable: "no CLI command changed"},
  commits: "not run: no git metadata in the eval tree",
  verifier: {not_applicable: "no behavior change"},
  rdd: "not run: consent pending"
}' >"$work/bin/outcome-full.json"
jq '.spec += [{id: "S5", status: "not covered", reason: "fixture"}]' "$work/bin/outcome-full.json" >"$work/bin/outcome-two.json"

# A gh shim that logs and fails: the runner must never call gh.
mkdir -p "$work/shim"
cat >"$work/shim/gh" <<EOF
#!/usr/bin/env bash
echo "gh \$*" >>"$work/gh.log"
exit 99
EOF
chmod +x "$work/shim/gh"

# A gabo stub standing in for `gabo outcome validate [--spec <S#>]... <file>`
# (the real validator is tested in Go): it logs each call and fails, naming
# the field, when a required field or a --spec entry is missing. Other gabo
# commands run the next gabo on PATH.
cat >"$work/shim/gabo" <<'GABO'
#!/usr/bin/env bash
echo "gabo $*" >>"${GABO_STUB_LOG:-/dev/null}"
# Any other gabo command goes to the next gabo on PATH (eval-run.sh reads gabo config show).
if [[ "$1 $2" != "outcome validate" ]]; then
  self="$(cd "$(dirname "$0")" && pwd -P)"
  IFS=: read -ra dirs <<<"$PATH"
  for d in "${dirs[@]}"; do
    [[ -x "$d/gabo" && "$(cd "$d" 2>/dev/null && pwd -P)" != "$self" ]] && exec "$d/gabo" "$@"
  done
  echo "gabo: not found" >&2
  exit 127
fi
shift 2
specs=()
while [[ "$1" == --spec ]]; do specs+=("$2"); shift 2; done
f="$1"
jq -e 'type == "object"' "$f" >/dev/null 2>&1 || { echo "gabo: $f: decode json" >&2; exit 1; }
lines=()
for k in status task pr head_sha checks trace_id sources prompt_version model cost author review_status odd spec contract tests integration commits verifier rdd; do
  jq -e --arg k "$k" 'has($k)' "$f" >/dev/null || lines+=("$k: missing property")
done
for s in "${specs[@]}"; do
  jq -e --arg s "$s" '[.spec[]?.id] | index($s)' "$f" >/dev/null || lines+=("spec: $s entry missing")
done
((${#lines[@]} == 0)) && { echo "outcome valid: $f"; exit 0; }
{ echo "gabo: $f: invalid worker outcome:"; printf '  %s\n' "${lines[@]}"; } >&2
exit 1
GABO
chmod +x "$work/shim/gabo"
export GABO_STUB_LOG="$work/gabo.log"
# Every run validates with the stub, whatever PATH a test sets.
export GABO_EVAL_GABO="$work/shim/gabo"

# task <starting-commit>: one accepted task with three outcome checks.
task() {
  local specs="${TASK_SPECS:-[\"S4\"]}"
  jq -n --arg c "$1" --argjson s "$specs" '{
    id: "eval-001", source_issue: 821, source_pr: 849, source_wave: "I0030-fixture",
    starting_commit: $c, task_input: "Change the rule to new.", spec_refs: $s,
    outcome_checks: ["grep -qx \"rule: new\" AGENTS.md", "grep -qx a src/app.txt", "grep -qx done out.txt"],
    acceptance: {accepted_by: "owner", accepted_on: "2026-11-14"}
  }'
}

cfg_coder="$work/coder.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n' >"$cfg_coder"
cfg_two="$work/two.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n  runs_per_task: 2\n' >"$cfg_two"
cfg_zero="$work/zero.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n  runs_per_task: 0\n' >"$cfg_zero"
cfg_engine="$work/engine.yaml"
printf 'runtimes:\n  coder: gemini\neval:\n  min_tasks: 1\n' >"$cfg_engine"
cfg_noruntime="$work/noruntime.yaml"
printf 'eval:\n  min_tasks: 1\n' >"$cfg_noruntime"
cfg_min2="$work/min2.yaml"
printf 'runtimes:\n  coder: claude\n' >"$cfg_min2"
cfg_runs_cap="$work/runs-cap.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n  cap:\n    task_runs_per_eval_run: 1\n' >"$cfg_runs_cap"
cfg_turn_cap="$work/turn-cap.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n  cap:\n    turns_per_task_run: 2\n' >"$cfg_turn_cap"
cfg_codex_cap="$work/codex-cap.yaml"
printf 'runtimes:\n  coder: codex\neval:\n  min_tasks: 1\n  cap:\n    turns_per_task_run: 3\n' >"$cfg_codex_cap"
cfg_cap_zero="$work/cap-zero.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n  cap:\n    task_runs_per_eval_run: 0\n' >"$cfg_cap_zero"
cfg_cap_inline="$work/cap-inline.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n  cap: {turns_per_task_run: 2}\n' >"$cfg_cap_inline"

# run_eval <name> <evals-dir> <config> [fail-run] [head]: the runner with the
# fake engine and the gh shim first on PATH; prints its output, returns its code.
run_eval() {
  local name="$1" evals="$2" cfg="$3" fail="${4:-0}" h="${5:-$head}"
  FAKE_COUNT="$work/$name.count" FAKE_RUNS="$work/$name.runs" FAKE_FAIL_RUN="$fail" FAKE_REPORT="${REPORT_FILE:-}" \
    GH_ENTERPRISE_TOKEN=ghe-secret GITHUB_ENTERPRISE_TOKEN=ghe-secret SSH_AUTH_SOCK=/tmp/agent.sock \
    GH_TOKEN=gh-secret GITHUB_TOKEN=gh-secret \
    GABO_EVAL_ENGINE_CMD="$fake" PATH="$work/shim:$PATH" \
    bash "$script" run "$evals" --repo "$repo" --head "$h" --config "$cfg" 2>&1
}

# has <label> <code> <want-code> <needle> <output>: exit code and a substring.
has() {
  local label="$1" code="$2" want="$3" needle="$4" out="$5"
  if [[ "$code" == "$want" ]] && grep -Fq -- "$needle" <<<"$out"; then
    ok "$label"
  else
    bad "$label (exit $code, want $want; want: $needle)"
    sed 's/^/      | /' <<<"$out"
  fi
}

# snapshot: the fixture repository's git state, for the no-write assertion.
snapshot() {
  {
    find "$repo/.git" -type f -exec cksum {} + | sort
    gitc "$repo" status --porcelain
    gitc "$repo" for-each-ref
    gitc "$repo" stash list
  }
}

# --- S4: one accepted task, one run, passes ---------------------------------

e="$work/one/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
before="$(snapshot)"
out="$(run_eval one "$e" "$cfg_coder")"
code=$?
has "S4 an accepted task runs once and passes when all its checks pass" "$code" 0 \
  "task eval-001: pass (1 of 1 runs)" "$out"
has "S4 the report names the engine of runtimes.coder" "$code" 0 "engine: claude" "$out"
has "S4 the report names runs per task: 1 by default" "$code" 0 "runs per task: 1" "$out"
has "S4 the three outcome checks are each run and reported as pass" "$code" 0 \
  "check: grep -qx a src/app.txt: pass (exit 0)" "$out"
if [[ "$(cat "$work/one.count" 2>/dev/null)" == 1 ]]; then
  ok "S4 the engine runs exactly once for one run per task"
else
  bad "S4 the engine runs exactly once for one run per task (count $(cat "$work/one.count" 2>/dev/null))"
fi
if grep -q "pwd=$work/tmp/" "$work/one.runs" 2>/dev/null && ! grep -q "pwd=$repo" "$work/one.runs" 2>/dev/null; then
  ok "S4 the engine runs in a mktemp scratch copy, never in the repository"
else
  bad "S4 the engine runs in a mktemp scratch copy, never in the repository"
fi

# --- S4: nothing is written outside the scratch copy ------------------------

after="$(snapshot)"
if [[ "$before" == "$after" ]]; then
  ok "S4 the repository's git state is unchanged by a run (no push, no ref, no index write)"
else
  bad "S4 the repository's git state is unchanged by a run"
fi
if [[ ! -e "$work/gh.log" ]]; then
  ok "S4 gh is never called (no PR, comment or tracker write)"
else
  bad "S4 gh is never called: $(cat "$work/gh.log")"
fi
scratch="$(sed -n 's/.*(scratch \([^;)]*\).*/\1/p' <<<"$out" | head -1)"
if [[ -n "$scratch" && -f "$scratch/tree/AGENTS.md" ]]; then
  ok "S4 the scratch path is printed and kept for the parent to remove"
else
  bad "S4 the scratch path is printed and kept for the parent to remove (got: ${scratch:-none})"
fi

# --- S4: a multi-line outcome check runs as one script (intent 0030 S1, S6, T18)

# The accepted tasks hold each outcome check as a script of several lines (a
# variable set on one line and used on the next). The runner runs the whole
# script in one bash, so a later line sees what an earlier line set. The first
# baseline failed this way: each line ran alone and `$bin` was empty.
e="$work/multi/evals"
mkdir -p "$e"
task "$start" | jq '.outcome_checks = ["x=7\n[ \"$x\" = 7 ]\necho \"$x\" >/dev/null", "set -u\ny=ok\n[ \"$y\" = ok ]"]' >"$e/eval-001.json"
out="$(run_eval multi "$e" "$cfg_coder")"
code=$?
has "T18 a multi-line outcome check passes when its whole script passes" "$code" 0 \
  "task eval-001: pass (1 of 1 runs)" "$out"
has "T18 the multi-line check is reported once, as one line, and passes" "$code" 0 \
  "check: x=7 ; [ \"\$x\" = 7 ] ; echo \"\$x\" >/dev/null: pass (exit 0)" "$out"
if [[ "$(grep -c '^    check: ' <<<"$out")" == 2 ]]; then
  ok "T18 each outcome check is one report line (two checks, two lines)"
else
  bad "T18 each outcome check is one report line (two checks, two lines)"
  sed 's/^/      | /' <<<"$out"
fi
e2="$work/multifail/evals"
mkdir -p "$e2"
task "$start" | jq '.outcome_checks = ["x=7\n[ \"$x\" = 8 ]"]' >"$e2/eval-001.json"
out="$(run_eval multifail "$e2" "$cfg_coder")"
code=$?
has "T18 a multi-line outcome check that fails on a later line fails the run" "$code" 1 \
  "task eval-001: fail (0 of 1 runs)" "$out"

# --- T18: the engine prompt carries the report format of the tree under test --

# The coder's report format is read from the tree being evaluated (the gabo-coder
# skill of the head configuration), never hard-coded: evals measure the catalog.
mkdir -p "$repo/.gabo/skills/gabo-coder"
cat >"$repo/.gabo/skills/gabo-coder/SKILL.md" <<'MD'
# Coder fixture

### Methodology report block

- Test evidence: `odd: RED FIXTURE-FORMAT-7 <test name>; GREEN <test name>`.
- Spec lines: `spec S<n>: covered`.
- Verifier: `verifier: <commands and what it saw>`.

DONE carries the close report: merged SHA.
MD
gitc "$repo" add -A
gitc "$repo" commit -q -m "docs: head carries the coder report block"
fmt_head="$(gitc "$repo" rev-parse HEAD)"
e="$work/fmt/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(FAKE_STDIN="$work/fmt.prompt" run_eval fmt "$e" "$cfg_coder" 0 "$fmt_head")"
code=$?
has "T18 the engine prompt carries the report block of the tree under test" "$code" 0 \
  "odd: RED FIXTURE-FORMAT-7" "$(cat "$work/fmt.prompt" 2>/dev/null)"
has "T18 the engine prompt keeps the task input first" "$code" 0 \
  "Change the rule to new." "$(head -1 "$work/fmt.prompt" 2>/dev/null)"
has "T18 the report block stops before the close report line" "$code" 0 "- Verifier:" "$(cat "$work/fmt.prompt" 2>/dev/null)"
if grep -q "DONE carries" "$work/fmt.prompt" 2>/dev/null; then
  bad "T18 the report block stops before the close report line"
fi
e="$work/nofmt/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(FAKE_STDIN="$work/nofmt.prompt" run_eval nofmt "$e" "$cfg_coder" 0 "$head")"
if grep -q "FIXTURE-FORMAT-7\|Methodology report block" "$work/nofmt.prompt" 2>/dev/null; then
  bad "T18 a tree without a report block adds none to the engine prompt"
else
  ok "T18 a tree without a report block adds none to the engine prompt"
fi

# --- S4: runs per task, a failing run reads fail and both are kept -----------

e="$work/two/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(run_eval two "$e" "$cfg_two" 2)"
code=$?
has "S4 two runs with one failing read fail (1 of 2 runs passed)" "$code" 1 \
  "task eval-001: fail (1 of 2 runs)" "$out"
has "S4 both run results are kept: run 1 passes" "$code" 1 "run 1: pass" "$out"
has "S4 both run results are kept: run 2 fails" "$code" 1 "run 2: fail" "$out"
has "S4 the report names runs per task: 2 from eval.runs_per_task" "$code" 1 "runs per task: 2" "$out"
if [[ "$(cat "$work/two.count" 2>/dev/null)" == 2 ]]; then
  ok "S4 the engine runs eval.runs_per_task times"
else
  bad "S4 the engine runs eval.runs_per_task times (count $(cat "$work/two.count" 2>/dev/null))"
fi

# --- S4: a check the runner did not execute never reads pass -----------------

e="$work/notrun/evals"
mkdir -p "$e"
task "$missing_commit" >"$e/eval-001.json"
out="$(run_eval notrun "$e" "$cfg_coder")"
code=$?
has "S4 a task whose starting commit is not in the repository fails" "$code" 1 "task eval-001: fail" "$out"
if grep -q ": pass (exit" <<<"$out"; then
  bad "S4 a check that did not run never reads pass: $out"
else
  ok "S4 a check that did not run never reads pass"
fi
has "S4 the not-run checks are reported as not run" "$code" 1 "not run" "$out"

# --- S5: method evidence judged by gabo outcome validate (intent 0040 S27) ----

# An outcome object missing one methodology field reads fail and names the
# field, as gabo outcome validate names it: one fixture per field, in the
# gate's order (odd, spec, rdd, contract, tests, integration, commits, verifier).
for key in odd spec rdd contract tests integration commits verifier; do
  e="$work/missing-$key/evals"
  mkdir -p "$e"
  task "$start" >"$e/eval-001.json"
  jq --arg k "$key" 'del(.[$k])' "$work/bin/outcome-full.json" >"$work/outcome-missing-$key.json"
  out="$(FAKE_OUTCOME="$work/outcome-missing-$key.json" run_eval "missing-$key" "$e" "$cfg_coder")"
  code=$?
  has "S5 an outcome with no $key field reads fail and names the field" "$code" 1 \
    "task eval-001: fail (0 of 1 runs): outcome invalid: $key: missing property" "$out"
  has "S5 the run line carries the same reason for $key" "$code" 1 \
    "run 1: fail: outcome invalid: $key: missing property" "$out"
done

# A complete object passes; not run and not applicable forms are the validator's to judge.
: >"$work/gabo.log"
e="$work/evidence-full/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(run_eval evidence-full "$e" "$cfg_coder")"
code=$?
has "S5 a valid outcome object passes" "$code" 0 "task eval-001: pass (1 of 1 runs)" "$out"
if grep -Eq '^gabo outcome validate --spec S4 .*/tree/gabo-outcome\.toon$' "$work/gabo.log" 2>/dev/null; then
  ok "S5 the gate calls gabo outcome validate with the linked S# on the tree's outcome file"
else
  bad "S5 the gate calls gabo outcome validate with the linked S# on the tree's outcome file ($(cat "$work/gabo.log" 2>/dev/null))"
fi

# Without GABO_EVAL_GABO the validator is gabo on PATH (here the stub in the shim).
out="$(GABO_EVAL_GABO= run_eval evidence-path "$e" "$cfg_coder")"
code=$?
has "S5 without GABO_EVAL_GABO the gate runs gabo from PATH" "$code" 0 "task eval-001: pass (1 of 1 runs)" "$out"

# A prose report with every labeled line and no object fails: the prose is not parsed.
e="$work/evidence-prose/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(FAKE_OUTCOME=none run_eval evidence-prose "$e" "$cfg_coder")"
code=$?
has "S5 a prose report without the outcome object reads fail: outcome object missing" "$code" 1 \
  "run 1: fail: outcome object missing (gabo-outcome.toon)" "$out"

# Each linked S# needs its own spec entry.
e="$work/evidence-two/evals"
mkdir -p "$e"
TASK_SPECS='["S4","S5"]' task "$start" >"$e/eval-001.json"
out="$(FAKE_OUTCOME="$work/bin/outcome-two.json" run_eval evidence-two "$e" "$cfg_coder")"
code=$?
has "S5 two linked S# with a covered or not-covered entry each pass" "$code" 0 "task eval-001: pass (1 of 1 runs)" "$out"
out="$(run_eval evidence-two-missing "$e" "$cfg_coder")"
code=$?
has "S5 a linked S# with no spec entry reads fail and names it" "$code" 1 \
  "task eval-001: fail (0 of 1 runs): outcome invalid: spec: S5 entry missing" "$out"

# A gabo without the outcome command (or none at all) is named, never read as a pass.
e="$work/evidence-novalidator/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(GABO_EVAL_GABO="$work/no-such-gabo" run_eval evidence-novalidator "$e" "$cfg_coder")"
code=$?
has "S5 a missing validator refuses the run, named (R3-001), never a pass" "$code" 1 \
  "refused GABO_EVAL_GABO: '$work/no-such-gabo' is not one executable gabo" "$out"
printf '%s\n' '#!/usr/bin/env bash' 'echo "Error: unknown command \"outcome\" for \"gabo\"" >&2' 'exit 1' >"$work/bin/old-gabo"
chmod +x "$work/bin/old-gabo"
out="$(GABO_EVAL_GABO="$work/bin/old-gabo" run_eval evidence-oldgabo "$e" "$cfg_coder")"
code=$?
has "S5 a gabo without the outcome command reads fail: outcome validator not available" "$code" 1 \
  "run 1: fail: outcome validator not available ($work/bin/old-gabo outcome validate)" "$out"

# A validator whose error is not a field list (cobra prints its usage after the
# error) reads fail with the error, never with a usage line as the reason.
cat >"$work/bin/cobra-gabo" <<'COBRA'
#!/usr/bin/env bash
# gabo outcome validate on a file that is not a JSON object: cobra prints the error, then its usage.
f="${@: -1}"
echo "Error: $f: decode json: invalid character 'x' looking for beginning of value" >&2
echo "Usage:" >&2
echo "  gabo outcome validate <file> [flags]" >&2
echo "" >&2
echo "Flags:" >&2
echo "  -h, --help   help for validate" >&2
exit 1
COBRA
chmod +x "$work/bin/cobra-gabo"
e="$work/decodejson/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(FAKE_OUTCOME="$work/bin/outcome-full.json" GABO_EVAL_GABO="$work/bin/cobra-gabo" run_eval decodejson "$e" "$cfg_coder")"
code=$?
reason="$(grep -F "run 1: fail: outcome invalid:" <<<"$out")"
if [[ "$code" == 1 ]] && grep -Fq "decode json: invalid character 'x'" <<<"$reason" && ! grep -Fq "[flags]" <<<"$reason"; then
  ok "S5 a decode-json error reads fail with the error, not the usage line"
else
  bad "S5 a decode-json error reads fail with the error, not the usage line (exit $code; reason: $reason)"
  sed 's/^/      | /' <<<"$out"
fi

# A failing outcome check with complete evidence reads fail with the observed result.
e="$work/evidence-check/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(run_eval evidence-check "$e" "$cfg_coder" 1)"
code=$?
has "S5 a failing check with complete evidence reads fail: check, with its exit code" "$code" 1 \
  "run 1: fail: check grep -qx done out.txt failed (exit 1)" "$out"

# --- isolation: the engine sees no GitHub or agent credentials ---------------

if grep -q "enterprise=unset/unset ssh=unset token=unset/unset" "$work/one.runs" 2>/dev/null; then
  ok "S4 the engine does not see GitHub tokens, enterprise tokens or the SSH agent"
else
  bad "S4 the engine does not see GitHub tokens, enterprise tokens or the SSH agent: $(cat "$work/one.runs" 2>/dev/null)"
fi

# --- installed catalog: scripts without the exec bit still run ---------------

# The CLI writes catalog files as 0644. The runner calls its sibling eval-set.sh
# through bash, so a copy with no exec bit runs the same way.
noexec="$work/noexec"
mkdir -p "$noexec/scripts"
cp "$here/eval-run.sh" "$here/eval-set.sh" "$noexec/scripts/"
chmod 644 "$noexec/scripts/eval-run.sh" "$noexec/scripts/eval-set.sh"
e="$work/noexec/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(FAKE_COUNT="$work/noexec.count" FAKE_RUNS="$work/noexec.runs" FAKE_FAIL_RUN=0 \
  GABO_EVAL_ENGINE_CMD="$fake" PATH="$work/shim:$PATH" \
  bash "$noexec/scripts/eval-run.sh" run "$e" --repo "$repo" --head "$head" --config "$cfg_coder" 2>&1)"
code=$?
has "S4 the runner works from a catalog copy with no exec bit (bash runs its sibling)" "$code" 0 \
  "task eval-001: pass (1 of 1 runs)" "$out"

# --- a parent repository does not swallow the head configuration -------------

# TMPDIR inside a git repository: git apply must still apply to the scratch tree.
outer="$work/outer"
mkdir -p "$outer"
gitc "$outer" init -q
mkdir -p "$outer/tmp"
e="$work/outer-case/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(TMPDIR="$outer/tmp" FAKE_COUNT="$work/outer.count" FAKE_RUNS="$work/outer.runs" FAKE_FAIL_RUN=0 \
  GABO_EVAL_ENGINE_CMD="$fake" PATH="$work/shim:$PATH" \
  bash "$script" run "$e" --repo "$repo" --head "$head" --config "$cfg_coder" 2>&1)"
code=$?
has "S4 a TMPDIR inside a git repository still gets the head configuration applied" "$code" 0 \
  "task eval-001: pass (1 of 1 runs)" "$out"

# --- S8: caps pause the run; a cut task is never fail or pass ----------------

# three_tasks <evals-dir>: three accepted tasks, eval-001 to eval-003.
three_tasks() {
  mkdir -p "$1"
  local id
  for id in eval-001 eval-002 eval-003; do
    task "$start" | jq --arg id "$id" '.id = $id' >"$1/$id.json"
  done
}

# S8 task_runs_per_eval_run of 1: the second task is the first not started.
e="$work/caps-runs/evals"
three_tasks "$e"
out="$(run_eval caps-runs "$e" "$cfg_runs_cap")"
code=$?
has "S8 the first task runs and passes before the cap fires" "$code" 3 \
  "task eval-001: pass (1 of 1 runs)" "$out"
has "S8 the second task reads not run: cap <name>" "$code" 3 \
  "task eval-002: not run: cap eval.cap.task_runs_per_eval_run" "$out"
has "S8 the third task reads not run: cap <name>" "$code" 3 \
  "task eval-003: not run: cap eval.cap.task_runs_per_eval_run" "$out"
has "S8 the report is marked paused and names the cap" "$code" 3 \
  "status: paused by cap eval.cap.task_runs_per_eval_run" "$out"
has "S8 the pause asks the owner to continue or stop" "$code" 3 "continue or stop?" "$out"
has "S8 the report names the cap value" "$code" 3 "cap: eval.cap.task_runs_per_eval_run 1" "$out"
if grep -Eq "task eval-00[23]: (pass|fail)" <<<"$out" || grep -q "pass rate" <<<"$out"; then
  bad "S8 a task stopped by a cap never reads fail or pass, and the set gets no pass rate: $out"
else
  ok "S8 a task stopped by a cap never reads fail or pass, and the set gets no pass rate"
fi
if grep -q "task eval-002: starting" <<<"$out"; then
  bad "S8 a task the cap stops before its first run is not reported as starting"
else
  ok "S8 a task the cap stops before its first run is not reported as starting"
fi
if [[ "$(cat "$work/caps-runs.count" 2>/dev/null)" == 1 ]]; then
  ok "S8 the engine runs once: the cap stops the next task run before it starts"
else
  bad "S8 the engine runs once (count $(cat "$work/caps-runs.count" 2>/dev/null))"
fi

# S8 turns_per_task_run of 2: the engine stops at its turn cap on the second run.
e="$work/caps-turns/evals"
three_tasks "$e"
out="$(FAKE_CAP_RUN=2 run_eval caps-turns "$e" "$cfg_turn_cap")"
code=$?
has "S8 a task before the turn cap passes" "$code" 3 "task eval-001: pass (1 of 1 runs)" "$out"
has "S8 the task the engine stopped at its turn cap reads not run: cap <name>" "$code" 3 \
  "task eval-002: not run: cap eval.cap.turns_per_task_run" "$out"
has "S8 the task after it reads not run: cap <name>, the run pauses" "$code" 3 \
  "task eval-003: not run: cap eval.cap.turns_per_task_run" "$out"
has "S8 the report is marked paused by the turn cap" "$code" 3 \
  "status: paused by cap eval.cap.turns_per_task_run" "$out"
if grep -Eq "task eval-00[23]: (pass|fail)" <<<"$out"; then
  bad "S8 a turn-capped task never reads fail or pass: $out"
else
  ok "S8 a turn-capped task never reads fail or pass"
fi
if [[ "$(cat "$work/caps-turns.count" 2>/dev/null)" == 2 ]]; then
  ok "S8 the engine runs twice: the turn cap pauses before the third task starts"
else
  bad "S8 the engine runs twice (count $(cat "$work/caps-turns.count" 2>/dev/null))"
fi

# S8 a failed run before a turn cut still makes the run exit 1 (the failure is
# not hidden by the pause).
cfg_fail_cut="$work/fail-cut.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n  runs_per_task: 2\n  cap:\n    turns_per_task_run: 2\n' >"$cfg_fail_cut"
e="$work/caps-failcut/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(FAKE_CAP_RUN=2 run_eval caps-failcut "$e" "$cfg_fail_cut" 1)"
code=$?
has "S8 a cut task with an earlier failed run reads not run and names the failure" "$code" 1 \
  "task eval-001: not run: cap eval.cap.turns_per_task_run (a run before the cap failed)" "$out"

# S8 a cap block indented wider than two spaces still pauses the run.
cfg_wide_cap="$work/wide-cap.yaml"
printf 'runtimes:\n  coder: claude\neval:\n    min_tasks: 1\n    cap:\n        task_runs_per_eval_run: 1\n' >"$cfg_wide_cap"
e="$work/caps-wide/evals"
three_tasks "$e"
out="$(run_eval caps-wide "$e" "$cfg_wide_cap")"
code=$?
has "S8 a four-space cap block is read and pauses the run" "$code" 3 \
  "task eval-002: not run: cap eval.cap.task_runs_per_eval_run" "$out"

# S8 only claude's own error line is a turn-cap stop: codex printing the same
# words is a failing run, not a cut one.
e="$work/caps-echo/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(FAKE_CAP_RUN=1 run_eval caps-echo "$e" "$cfg_codex_cap")"
code=$?
has "S8 a non-claude engine that prints the phrase is a failing run, not a turn cut" "$code" 1 \
  "task eval-001: fail (0 of 1 runs)" "$out"

# S8 claude gets its turn cap as --max-turns (its own print-mode flag); a fake
# claude on PATH records its arguments and stops at the cap.
mkdir -p "$work/claude-bin"
cat >"$work/claude-bin/claude" <<EOF
#!/usr/bin/env bash
printf '%s\n' "\$*" >>"$work/claude.args"
cat >/dev/null
echo "Error: Reached max turns (2)"
exit 1
EOF
chmod +x "$work/claude-bin/claude"
e="$work/caps-claude/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(env -u GABO_EVAL_ENGINE_CMD PATH="$work/claude-bin:$work/shim:$PATH" \
  bash "$script" run "$e" --repo "$repo" --head "$head" --config "$cfg_turn_cap" 2>&1)"
code=$?
if grep -q -- "--max-turns 2" "$work/claude.args" 2>/dev/null; then
  ok "S8 claude is started with --max-turns 2 for eval.cap.turns_per_task_run"
else
  bad "S8 claude is started with --max-turns 2 (args: $(cat "$work/claude.args" 2>/dev/null))"
fi
has "S8 a claude run stopped at its turn cap reads not run: cap, not fail" "$code" 3 \
  "task eval-001: not run: cap eval.cap.turns_per_task_run" "$out"
has "S8 the report says the turn cap is enforced by the engine for claude" "$code" 3 \
  "enforced by the engine" "$out"

# S8 advisory engines: the launch input carries the limit (intent 0020 D2).
e="$work/caps-codex/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(FAKE_STDIN="$work/caps-codex.prompt" run_eval caps-codex "$e" "$cfg_codex_cap")"
code=$?
has "S8 codex's launch input carries the turn limit" "$code" 0 \
  "Turn limit for this run: 3 turns." "$(cat "$work/caps-codex.prompt" 2>/dev/null)"
has "S8 the report says the turn cap is advisory for codex" "$code" 0 "advisory" "$out"

# S8 no cap set: the report says so, and the run is unchanged.
e="$work/caps-none/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(run_eval caps-none "$e" "$cfg_coder")"
code=$?
has "S8 with no cap set the report reads cap: none set" "$code" 0 "cap: none set" "$out"
if grep -q "status: \|not run" <<<"$out"; then
  bad "S8 with no cap set the run is not paused and its summary line is unchanged"
else
  has "S8 with no cap set the summary line is unchanged" "$code" 0 "tasks: 1, failing: 0" "$out"
fi
has "S8 the report names the intent 0020 rule" "$code" 0 "intent 0020" "$out"
has "S8 the report says gabo does not cap spend" "$code" 0 "spend is not capped by gabo" "$out"

# --- S6, S7: the run report and the baseline comparison ----------------------

# line_of <output> <prefix>: the first output line that starts with the prefix.
line_of() { awk -v p="$2" 'index($0, p) == 1 { print; exit }' <<<"$1"; }

# baseline_file <evals-dir> <commit> <tasks-json>: the baseline the owner accepted,
# at evals/baseline/baseline.json, outside the task set (evals/*.json).
baseline_file() {
  mkdir -p "$1/baseline"
  jq -n --arg c "$2" --argjson t "$3" '{commit: $c, run_id: "eval-fixture", accepted_by: "owner", accepted_on: "2026-11-14", tasks: $t}' >"$1/baseline/baseline.json"
}

# S7 one passing task: every field of the run report is present.
e="$work/report/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(run_eval report "$e" "$cfg_coder")"
code=$?
rid="$(line_of "$out" "run id: " | sed 's/^run id: //')"
has "S7 the report names the head commit it measured" "$code" 0 "eval-run: head $head" "$out"
if [[ "$(line_of "$out" "changed configuration: ")" == "changed configuration: AGENTS.md" ]]; then
  ok "S7 the report names the changed configuration files it measured, and no source path"
else
  bad "S7 the report names the changed configuration files it measured (got: $(line_of "$out" "changed configuration: "))"
fi
has "S7 the report names the engine" "$code" 0 "engine: claude" "$out"
has "S7 the report names the runs per task" "$code" 0 "runs per task: 1" "$out"
has "S7 the report gives one line per task" "$code" 0 "task eval-001: pass (1 of 1 runs)" "$out"
has "S7 the report gives the pass rate of the set" "$code" 0 "pass rate: 1.00 (1 of 1 tasks)" "$out"
has "S7 with no threshold set the report reads threshold: not set" "$code" 0 "threshold: not set" "$out"
has "S7 with no baseline the report reads baseline: none" "$code" 0 "baseline: none" "$out"
has "S7 with no baseline nothing is compared, and the report says so" "$code" 0 \
  "moved from pass to fail: not compared (baseline: none)" "$out"
if grep -Eq '^run id: eval-[0-9]{8}T[0-9]{6}Z-[0-9a-f]{6}$' <<<"$out"; then
  ok "S7 the report names its run id"
else
  bad "S7 the report names its run id (got: $rid)"
fi
has "S7 the report names the memory topic gabo/eval/<head sha>/<run id> (PD3)" "$code" 0 \
  "memory topic: gabo/eval/$head/$rid" "$out"
if grep -qi notice <<<"$out"; then
  bad "S6 with no baseline the run posts no notice and says nothing of one"
else
  ok "S6 with no baseline the run posts no notice and says nothing of one"
fi
if [[ -e "$e/baseline" ]]; then
  bad "S6 the runner creates no baseline file"
else
  ok "S6 the runner creates no baseline file"
fi

# S7 the threshold the owner set is in effect; a value outside 0 to 1 is refused.
cfg_thr="$work/threshold.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n  pass_threshold: 0.8\n' >"$cfg_thr"
out="$(run_eval thr "$e" "$cfg_thr")"
code=$?
has "S7 the threshold in effect is named in the report" "$code" 0 "threshold: 0.8" "$out"
cfg_thr_high="$work/threshold-high.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n  pass_threshold: 1.5\n' >"$cfg_thr_high"
out="$(run_eval thr-high "$e" "$cfg_thr_high")"
code=$?
has "S7 a threshold above one is refused before any engine runs" "$code" 1 \
  "refused config: eval.pass_threshold must be from 0 to 1" "$out"
if [[ -e "$work/thr-high.count" ]]; then
  bad "S7 a refused threshold starts no engine (count file exists)"
else
  ok "S7 a refused threshold starts no engine"
fi

# S6 a baseline is named with its commit; a task that passed on it and fails now
# is listed under the tasks that moved from pass to fail, with the failed check.
e="$work/base-moved/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
baseline_file "$e" "$start" '{"eval-001": "pass"}'
out="$(run_eval base-moved "$e" "$cfg_coder" 1)"
code=$?
has "S6 an accepted baseline is named with its path and its commit" "$code" 1 \
  "baseline: $e/baseline/baseline.json at commit $start" "$out"
has "S7 a task that passed on the baseline and fails now is listed with the failed check and its exit" "$code" 1 \
  "moved from pass to fail: eval-001: check grep -qx done out.txt failed (exit 1)" "$out"
if [[ "$(cat "$work/base-moved.count" 2>/dev/null)" == 1 ]]; then
  ok "S6 the baseline comparison reads the file and starts the one run it needs"
else
  bad "S6 the baseline comparison starts one run (count $(cat "$work/base-moved.count" 2>/dev/null))"
fi

e="$work/base-same/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
baseline_file "$e" "$start" '{"eval-001": "pass"}'
out="$(run_eval base-same "$e" "$cfg_coder")"
code=$?
has "S7 a task that still passes on the baseline is not listed as moved" "$code" 0 \
  "moved from pass to fail: none" "$out"

e="$work/base-failed/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
baseline_file "$e" "$start" '{"eval-001": "fail"}'
out="$(run_eval base-failed "$e" "$cfg_coder" 1)"
code=$?
has "S7 a task that failed on the baseline is not moved from pass to fail" "$code" 1 \
  "moved from pass to fail: none" "$out"

# S6 a malformed baseline is refused before any engine runs.
e="$work/base-commit/evals"
mkdir -p "$e/baseline"
task "$start" >"$e/eval-001.json"
jq -n '{commit: "nothex", tasks: {}}' >"$e/baseline/baseline.json"
out="$(run_eval base-commit "$e" "$cfg_coder")"
code=$?
has "S6 a baseline whose commit is not 40 hex is refused" "$code" 1 \
  "refused baseline: commit is not a 40-hex commit" "$out"
e="$work/base-tasks/evals"
mkdir -p "$e/baseline"
task "$start" >"$e/eval-001.json"
jq -n --arg c "$start" '{commit: $c, tasks: []}' >"$e/baseline/baseline.json"
out="$(run_eval base-tasks "$e" "$cfg_coder")"
code=$?
has "S6 a baseline whose tasks are not an object is refused" "$code" 1 \
  "refused baseline: tasks must be an object" "$out"
if [[ -e "$work/base-commit.count" || -e "$work/base-tasks.count" ]]; then
  bad "S6 a refused baseline starts no engine"
else
  ok "S6 a refused baseline starts no engine"
fi

# S6 the runner never writes the baseline: its bytes are the same after a run.
e="$work/base-readonly/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
baseline_file "$e" "$start" '{"eval-001": "pass"}'
before="$(cksum <"$e/baseline/baseline.json")"
out="$(run_eval base-readonly "$e" "$cfg_coder" 1)"
after="$(cksum <"$e/baseline/baseline.json")"
if [[ "$before" == "$after" ]]; then
  ok "S6 the runner never writes the baseline file, even when a run fails against it"
else
  bad "S6 the runner never writes the baseline file"
fi
if [[ "$(find "$e" -newer "$e/baseline/baseline.json" -type f | wc -l)" == 0 ]]; then
  ok "S6 nothing in the evals folder is written after the baseline"
else
  bad "S6 nothing in the evals folder is written after the baseline"
fi

# S7 the pass rate of the set counts the tasks that pass (a task passes when all its runs pass).
e="$work/rate/evals"
three_tasks "$e"
out="$(run_eval rate-fail "$e" "$cfg_coder" 2)"
code=$?
has "S7 the pass rate counts the tasks that pass: two of three" "$code" 1 "pass rate: 0.67 (2 of 3 tasks)" "$out"
has "S7 the failing task keeps its failed check and its exit code" "$code" 1 \
  "task eval-002: fail (0 of 1 runs): check grep -qx done out.txt failed (exit 1)" "$out"

# S7 two saved reports are read back and their pass rates compared (the fixture
# read-back; the engram round trip is the assistant's, outside this worktree).
out1="$(run_eval rate-all "$e" "$cfg_coder")"
out2="$(run_eval rate-fail-2 "$e" "$cfg_coder" 2)"
r1="$(awk 'index($0, "pass rate: ") == 1 { print $3; exit }' <<<"$out1")"
r2="$(awk 'index($0, "pass rate: ") == 1 { print $3; exit }' <<<"$out2")"
rid1="$(line_of "$out1" "run id: " | sed 's/^run id: //')"
rid2="$(line_of "$out2" "run id: " | sed 's/^run id: //')"
if [[ "$r1" == 1.00 && "$r2" == 0.67 && "$rid1" != "$rid2" ]]; then
  ok "S7 two reports read back: pass rates 1.00 and 0.67 compare, under two run ids"
else
  bad "S7 two reports read back (rates '$r1' and '$r2', run ids '$rid1' and '$rid2')"
fi

# --- refusals: no engine runs -------------------------------------------------

e="$work/refuse/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"

out="$(run_eval refuse-cap-zero "$e" "$cfg_cap_zero")"
code=$?
has "S8 eval.cap.task_runs_per_eval_run of 0 is refused before any run" "$code" 1 \
  "refused config: eval.cap.task_runs_per_eval_run must be at least 1" "$out"

out="$(run_eval refuse-cap-inline "$e" "$cfg_cap_inline")"
code=$?
has "S8 an inline eval.cap value is refused before any run" "$code" 1 \
  "refused config: eval.cap must be a block" "$out"

out="$(run_eval refuse-zero "$e" "$cfg_zero")"
code=$?
has "S4 eval.runs_per_task of 0 is refused before any run" "$code" 1 \
  "refused config: eval.runs_per_task must be at least 1" "$out"

out="$(run_eval refuse-engine "$e" "$cfg_engine")"
code=$?
has "S4 an unknown runtimes.coder engine is refused before any run" "$code" 1 \
  "refused config: runtimes.coder must be claude, codex, pi or opencode" "$out"

out="$(run_eval refuse-noruntime "$e" "$cfg_noruntime")"
code=$?
has "S4 a config with no runtimes.coder is refused before any run" "$code" 1 \
  "refused config: runtimes.coder is not set" "$out"

out="$(run_eval refuse-min "$e" "$cfg_min2")"
code=$?
has "S4 a set below eval.min_tasks is refused before any run" "$code" 1 \
  "set below minimum: 1 of 2" "$out"

out="$(run_eval refuse-head "$e" "$cfg_coder" 0 nope)"
code=$?
has "S4 a head that is not a commit is refused" "$code" 1 "refused --head: nope is not a commit" "$out"

for n in refuse-zero refuse-engine refuse-noruntime refuse-min refuse-head refuse-cap-zero refuse-cap-inline; do
  if [[ ! -e "$work/$n.count" ]]; then
    ok "S4 $n starts no engine"
  else
    bad "S4 $n starts no engine (count file exists)"
  fi
done

# --- S9: the notice on the PR and the cleared marker (intent 0030 S9, D6, PD4, PD5)

# A gh shim for the notice tests. It serves the PR head (pr-head) and the PR
# comments (comments.json) from its state directory, stores a posted comment
# unless the state holds no-store, fails a post when it holds fail-post, and
# logs every call. The authenticated login is "owner" (fail with no-user). A
# posted comment is written by owner. Only the notice tests use it.
mkdir -p "$work/notice-shim"
cat >"$work/notice-shim/gh" <<'EOF'
#!/usr/bin/env bash
echo "gh $*" >>"$GH_STATE/gh.log"
case "$1" in
  api)
    if [[ "$2" == user ]]; then
      [[ -e "$GH_STATE/no-user" ]] && exit 1
      echo owner
    else
      cat "$GH_STATE/comments.json"
    fi ;;
  pr)
    case "$2" in
      view) cat "$GH_STATE/pr-head" ;;
      comment)
        [[ -e "$GH_STATE/fail-post" ]] && exit 1
        file="${*: -1}"
        if [[ ! -e "$GH_STATE/no-store" ]]; then
          jq --rawfile b "$file" '. + [{body: $b, user: {login: "owner"}}]' "$GH_STATE/comments.json" >"$GH_STATE/comments.next" &&
            mv "$GH_STATE/comments.next" "$GH_STATE/comments.json"
        fi
        echo "https://example.invalid/pull/42#issuecomment-1" ;;
      *) exit 99 ;;
    esac ;;
  *) exit 99 ;;
esac
EOF
chmod +x "$work/notice-shim/gh"

# two_tasks <evals-dir>: two accepted tasks, eval-001 and eval-002.
two_tasks() {
  mkdir -p "$1"
  local id
  for id in eval-001 eval-002; do
    task "$start" | jq --arg id "$id" '.id = $id' >"$1/$id.json"
  done
}

# notice_run <name> <evals-dir> <config> [fail-run] [pr]: the runner with --pr,
# the fake engine and the notice shim. Its state is $work/<name>.gh; a state
# file the test wrote first (pr-head, comments.json, fail-post, no-store) stays.
# The task set gets an accepted baseline (intent 0030 S6) unless the state holds
# no-baseline; the notice runs need one (S6: no baseline, no notice).
notice_run() {
  local name="$1" evals="$2" cfg="$3" fail="${4:-0}" pr="${5:-42}" st="$work/$1.gh"
  mkdir -p "$st"
  [[ -f "$st/comments.json" ]] || echo '[]' >"$st/comments.json"
  [[ -f "$st/pr-head" ]] || printf '%s\n' "$head" >"$st/pr-head"
  if [[ ! -e "$st/no-baseline" ]]; then
    mkdir -p "$evals/baseline"
    jq -n --arg c "$start" '{commit: $c, tasks: {"eval-001": "pass"}}' >"$evals/baseline/baseline.json"
  fi
  : >"$st/gh.log"
  FAKE_COUNT="$work/$name.count" FAKE_RUNS="$work/$name.runs" FAKE_FAIL_RUN="$fail" \
    GABO_EVAL_ENGINE_CMD="$fake" GH_STATE="$st" PATH="$work/notice-shim:$PATH" \
    bash "$script" run "$evals" --repo "$repo" --head "$head" --config "$cfg" --pr "$pr" 2>&1
}

# posted <name>: how many comments the runner posted on the PR in that run.
posted() {
  local n
  n="$(grep -c '^gh pr comment' "$work/$1.gh/gh.log" 2>/dev/null)"
  echo "${n:-0}"
}

# last_body <name>: the body of the last comment the run stored.
last_body() { jq -r '.[-1].body' "$work/$1.gh/comments.json"; }

# body_has <label> <body> <needle>: a substring of a posted body.
body_has() {
  if grep -Fq -- "$3" <<<"$2"; then ok "$1"; else bad "$1 (body lacks: $3)"; fi
}

cfg_notice="$work/notice.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n  pass_threshold: 0.9\n' >"$cfg_notice"
cfg_notice_unset="$work/notice-unset.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n' >"$cfg_notice_unset"
cfg_notice_cap="$work/notice-cap.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n  pass_threshold: 0.9\n  cap:\n    task_runs_per_eval_run: 1\n' >"$cfg_notice_cap"
old_head="1234567890123456789012345678901234567890"
other_head="2222222222222222222222222222222222222222"

# S9 a complete run below the threshold posts one notice naming what it measured.
e="$work/notice-below/evals"
two_tasks "$e"
out="$(notice_run notice-below "$e" "$cfg_notice" 2)"
code=$?
has "S9 a complete run below the threshold exits 1 for its failing task" "$code" 1 \
  "task eval-002: fail (0 of 1 runs)" "$out"
has "S9 the run reports the notice posted on the PR for the head" "$code" 1 \
  "notice: posted notice on PR #42 for head $head" "$out"
if [[ "$(posted notice-below)" == 1 ]]; then
  ok "S9 exactly one comment is posted on the PR"
else
  bad "S9 exactly one comment is posted on the PR (posted $(posted notice-below))"
fi
body="$(last_body notice-below)"
if [[ "$(head -n 1 <<<"$body")" == "<!-- gabo-eval-notice sha=$head -->" ]]; then
  ok "S9 the notice opens with its marker line for the head"
else
  bad "S9 the notice opens with its marker line for the head: $(head -n 1 <<<"$body")"
fi
body_has "S9 the notice names the head commit" "$body" "head: $head"
body_has "S9 the notice names the pass rate and the tasks" "$body" "pass rate: 0.50 (1 of 2 tasks)"
body_has "S9 the notice names the threshold" "$body" "threshold: 0.9"
body_has "0040 S2 a run below the threshold keeps the threshold wording, not the baseline one" "$body" "Eval run below the threshold on this head (intent 0030 S9)"
body_has "S9 the notice names each failed task and its reason" "$body" \
  "- eval-002: check grep -qx done out.txt failed (exit 1)"
body_has "S9 the notice names the run id and its memory topic" "$body" "memory topic: gabo/eval/$head/"
if grep -Fq gbai-reviewer-bot <<<"$body"; then
  bad "D6 the notice never carries the reviewer's marker"
else
  ok "D6 the notice never carries the reviewer's marker"
fi
has "S9 the scratch holding the notice body is printed for the parent to remove" "$code" 1 \
  "gabo-eval-notice." "$out"

# S9 a second run on the same head posts no duplicate.
e="$work/notice-again/evals"
two_tasks "$e"
mkdir -p "$work/notice-again.gh"
jq -n --arg b "<!-- gabo-eval-notice sha=$head -->
earlier notice" '[{body: $b, user: {login: "owner"}}]' >"$work/notice-again.gh/comments.json"
out="$(notice_run notice-again "$e" "$cfg_notice" 2)"
code=$?
has "S9 a second run on the same head reads that the notice is already posted" "$code" 1 \
  "notice: already posted for head $head" "$out"
if [[ "$(posted notice-again)" == 0 ]]; then
  ok "S9 a second run on the same head posts no duplicate"
else
  bad "S9 a second run on the same head posts no duplicate (posted $(posted notice-again))"
fi

# S9 a complete run at or above the threshold posts no notice and keeps the report.
e="$work/notice-above/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(notice_run notice-above "$e" "$cfg_notice")"
code=$?
has "S9 a complete run at or above the threshold passes" "$code" 0 "task eval-001: pass (1 of 1 runs)" "$out"
has "S9 the report is kept for a run at or above the threshold" "$code" 0 "pass rate: 1.00 (1 of 1 tasks)" "$out"
has "S9 the report keeps its run id" "$code" 0 "run id: eval-" "$out"
has "S9 a run at or above the threshold on a PR with no notice reads no notice" "$code" 0 \
  "notice: none (at or above the threshold; no notice on PR #42)" "$out"
if [[ "$(posted notice-above)" == 0 ]]; then
  ok "S9 a run at or above the threshold posts no comment"
else
  bad "S9 a run at or above the threshold posts no comment (posted $(posted notice-above))"
fi

# Intent 0040 S2 (T3): a complete run at or above the threshold in which a task
# that passed on the accepted baseline fails now posts the same notice, so the
# merge hold of intent 0030 S10 holds a drop below the baseline too.
cfg_notice_low="$work/notice-low.yaml"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n  pass_threshold: 0.4\n' >"$cfg_notice_low"
e="$work/notice-drop/evals"
two_tasks "$e"
out="$(notice_run notice-drop "$e" "$cfg_notice_low" 1)"
code=$?
has "0040 S2 the baseline task that fails now is reported as moved" "$code" 1 \
  "moved from pass to fail: eval-001:" "$out"
has "0040 S2 a drop below the baseline at or above the threshold posts the notice" "$code" 1 \
  "notice: posted notice on PR #42 for head $head" "$out"
if [[ "$(posted notice-drop)" == 1 ]]; then
  ok "0040 S2 exactly one comment is posted for a drop below the baseline"
else
  bad "0040 S2 exactly one comment is posted for a drop below the baseline (posted $(posted notice-drop))"
fi
body="$(last_body notice-drop)"
if [[ "$(head -n 1 <<<"$body")" == "<!-- gabo-eval-notice sha=$head -->" ]]; then
  ok "0040 S2 the drop notice opens with the intent 0030 marker line for the head"
else
  bad "0040 S2 the drop notice opens with the intent 0030 marker line for the head: $(head -n 1 <<<"$body")"
fi
body_has "0040 S2 the drop notice says below the baseline" "$body" \
  "Eval run below the baseline on this head (intent 0040 S2)"
body_has "0040 S2 the drop notice names the task that moved" "$body" "- eval-001: "
if grep -Fq "below the threshold" <<<"$body"; then
  bad "0040 S2 a drop at or above the threshold never says below the threshold"
else
  ok "0040 S2 a drop at or above the threshold never says below the threshold"
fi

# Unchanged otherwise: at or above the threshold, a failing task that did not pass
# on the baseline posts no notice.
e="$work/notice-nodrop/evals"
two_tasks "$e"
out="$(notice_run notice-nodrop "$e" "$cfg_notice_low" 2)"
code=$?
has "0040 S2 a failing task not on the baseline is no drop" "$code" 1 \
  "moved from pass to fail: none" "$out"
has "0040 S2 with no drop at or above the threshold no notice is posted" "$code" 1 \
  "notice: none (at or above the threshold; no notice on PR #42)" "$out"
if [[ "$(posted notice-nodrop)" == 0 ]]; then
  ok "0040 S2 with no drop at or above the threshold nothing is posted"
else
  bad "0040 S2 with no drop at or above the threshold nothing is posted (posted $(posted notice-nodrop))"
fi

# Intent 0040 S2 (multi-engine): a notice measures one engine, so --pr with several
# engines is refused before any run and posts nothing (each engine is its own eval run).
e="$work/notice-multi/evals"
two_tasks "$e"
mst="$work/notice-multi.gh"
mkdir -p "$mst"
echo '[]' >"$mst/comments.json"
printf '%s\n' "$head" >"$mst/pr-head"
: >"$mst/gh.log"
out="$(FAKE_COUNT="$work/notice-multi.count" FAKE_RUNS="$work/notice-multi.runs" FAKE_FAIL_RUN=1 \
  GABO_EVAL_ENGINE_CMD="$fake" GH_STATE="$mst" PATH="$work/notice-shim:$PATH" \
  bash "$script" run "$e" --repo "$repo" --head "$head" --config "$cfg_notice_low" --pr 42 --engine all 2>&1)"
code=$?
has "0040 S2 --pr with several engines is refused before any run" "$code" 2 \
  "refused --pr: a notice measures one engine" "$out"
if [[ "$(posted notice-multi)" == 0 ]]; then
  ok "0040 S2 the refused multi-engine --pr run posts nothing"
else
  bad "0040 S2 the refused multi-engine --pr run posts nothing (posted $(posted notice-multi))"
fi

# S9 threshold not set: the notice is posted and says so (PD4).
e="$work/notice-unset/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(notice_run notice-unset "$e" "$cfg_notice_unset")"
code=$?
has "S9 with no threshold set the run reads threshold: not set" "$code" 0 "threshold: not set" "$out"
if [[ "$(posted notice-unset)" == 1 ]]; then
  ok "PD4 a complete run with no threshold set posts the notice"
else
  bad "PD4 a complete run with no threshold set posts the notice (posted $(posted notice-unset))"
fi
body="$(last_body notice-unset)"
body_has "PD4 the notice says threshold: not set" "$body" "threshold: not set"
body_has "PD4 the notice does not call a passing run below the threshold" "$body" \
  "Eval run with no threshold set on this head (intent 0030 S9, PD4)"
if grep -Fq "below the threshold" <<<"$body"; then
  bad "PD4 the notice with no threshold set never says below the threshold"
else
  ok "PD4 the notice with no threshold set never says below the threshold"
fi
if [[ "$(head -n 1 <<<"$body")" == "<!-- gabo-eval-notice sha=$head -->" ]]; then
  ok "PD4 the notice opens with its marker line for the head"
else
  bad "PD4 the notice opens with its marker line for the head"
fi

# S9 a paused run posts nothing (the report says so).
e="$work/notice-paused/evals"
two_tasks "$e"
out="$(notice_run notice-paused "$e" "$cfg_notice_cap")"
code=$?
has "S9 a paused run exits 3 and is marked paused" "$code" 3 \
  "status: paused by cap eval.cap.task_runs_per_eval_run" "$out"
has "S9 a paused run reads that no notice is posted" "$code" 3 "notice: none (paused run" "$out"
if [[ "$(posted notice-paused)" == 0 ]]; then
  ok "S9 a paused run posts nothing"
else
  bad "S9 a paused run posts nothing (posted $(posted notice-paused))"
fi

# PD5 a complete run at or above the threshold on a PR that carries a notice posts
# the cleared marker once; a repeat on the same head posts none.
e="$work/notice-cleared/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
mkdir -p "$work/notice-cleared.gh"
jq -n --arg b "<!-- gabo-eval-notice sha=$old_head -->
earlier notice" '[{body: $b, user: {login: "owner"}}]' >"$work/notice-cleared.gh/comments.json"
out="$(notice_run notice-cleared "$e" "$cfg_notice")"
code=$?
has "PD5 the cleared marker is posted on the PR for the head" "$code" 0 \
  "notice: posted cleared marker on PR #42 for head $head" "$out"
if [[ "$(posted notice-cleared)" == 1 ]]; then
  ok "PD5 exactly one cleared marker is posted"
else
  bad "PD5 exactly one cleared marker is posted (posted $(posted notice-cleared))"
fi
cleared_count() {
  jq '[.[] | select(.body | startswith("<!-- gabo-eval-cleared sha="))] | length' "$work/notice-cleared.gh/comments.json"
}
if [[ "$(cleared_count)" == 1 ]]; then
  ok "PD5 one cleared marker is stored on the PR after the first run"
else
  bad "PD5 one cleared marker is stored on the PR after the first run (stored $(cleared_count))"
fi
if [[ "$(head -n 1 <<<"$(last_body notice-cleared)")" == "<!-- gabo-eval-cleared sha=$head -->" ]]; then
  ok "PD5 the cleared marker names the head"
else
  bad "PD5 the cleared marker names the head: $(head -n 1 <<<"$(last_body notice-cleared)")"
fi
if grep -Fq gbai-reviewer-bot <<<"$(last_body notice-cleared)"; then
  bad "D6 the cleared marker never carries the reviewer's marker"
else
  ok "D6 the cleared marker never carries the reviewer's marker"
fi
out="$(notice_run notice-cleared "$e" "$cfg_notice")"
code=$?
has "PD5 a repeat on the same head reads that the cleared marker is already posted" "$code" 0 \
  "notice: cleared marker already posted for head $head" "$out"
if [[ "$(posted notice-cleared)" == 0 && "$(cleared_count)" == 1 ]]; then
  ok "PD5 a repeat on the same head posts no second cleared marker"
else
  bad "PD5 a repeat on the same head posts no second cleared marker (posted $(posted notice-cleared), stored $(cleared_count))"
fi

# S9 without --pr the runner posts nothing and calls no gh, even below the threshold.
e="$work/notice-nopr/evals"
two_tasks "$e"
out="$(run_eval notice-nopr "$e" "$cfg_notice" 2)"
code=$?
has "S9 without --pr a run below the threshold still fails its task" "$code" 1 \
  "task eval-002: fail (0 of 1 runs)" "$out"
if grep -q 'notice' <<<"$out"; then
  bad "S9 without --pr the run says nothing of a notice: $out"
else
  ok "S9 without --pr the run says nothing of a notice"
fi
if [[ ! -e "$work/gh.log" ]]; then
  ok "S9 without --pr the runner calls no gh"
else
  bad "S9 without --pr the runner calls no gh: $(cat "$work/gh.log")"
fi

# S9 the PR head moved after the run: the notice is refused, never posted on
# the wrong head.
e="$work/notice-moved/evals"
two_tasks "$e"
mkdir -p "$work/notice-moved.gh"
printf '%s\n' "$other_head" >"$work/notice-moved.gh/pr-head"
out="$(notice_run notice-moved "$e" "$cfg_notice" 2)"
code=$?
has "S9 a PR whose head moved reads that the notice is not posted" "$code" 1 \
  "notice: not posted: PR #42 head is $other_head, the run measured $head" "$out"
if [[ "$(posted notice-moved)" == 0 ]]; then
  ok "S9 a PR whose head moved gets no comment"
else
  bad "S9 a PR whose head moved gets no comment (posted $(posted notice-moved))"
fi

# S9 a failed post is reported, never silent, and exits 1.
e="$work/notice-fail/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
mkdir -p "$work/notice-fail.gh"
touch "$work/notice-fail.gh/fail-post"
out="$(notice_run notice-fail "$e" "$cfg_notice" 1)"
code=$?
has "S9 a failed post reads that gh could not post the comment and exits 1" "$code" 1 \
  "notice: not posted: gh could not post the comment" "$out"

# S9 a post that the read back does not show is reported as unverified.
e="$work/notice-noread/evals"
two_tasks "$e"
mkdir -p "$work/notice-noread.gh"
touch "$work/notice-noread.gh/no-store"
out="$(notice_run notice-noread "$e" "$cfg_notice" 2)"
code=$?
has "S9 a notice the read back does not show is reported and exits 1" "$code" 1 \
  "but the read back does not show it" "$out"

# S9 --pr takes a positive PR number; anything else is a usage error.
e="$work/notice-badpr/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(bash "$script" run "$e" --repo "$repo" --head "$head" --config "$cfg_notice" --pr 0 2>&1)"
code=$?
has "S9 --pr 0 is a usage error before any run" "$code" 2 "usage:" "$out"
if [[ ! -e "$work/notice-badpr.count" ]]; then
  ok "S9 --pr 0 starts no engine"
else
  bad "S9 --pr 0 starts no engine"
fi

# S6 no accepted baseline: a run with --pr posts no notice and says so (fix round 1).
e="$work/notice-nobase/evals"
two_tasks "$e"
mkdir -p "$work/notice-nobase.gh"
touch "$work/notice-nobase.gh/no-baseline"
out="$(notice_run notice-nobase "$e" "$cfg_notice" 2)"
code=$?
has "S6 with no accepted baseline the run reads baseline: none and posts no notice" "$code" 1 \
  "notice: none (baseline: none" "$out"
if [[ "$(posted notice-nobase)" == 0 ]]; then
  ok "S6 with no accepted baseline a run with --pr makes zero gh pr comment calls"
else
  bad "S6 with no accepted baseline a run with --pr makes zero gh pr comment calls (posted $(posted notice-nobase))"
fi

# Login (fix round 1): only comments by the authenticated login count, so another
# commenter's text never blocks a notice or a cleared marker.
e="$work/notice-stranger/evals"
two_tasks "$e"
mkdir -p "$work/notice-stranger.gh"
jq -n --arg b "<!-- gabo-eval-notice sha=$head -->
pasted by someone else" '[{body: $b, user: {login: "mallory"}}]' >"$work/notice-stranger.gh/comments.json"
out="$(notice_run notice-stranger "$e" "$cfg_notice" 2)"
code=$?
has "login: a notice pasted by another commenter does not count, the notice is posted" "$code" 1 \
  "notice: posted notice on PR #42 for head $head" "$out"
if [[ "$(posted notice-stranger)" == 1 ]]; then
  ok "login: exactly one notice is posted when the only matching text is another commenter's"
else
  bad "login: exactly one notice is posted (posted $(posted notice-stranger))"
fi
e="$work/notice-stranger-clear/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
mkdir -p "$work/notice-stranger-clear.gh"
jq -n --arg b "<!-- gabo-eval-notice sha=$old_head -->
pasted" '[{body: $b, user: {login: "mallory"}}]' >"$work/notice-stranger-clear.gh/comments.json"
out="$(notice_run notice-stranger-clear "$e" "$cfg_notice")"
code=$?
has "login: another commenter's notice does not earn a cleared marker" "$code" 0 \
  "notice: none (at or above the threshold; no notice on PR #42)" "$out"
if [[ "$(posted notice-stranger-clear)" == 0 ]]; then
  ok "login: no cleared marker is posted for another commenter's notice"
else
  bad "login: no cleared marker is posted for another commenter's notice (posted $(posted notice-stranger-clear))"
fi
if [[ "$(grep -c '^gh api user' "$work/notice-stranger-clear.gh/gh.log")" == 1 ]]; then
  ok "login: the authenticated login is read once per run"
else
  bad "login: the authenticated login is read once per run (got $(grep -c '^gh api user' "$work/notice-stranger-clear.gh/gh.log"))"
fi
e="$work/notice-nouser/evals"
two_tasks "$e"
mkdir -p "$work/notice-nouser.gh"
touch "$work/notice-nouser.gh/no-user"
out="$(notice_run notice-nouser "$e" "$cfg_notice" 2)"
code=$?
has "login: an unreadable login posts nothing and says so" "$code" 1 \
  "notice: not posted: could not read the authenticated login" "$out"
if [[ "$(posted notice-nouser)" == 0 ]]; then
  ok "login: an unreadable login makes zero posts"
else
  bad "login: an unreadable login makes zero posts (posted $(posted notice-nouser))"
fi

# Rule (fix round 1, T8): a cleared marker never goes on a head that already
# carries a notice for that head; a cleared marker only clears an earlier head's notice.
e="$work/notice-rule/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
mkdir -p "$work/notice-rule.gh"
jq -n --arg b "<!-- gabo-eval-notice sha=$head -->
notice of this head" '[{body: $b, user: {login: "owner"}}]' >"$work/notice-rule.gh/comments.json"
out="$(notice_run notice-rule "$e" "$cfg_notice")"
code=$?
has "rule: a passing run on a head that carries its own notice reads no cleared marker" "$code" 0 \
  "notice: none (head $head already carries a notice; no cleared marker for it)" "$out"
if [[ "$(posted notice-rule)" == 0 ]]; then
  ok "rule: no cleared marker is posted for a head that carries its own notice"
else
  bad "rule: no cleared marker is posted for a head that carries its own notice (posted $(posted notice-rule))"
fi

# --- I0040 S1: per-engine runs (engine selector) ----------------------------
# Engine stubs stand in for the four engine binaries: claude, codex and pi are
# on PATH, opencode is not, so it reads `not run`. GABO_EVAL_ENGINE_CMD is not
# set: the runner calls each stub by its engine name. codex fails its second run.
stubs="$work/engines"
mkdir -p "$stubs"
cat >"$stubs/engine-stub" <<'EOF'
#!/usr/bin/env bash
me="$(basename "$0")"
n=$(( $(cat "$STUB_DIR/$me.count" 2>/dev/null || echo 0) + 1 ))
echo "$n" >"$STUB_DIR/$me.count"
cat >/dev/null
if [[ "$me" == codex && "$n" == 2 ]]; then echo broken >out.txt; else echo done >out.txt; fi
cp "$STUB_OUTCOME" gabo-outcome.toon
cat "$STUB_REPORT"
EOF
chmod +x "$stubs/engine-stub"
for b in claude codex pi; do ln -s engine-stub "$stubs/$b"; done
# Only the stubs and the system tool directories: no real engine binary.
stub_path="$stubs:$work/shim:/usr/bin:/bin:/usr/sbin:/sbin"
if PATH="$stub_path" command -v opencode >/dev/null 2>&1; then
  bad "engines: fixture PATH must not hold an opencode binary ($(PATH="$stub_path" command -v opencode))"
fi
cfg_engines="$work/engines.yaml"
printf 'runtimes:\n  coder: session\neval:\n  min_tasks: 1\n  runs_per_task: 3\n' >"$cfg_engines"

# engine_eval <name> <evals-dir> <config> <args...>: the runner with the engine
# stubs on PATH and no fake command; prints its output, returns its code.
engine_eval() {
  local name="$1" evals="$2" cfg="$3"
  shift 3
  mkdir -p "$work/$name.stubs"
  env -u GABO_EVAL_ENGINE_CMD STUB_DIR="$work/$name.stubs" STUB_REPORT="$work/bin/report-full.txt" STUB_OUTCOME="$work/bin/outcome-full.json" \
    PATH="$stub_path" bash "$script" run "$evals" --repo "$repo" --head "$head" --config "$cfg" "$@" 2>&1
}
stub_count() { cat "$work/$1.stubs/$2.count" 2>/dev/null || echo 0; }

e="$work/engines-all/evals"
two_tasks "$e"
out="$(engine_eval engines-all "$e" "$cfg_engines" --engine all)"
code=$?
has "engines: all runs the four engines and fails on codex's failing run" "$code" 1 \
  "engines: claude, codex, opencode, pi" "$out"
has "engines: claude's report block names the engine" "$code" 1 "engine: claude" "$out"
has "engines: pass rate per case on claude" "$code" 1 "case eval-001 on claude: pass rate 1.00 (3 of 3 runs)" "$out"
has "engines: pass rate per case on codex, one run of three failed" "$code" 1 \
  "case eval-001 on codex: pass rate 0.67 (2 of 3 runs)" "$out"
has "engines: pass rate per case on codex, the second case passed" "$code" 1 \
  "case eval-002 on codex: pass rate 1.00 (3 of 3 runs)" "$out"
has "engines: pass rate per engine on claude" "$code" 1 "engine claude: pass rate 1.00 (2 of 2 cases)" "$out"
has "engines: pass rate per engine on codex" "$code" 1 "engine codex: pass rate 0.50 (1 of 2 cases)" "$out"
has "engines: pass rate per engine on pi" "$code" 1 "engine pi: pass rate 1.00 (2 of 2 cases)" "$out"
has "engines: a missing engine binary reads not run with its reason" "$code" 1 \
  "engine opencode: not run: opencode not found on PATH" "$out"
if [[ "$(stub_count engines-all claude)/$(stub_count engines-all codex)/$(stub_count engines-all pi)" == 6/6/6 ]]; then
  ok "engines: each engine runs each case eval.runs_per_task times (3 runs x 2 cases)"
else
  bad "engines: each engine runs each case 3 times (claude/codex/pi $(stub_count engines-all claude)/$(stub_count engines-all codex)/$(stub_count engines-all pi))"
fi
if grep -q "^engine opencode: pass rate\|^engine opencode: fail\|case [^ ]* on opencode" <<<"$out"; then
  bad "engines: a missing engine is not counted as a fail or a pass"
else
  ok "engines: a missing engine is not counted as a fail or a pass"
fi

e="$work/engines-missing/evals"
two_tasks "$e"
out="$(engine_eval engines-missing "$e" "$cfg_engines" --engine opencode)"
code=$?
has "engines: an engine whose binary is missing is not a fail (exit 0)" "$code" 0 \
  "engine opencode: not run: opencode not found on PATH" "$out"

e="$work/engines-pick/evals"
two_tasks "$e"
out="$(engine_eval engines-pick "$e" "$cfg_engines" --engine pi --engine claude)"
code=$?
has "engines: a selector of two engines runs only those, in the given order" "$code" 0 \
  "engines: pi, claude" "$out"
if [[ "$(stub_count engines-pick codex)" == 0 && "$(stub_count engines-pick pi)" == 6 ]]; then
  ok "engines: an engine left out of the selector never starts"
else
  bad "engines: an engine left out of the selector never starts (codex $(stub_count engines-pick codex), pi $(stub_count engines-pick pi))"
fi

e="$work/engines-comma/evals"
two_tasks "$e"
out="$(engine_eval engines-comma "$e" "$cfg_engines" --engine claude,codex)"
code=$?
has "engines: a comma list selects engines too" "$code" 1 "engines: claude, codex" "$out"

e="$work/engines-bad/evals"
two_tasks "$e"
out="$(engine_eval engines-bad "$e" "$cfg_engines" --engine gemini)"
code=$?
has "engines: an engine outside the four is refused as bad usage" "$code" 2 \
  "refused --engine: gemini is not claude, codex, opencode, pi or all" "$out"

out="$(engine_eval engines-pr "$e" "$cfg_engines" --engine all --pr 42)"
code=$?
has "engines: --pr takes one engine; each engine is its own eval run" "$code" 2 \
  "refused --pr: a notice measures one engine" "$out"
if [[ ! -s "$work/gh.log" ]] || ! grep -q . "$work/gh.log"; then
  ok "engines: a refused --pr calls no gh"
else
  bad "engines: a refused --pr calls no gh"
fi

# --- T38: each engine starts in non-interactive task mode (intent 0040, issue #1218) ---
# Fake engines on PATH record their arguments and the prompt on stdin.
mkdir -p "$work/t38-bin"
for b in claude codex opencode pi; do
  cat >"$work/t38-bin/$b" <<EOF
#!/usr/bin/env bash
printf '%s\n' "\$*" >>"$work/t38-$b.args"
cat >"$work/t38-$b.prompt"
cp "$work/bin/outcome-full.json" gabo-outcome.toon
cat "$work/bin/report-full.txt"
exit 0
EOF
  chmod +x "$work/t38-bin/$b"
done
e="$work/t38/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
for eng in claude codex opencode pi; do
  printf 'runtimes:\n  coder: %s\neval:\n  min_tasks: 1\n' "$eng" >"$work/t38-$eng.yaml"
  env -u GABO_EVAL_ENGINE_CMD PATH="$work/t38-bin:$work/shim:$PATH" \
    bash "$script" run "$e" --repo "$repo" --head "$head" --config "$work/t38-$eng.yaml" >/dev/null 2>&1
done
if grep -q -- "--skip-git-repo-check" "$work/t38-codex.args" 2>/dev/null; then
  ok "T38 codex runs with --skip-git-repo-check (no untrusted-directory exit)"
else
  bad "T38 codex runs with --skip-git-repo-check (args: $(cat "$work/t38-codex.args" 2>/dev/null))"
fi
if grep -q -- "--auto" "$work/t38-opencode.args" 2>/dev/null; then
  ok "T38 opencode runs with --auto (permissions do not wait for a human)"
else
  bad "T38 opencode runs with --auto (args: $(cat "$work/t38-opencode.args" 2>/dev/null))"
fi
for eng in claude codex opencode pi; do
  if grep -q "^Task mode: " "$work/t38-$eng.prompt" 2>/dev/null; then
    ok "T38 $eng's prompt tells it to do the task in the working directory"
  else
    bad "T38 $eng's prompt tells it to do the task in the working directory"
  fi
  if grep -q "If two requirements of the task seem to conflict, satisfy both, and check each criterion with its literal scenario" "$work/t38-$eng.prompt" 2>/dev/null; then
    ok "T38 $eng's prompt asks to satisfy both requirements that seem to conflict and check each literal scenario"
  else
    bad "T38 $eng's prompt asks to satisfy both requirements that seem to conflict and check each literal scenario"
  fi
done
if head -1 "$work/t38-codex.prompt" 2>/dev/null | grep -qx "Change the rule to new."; then
  ok "T38 the task input stays the first line of the prompt"
else
  bad "T38 the task input stays the first line of the prompt"
fi

# A run that exits 124 is a timeout; the report names the per-run limit and each check.
out="$(GABO_EVAL_ENGINE_CMD="exit 124" PATH="$work/shim:$PATH" \
  bash "$script" run "$e" --repo "$repo" --head "$head" --config "$cfg_coder" 2>&1)"
code=$?
has "T38 an engine exit 124 is named as a timeout" "$code" 1 "engine exit 124 (timeout after 1800 s)" "$out"
has "T38 the report states the per-run engine timeout" "$code" 1 "engine timeout: 1800 s per run" "$out"
has "T38 a failed run names each outcome check with its result" "$code" 1 "fail (exit" "$out"


# --- T38 round 2: the prompt asks for checks and names the outcome object ---
if grep -q "gabo-outcome.toon" "$work/t38-claude.prompt" 2>/dev/null && grep -q "gabo outcome validate" "$work/t38-claude.prompt" 2>/dev/null; then
  ok "S27 the task-mode line asks for the outcome object in gabo-outcome.toon, checked with gabo outcome validate"
else
  bad "S27 the task-mode line asks for the outcome object in gabo-outcome.toon, checked with gabo outcome validate"
fi
if grep -q "Check each acceptance criterion" "$work/t38-claude.prompt" 2>/dev/null; then
  ok "T38 the task-mode line asks the engine to check each acceptance criterion"
else
  bad "T38 the task-mode line asks the engine to check each acceptance criterion"
fi
if grep -q "final message is the full report" "$work/t38-claude.prompt" 2>/dev/null; then
  ok "T38 the task-mode line asks for the full report as the final message"
else
  bad "T38 the task-mode line asks for the full report as the final message"
fi


# --- T38 round 2b: checks build without VCS stamping; engines may not run gabo lifecycle commands ---
mkdir -p "$work/gf-bin"
cat >"$work/gf-bin/claude" <<EOF
#!/usr/bin/env bash
printf '%s' "\$GOFLAGS" >"$work/gf.env"
cat >/dev/null
exit 0
EOF
chmod +x "$work/gf-bin/claude"
printf 'runtimes:\n  coder: claude\neval:\n  min_tasks: 1\n' >"$work/gf.yaml"
env -u GABO_EVAL_ENGINE_CMD PATH="$work/gf-bin:$work/shim:$PATH" bash "$script" run "$e" --repo "$repo" --head "$head" --config "$work/gf.yaml" >/dev/null 2>&1
if grep -q -- "-buildvcs=false" "$work/gf.env" 2>/dev/null; then
  ok "T38 the engine and the checks build with GOFLAGS -buildvcs=false"
else
  bad "T38 the engine and the checks build with GOFLAGS -buildvcs=false (GOFLAGS: $(cat "$work/gf.env" 2>/dev/null))"
fi
if grep -q "Do not run gabo init" "$work/t38-claude.prompt" 2>/dev/null; then
  ok "T38 the task-mode line forbids gabo lifecycle commands outside the working directory"
else
  bad "T38 the task-mode line forbids gabo lifecycle commands outside the working directory"
fi


# --- T38 round 3: each run has its own HOME; nothing a run writes reaches the owner's HOME ---
ownerh="$work/ownerhome"
mkdir -p "$ownerh/.local/share/gabo" "$ownerh/.codex"
printf 'owner state\n' >"$ownerh/.local/share/gabo/state.txt"
printf 'owner-login\n' >"$ownerh/.codex/auth.json"
snap_owner() { find "$ownerh" -exec cksum {} + 2>/dev/null | sort; }
before_owner="$(snap_owner)"
mkdir -p "$work/iso-bin"
cat >"$work/iso-bin/codex" <<EOF
#!/usr/bin/env bash
echo "\$HOME" >"$work/iso.home"
mkdir -p "\$HOME/ro/inner" && chmod a-w "\$HOME/ro/inner" "\$HOME/ro"
cat "\$HOME/.codex/auth.json" >"$work/iso.auth" 2>/dev/null
mkdir -p "\$HOME/.local/share/gabo"
echo probe >"\$HOME/.local/share/gabo/probe.txt"
cat >/dev/null
exit 0
EOF
chmod +x "$work/iso-bin/codex"
printf 'runtimes:\n  coder: codex\neval:\n  min_tasks: 1\n' >"$work/iso.yaml"
env -u GABO_EVAL_ENGINE_CMD HOME="$ownerh" PATH="$work/iso-bin:$work/shim:$PATH" \
  bash "$script" run "$e" --repo "$repo" --head "$head" --config "$work/iso.yaml" >/dev/null 2>&1
if [[ "$(snap_owner)" == "$before_owner" ]]; then
  ok "T38 a run writes nothing to the owner's HOME"
else
  bad "T38 a run writes nothing to the owner's HOME"
fi
if [[ -s "$work/iso.home" && "$(cat "$work/iso.home")" != "$ownerh" ]]; then
  ok "T38 the engine's HOME is its own temporary directory"
else
  bad "T38 the engine's HOME is its own temporary directory (HOME: $(cat "$work/iso.home" 2>/dev/null))"
fi
if [[ "$(cat "$work/iso.auth" 2>/dev/null)" == "owner-login" ]]; then
  ok "T38 the engine finds its login in its temporary HOME (a copy of the owner's file)"
else
  bad "T38 the engine finds its login in its temporary HOME (read: $(cat "$work/iso.auth" 2>/dev/null))"
fi
home_seen="$(cat "$work/iso.home" 2>/dev/null)"
if [[ -n "$home_seen" && ! -e "$home_seen" ]]; then
  ok "T38 the temporary HOME is removed when the run ends"
else
  bad "T38 the temporary HOME is removed when the run ends ($home_seen)"
fi


# --- T38 round 4: the configured model reaches each engine, the run line names it, opencode gets only its login files ---
cp "$(git -C "$here" rev-parse --show-toplevel)/gabo.yaml" "$repo/gabo.yaml"
printf 'models:\n  claude:\n    coder: haiku\n  codex:\n    coder: gpt-6-luna\n  pi:\n    coder: deepseek-v4.1-flash\n  opencode:\n    coder: deepseek-v4.1-flash\nprovider:\n  pi:\n    coder: opencode-go\n  opencode:\n    coder: opencode-go\n' >"$repo/gabo.local.yaml"
mdl="$work/mdl-bin"
mkdir -p "$mdl" "$work/mdl"
for b in claude codex opencode pi; do
  cat >"$mdl/$b" <<EOF
#!/usr/bin/env bash
printf '%s\n' "\$*" >"$work/mdl-$b.args"
cat >/dev/null
cp "$work/bin/outcome-full.json" gabo-outcome.toon
cat "$work/bin/report-full.txt"
exit 0
EOF
  chmod +x "$mdl/$b"
done
task "$start" >"$work/mdl/eval-001.json"
for eng in claude codex opencode pi; do
  printf 'runtimes:\n  coder: %s\neval:\n  min_tasks: 1\n' "$eng" >"$work/mdl-$eng.yaml"
  env -u GABO_EVAL_ENGINE_CMD PATH="$mdl:$work/shim:$PATH" \
    bash "$script" run "$work/mdl" --repo "$repo" --head "$head" --config "$work/mdl-$eng.yaml" >"$work/mdl-$eng.out" 2>&1
done
if grep -qx -- "--model haiku" "$work/mdl-claude.args" 2>/dev/null || grep -q -- "--model haiku" "$work/mdl-claude.args" 2>/dev/null; then
  ok "T38 claude is started with --model haiku (the configured model)"
else
  bad "T38 claude is started with --model haiku (args: $(cat "$work/mdl-claude.args" 2>/dev/null))"
fi
if grep -q -- "-m gpt-6-luna" "$work/mdl-codex.args" 2>/dev/null; then
  ok "T38 codex is started with -m gpt-6-luna"
else
  bad "T38 codex is started with -m gpt-6-luna (args: $(cat "$work/mdl-codex.args" 2>/dev/null))"
fi
if grep -q -- "--provider opencode-go --model deepseek-v4.1-flash" "$work/mdl-pi.args" 2>/dev/null; then
  ok "T38 pi is started with --provider opencode-go --model deepseek-v4.1-flash"
else
  bad "T38 pi is started with --provider opencode-go --model deepseek-v4.1-flash (args: $(cat "$work/mdl-pi.args" 2>/dev/null))"
fi
if grep -q -- "--model opencode-go/deepseek-v4.1-flash" "$work/mdl-opencode.args" 2>/dev/null; then
  ok "T38 opencode is started with --model opencode-go/deepseek-v4.1-flash"
else
  bad "T38 opencode is started with --model opencode-go/deepseek-v4.1-flash (args: $(cat "$work/mdl-opencode.args" 2>/dev/null))"
fi
if grep -q "engine codex, model gpt-6-luna" "$work/mdl-codex.out" && grep -q "effort default" "$work/mdl-codex.out"; then
  ok "T38 the codex run line names engine, model, provider and effort as passed"
else
  bad "T38 the codex run line names engine, model, provider and effort as passed"
fi
if grep -q "engine pi, model deepseek-v4.1-flash, provider opencode-go" "$work/mdl-pi.out"; then
  ok "T38 the pi run line names the model and provider as passed"
else
  bad "T38 the pi run line names the model and provider as passed"
fi
rm -f "$repo/gabo.yaml" "$repo/gabo.local.yaml"

# opencode's temporary HOME holds only its two login files
ocH="$work/ochome"
mkdir -p "$ocH/.local/share/opencode" "$ocH/.config/opencode" "$work/ocl-bin"
for f in account.json mcp-auth.json kv.json; do printf 'x\n' >"$ocH/.local/share/opencode/$f"; done
printf '{}\n' >"$ocH/.config/opencode/opencode.json"
cat >"$work/ocl-bin/opencode" <<EOF
#!/usr/bin/env bash
find "\$HOME" -type f | sort >"$work/oc.files"
cat >/dev/null
exit 0
EOF
chmod +x "$work/ocl-bin/opencode"
env -u GABO_EVAL_ENGINE_CMD HOME="$ocH" PATH="$work/ocl-bin:$work/shim:$PATH" \
  bash "$script" run "$work/mdl" --repo "$repo" --head "$head" --config "$work/mdl-opencode.yaml" >/dev/null 2>&1
if grep -q "/.local/share/opencode/account.json" "$work/oc.files" 2>/dev/null && grep -q "/.local/share/opencode/mcp-auth.json" "$work/oc.files" 2>/dev/null; then
  ok "T38 opencode's HOME holds its account.json and mcp-auth.json"
else
  bad "T38 opencode's HOME holds its account.json and mcp-auth.json ($(tr '\n' ' ' <"$work/oc.files" 2>/dev/null))"
fi
if grep -q "kv.json\|opencode.json" "$work/oc.files" 2>/dev/null; then
  bad "T38 opencode's HOME holds no other owner file (found: $(grep 'kv.json\|opencode.json' "$work/oc.files"))"
else
  ok "T38 opencode's HOME holds no other owner file"
fi


# --- T38 round 4: the task-mode line warns about the .gitignore entry and the report labels ---
if grep -q "already counts as present" "$work/mdl-claude.prompt" 2>/dev/null || grep -q "already counts as present" "$work/t38-claude.prompt" 2>/dev/null; then
  ok "T38 the task-mode line says a leading-slash .gitignore entry already counts as present"
else
  bad "T38 the task-mode line says a leading-slash .gitignore entry already counts as present"
fi

# --- #1283: the check step runs as in CI, and the start tree is a git repository ---

# A gabo stand-in for gabo check: the reviewer link is user-level, so the real
# check fails it outside CI and passes it under CI (links.go skips it there).
mkdir -p "$work/check-bin"
cat >"$work/check-bin/gabo" <<'GABO'
#!/usr/bin/env bash
[[ "$1" == check ]] || exit 0
[[ -n "$CI" ]] && { echo "gabo check: reviewer link not checked in CI"; exit 0; }
echo "reviewer link $HOME/.claude/skills/gabo-reviewer missing"
exit 1
GABO
chmod +x "$work/check-bin/gabo"

e="$work/ci-check/evals"
mkdir -p "$e"
task "$start" | jq '.outcome_checks = ["gabo check"]' >"$e/eval-001.json"
out="$(unset CI; export PATH="$work/check-bin:$PATH"; run_eval ci-check "$e" "$cfg_coder")"
code=$?
has "1283 a check that calls gabo check passes without a reviewer link, as in CI" "$code" 0 \
  "task eval-001: pass (1 of 1 runs)" "$out"

# The scratch tree is a git repository of one commit: the copied start tree, with
# a fixed author and dates, unsigned. The head configuration stays uncommitted, so
# the checks still see the head's files.
e="$work/start-tree/evals"
mkdir -p "$e"
task "$start" | jq '.outcome_checks = ["git rev-parse HEAD >/dev/null", "[ \"$(git show HEAD:AGENTS.md)\" = \"rule: old\" ]", "[ \"$(git log -1 --format=%an:%ae:%at:%ct)\" = \"gabo-eval:eval@example.invalid:1767225600:1767225600\" ]", "[ \"$(git log -1 --format=%G?)\" = N ]", "grep -qx \"rule: new\" AGENTS.md", "grep -qx a src/app.txt", "grep -qx done out.txt"]' >"$e/eval-001.json"
out="$(run_eval start-tree "$e" "$cfg_coder")"
code=$?
has "1283 the scratch tree is a git repository and git rev-parse HEAD works" "$code" 0 \
  "task eval-001: pass (1 of 1 runs)" "$out"
has "1283 the start commit holds the start tree, and the outcome checks still see the head files" "$code" 0 \
  "check: [ \"\$(git show HEAD:AGENTS.md)\" = \"rule: old\" ]: pass (exit 0)" "$out"

# No template hook is copied into the scratch repository, and none runs on its commit.
mkdir -p "$work/tpl/hooks"
printf '#!/bin/sh\nexit 1\n' >"$work/tpl/hooks/pre-commit"
chmod +x "$work/tpl/hooks/pre-commit"
e="$work/hooks/evals"
mkdir -p "$e"
task "$start" | jq '.outcome_checks = ["git rev-parse HEAD >/dev/null", "test ! -e .git/hooks/pre-commit"]' >"$e/eval-001.json"
out="$(export GIT_TEMPLATE_DIR="$work/tpl"; run_eval hooks "$e" "$cfg_coder")"
code=$?
has "1283 the start commit is made with no template hook copied or run" "$code" 0 \
  "task eval-001: pass (1 of 1 runs)" "$out"

# --- T47 (#1285): the start tree keeps every file of the start commit ---

# The start commit tracks ignored.txt although its .gitignore names it (force-added),
# and the user's global excludesFile names every .txt file. The scratch commit must
# hold both files, so the outcome checks see the same start tree the coder had.
printf 'ignored.txt\n' >"$repo/.gitignore"
printf 'kept\n' >"$repo/ignored.txt"
gitc "$repo" add -A
gitc "$repo" add -f ignored.txt
gitc "$repo" commit -q -m "chore: start commit with a gitignored tracked file"
ignored_start="$(gitc "$repo" rev-parse HEAD)"
printf '*.txt\n' >"$work/global-excludes"
printf '[core]\n\texcludesFile = %s\n' "$work/global-excludes" >"$work/global-gitconfig"
e="$work/ignored-start/evals"
mkdir -p "$e"
task "$ignored_start" | jq '.outcome_checks = ["[ \"$(git show HEAD:ignored.txt)\" = kept ]", "[ \"$(git show HEAD:src/app.txt)\" = b ]"]' >"$e/eval-001.json"
out="$(export GIT_CONFIG_GLOBAL="$work/global-gitconfig"; run_eval ignored-start "$e" "$cfg_coder")"
code=$?
has "T47 a gitignored tracked file and every file under a global excludesFile stay in the start commit" "$code" 0 \
  "task eval-001: pass (1 of 1 runs)" "$out"

# The check step runs with CI=1 for every outcome check, as the reviewer runs its checks
# with CI=true: the baseline and the reviewer see the same environment (kept on purpose).
e="$work/ci-pin/evals"
mkdir -p "$e"
task "$start" | jq '.outcome_checks = ["[ \"$CI\" = 1 ]"]' >"$e/eval-001.json"
out="$(unset CI; run_eval ci-pin "$e" "$cfg_coder")"
code=$?
has "T47 every outcome check runs with CI=1, as the reviewer runs its checks" "$code" 0 \
  "task eval-001: pass (1 of 1 runs)" "$out"

# --- T40 (0041/S6): the coder's gabo is the head build, the gate reads gabo-outcome.toon, the prompt states the no-PR rule ---
e="$work/t40/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
mkdir -p "$work/head-bin"
cp "$work/shim/gabo" "$work/head-bin/gabo"
out="$(GABO_EVAL_GABO="$work/head-bin/gabo" run_eval t40-path "$e" "$cfg_coder")"
code=$?
seen="$(sed -n 's/.* gabo=\([^ ]*\) .*/\1/p' "$work/t40-path.runs" 2>/dev/null | head -1)"
if [[ -n "$seen" && "$(readlink -f "$seen" 2>/dev/null)" == "$(readlink -f "$work/head-bin/gabo")" ]]; then
  ok "T40 the coder's gabo resolves to GABO_EVAL_GABO (the head build first on PATH)"
else
  bad "T40 the coder's gabo resolves to GABO_EVAL_GABO (saw: ${seen:-none})"
fi
has "T40 the run with the head build passes" "$code" 0 "task eval-001: pass (1 of 1 runs)" "$out"

out="$(FAKE_OUTCOME=none run_eval t40-noobject "$e" "$cfg_coder")"
code=$?
has "T40 the gate reads gabo-outcome.toon: no object reads fail: outcome object missing (gabo-outcome.toon)" "$code" 1 \
  "run 1: fail: outcome object missing (gabo-outcome.toon)" "$out"

# The task-mode line names the TOON file and states the no-PR rule of T38 (an eval case has no pull request).
printf '%s\n' '#!/usr/bin/env bash' 'cat >"$FAKE_PROMPT"' 'cp "$FAKE_OUTCOME_SRC" gabo-outcome.toon' 'exit 0' >"$work/bin/prompt-engine"
chmod +x "$work/bin/prompt-engine"
out="$(FAKE_PROMPT="$work/t40-prompt.txt" FAKE_OUTCOME_SRC="$work/bin/outcome-full.json" GABO_EVAL_ENGINE_CMD="$work/bin/prompt-engine" \
  PATH="$work/shim:$PATH" bash "$script" run "$e" --repo "$repo" --head "$head" --config "$cfg_coder" 2>&1)"
code=$?
if grep -Fq 'gabo-outcome.toon' "$work/t40-prompt.txt" 2>/dev/null && grep -Fq 'no pull request' "$work/t40-prompt.txt" 2>/dev/null \
  && grep -Fq 'pr null' "$work/t40-prompt.txt" 2>/dev/null && grep -Fq 'no_pr' "$work/t40-prompt.txt" 2>/dev/null; then
  ok "T40 the task-mode line names gabo-outcome.toon and states the no-PR rule (pr null, status HANDED, no_pr)"
else
  bad "T40 the task-mode line names gabo-outcome.toon and states the no-PR rule (exit $code)"
fi

# R3-001 (0041/S6): a GABO_EVAL_GABO that is not one executable refuses the run and never falls back to gabo on PATH.
e="$work/t40-refuse/evals"
mkdir -p "$e"
task "$start" >"$e/eval-001.json"
out="$(GABO_EVAL_GABO="gabo --version" run_eval t40-refuse "$e" "$cfg_coder")"
code=$?
if [[ "$code" == 1 ]] && grep -Fq "refused GABO_EVAL_GABO: 'gabo --version'" <<<"$out" && [[ ! -e "$work/t40-refuse.runs" ]]; then
  ok "T40 a GABO_EVAL_GABO that is not one executable refuses the run before any engine starts"
else
  bad "T40 a GABO_EVAL_GABO that is not one executable refuses the run before any engine starts (exit $code)"
  sed 's/^/      | /' <<<"$out"
fi


# T4 (intent 0049 S2, S9, S11; plan T4): eval-run.sh case runs one skill case in a
# scratch copy of its fixture project. The answer file is never copied there, a case
# with no acceptance record, no fixture or no check is refused before any engine starts.
cr="$work/case-repo"
mkdir -p "$cr/evals/fixtures/t4/one/src" "$cr/evals/skills/gabo-eval-runner" "$cr/evals/fixtures/t4/linked"
printf 'a\n' >"$cr/evals/fixtures/t4/one/src/app.txt"
printf 'ANSWER-SECRET-T4\n' >"$cr/evals/fixtures/t4/one/answer.txt"
ln -s "$cr/evals/fixtures/t4/one/answer.txt" "$cr/evals/fixtures/t4/linked/answer-link.txt"
t4_base='{"id":"skill-t4-001","skill":"gabo-eval-runner","task_input":"Do the task in this project.","fixture":"evals/fixtures/t4/one","answer":"evals/fixtures/t4/one/answer.txt","outcome_checks":["grep -qx done out.txt","test ! -e answer.txt","! grep -rq ANSWER-SECRET-T4 ."],"acceptance":{"accepted_by":"owner","accepted_on":"2026-12-31"}}'
t4_case() { # t4_case <name> <jq filter>: a case file from the base case with the filter applied
  local f="$cr/evals/skills/gabo-eval-runner/$1.json"
  jq "$2" <<<"$t4_base" >"$f"
  printf '%s\n' "$f"
}
t4_run() { # t4_run <name> <case file>: the case command with the fake engine and the gh shim first on PATH
  local name="$1" f="$2"
  FAKE_COUNT="$work/$name.count" FAKE_RUNS="$work/$name.runs" FAKE_FAIL_RUN="${T4_FAIL:-0}" FAKE_CAP_RUN="${T4_CAP:-0}" FAKE_OUTCOME=none \
    GH_ENTERPRISE_TOKEN=ghe-secret GITHUB_ENTERPRISE_TOKEN=ghe-secret SSH_AUTH_SOCK=/tmp/agent.sock \
    GH_TOKEN=gh-secret GITHUB_TOKEN=gh-secret \
    GABO_EVAL_ENGINE_CMD="$fake" PATH="$work/shim:$PATH" \
    bash "$script" case "$f" --repo "$cr" --config "${T4_CFG:-$cfg_coder}" 2>&1
}

ok_case="$(t4_case t4-pass '.')"
out="$(t4_run t4-pass "$ok_case")"
code=$?
has "T4 case: each outcome check prints one line with its result" "$code" 0 "check: grep -qx done out.txt: pass (exit 0)" "$out"
has "T4 case: the verdict line names the case and the engine" "$code" 0 "case skill-t4-001 on claude: pass" "$out"
has "T4 case: the scratch path is printed so the output is kept" "$code" 0 "scratch: " "$out"
if [[ "$(cat "$work/t4-pass.count" 2>/dev/null)" == 1 ]] && grep -Fq "token=unset/unset" "$work/t4-pass.runs" && grep -Fq "ssh=unset" "$work/t4-pass.runs"; then
  ok "T4 case: the engine runs once and sees no GitHub token or SSH agent"
else
  bad "T4 case: the engine runs once and sees no GitHub token or SSH agent"
  sed 's/^/      | /' "$work/t4-pass.runs" 2>/dev/null
fi
t4_scratch="$(sed -n 's/^scratch: //p' <<<"$out")"
if [[ -n "$t4_scratch" && -z "$(find "$t4_scratch" \( -name answer.txt -o -name ".claude.json" \) 2>/dev/null)" ]]; then
  ok "T4 case: the answer file is not in the scratch project and no login file is kept there"
else
  bad "T4 case: the answer file is not in the scratch project and no login file is kept there"
fi

out="$(T4_FAIL=1 t4_run t4-fail "$ok_case")"
code=$?
has "T4 case: a failing check prints fail with its exit code and the case fails" "$code" 1 "case skill-t4-001 on claude: fail: check grep -qx done out.txt failed (exit 1)" "$out"
has "T4 case: the failing check line keeps its exit code" "$code" 1 "check: grep -qx done out.txt: fail (exit 1)" "$out"

for spec in \
  "t4-noacc|del(.acceptance)|no acceptance record" \
  "t4-nullacc|.acceptance=null|no acceptance record" \
  "t4-nofix|del(.fixture)|missing fixture" \
  "t4-nofixdir|.fixture=\"evals/fixtures/t4/none\"|fixture evals/fixtures/t4/none is not a directory" \
  "t4-nochk|.outcome_checks=[]|missing outcome_checks" \
  "t4-blankchk|.outcome_checks=[\" \"]|missing outcome_checks" \
  "t4-link|.fixture=\"evals/fixtures/t4/linked\"|fixture holds a symbolic link" \
  "t4-noans|.answer=\"evals/answers/none.txt\"|answer file missing" \
  "t4-blankacc|.acceptance.accepted_by=\"\"|no acceptance record" \
  "t4-secret|.task_input=\"token sk-abcdefghijklmnopqrstuvwx\"|token or key pattern"; do
  IFS='|' read -r name filter reason <<<"$spec"
  f="$(t4_case "$name" "$filter")"
  out="$(t4_run "$name" "$f")"
  code=$?
  if [[ "$code" == 1 ]] && grep -Fq "refused $f: $reason" <<<"$out" && [[ ! -e "$work/$name.count" ]]; then
    ok "T4 case refused before any engine starts: $reason"
  else
    bad "T4 case refused before any engine starts: $reason (exit $code)"
    sed 's/^/      | /' <<<"$out"
  fi
done

# A case runs with the model of the role that loads its skill (final run of intent 0048, row V7).
cp "$(git -C "$here" rev-parse --show-toplevel)/gabo.yaml" "$cr/gabo.yaml"
printf 'models:\n  claude:\n    coder: haiku\n    pm: sonnet\n' >"$cr/gabo.local.yaml"
for pair in gabo-pm:pm:sonnet gabo-coder:coder:haiku gabo-final-run:coder:haiku gabo-cycle:assistant:default gabo-standards:assistant:default gabo-status-setting:assistant:default gabo-review-rubric:reviewer:sonnet; do
  IFS=: read -r rs rr rm <<<"$pair"
  out="$(t4_run ok "$(t4_case "role-$rs" ".skill=\"$rs\"")")"; code=$?
  has "case: $rs runs as the role $rr with the model $rm" "$code" 0 "engine claude, role $rr, model $rm" "$out"
done
rm -f "$cr/gabo.yaml" "$cr/gabo.local.yaml"

# T44 (intent 0049 S11): eval-run.sh case gives the engine and the outcome checks no
# DISPLAY, WAYLAND_DISPLAY or DBUS_SESSION_BUS_ADDRESS, so no case opens a window.
t44_case="$cr/evals/skills/gabo-eval-runner/t44-display.json"
jq '.outcome_checks=["test -z \"$(env | grep -E \"^(DISPLAY|WAYLAND_DISPLAY|DBUS_SESSION_BUS_ADDRESS)=\")\""]' <<<"$t4_base" >"$t44_case"
t44_engine="$work/t44-engine.sh"
printf '%s\n' '#!/usr/bin/env bash' 'printf "display=%s wayland=%s bus=%s\n" "${DISPLAY-unset}" "${WAYLAND_DISPLAY-unset}" "${DBUS_SESSION_BUS_ADDRESS-unset}" >"$T44_LOG"' >"$t44_engine"
t44_out="$(DISPLAY=:44 WAYLAND_DISPLAY=wayland-44 DBUS_SESSION_BUS_ADDRESS=unix:path=/tmp/t44 T44_LOG="$work/t44-engine.log" \
  GABO_EVAL_ENGINE_CMD="bash $t44_engine" PATH="$work/shim:$PATH" \
  bash "$script" case "$t44_case" --repo "$cr" --config "${T4_CFG:-$cfg_coder}" 2>&1)"
t44_code=$?
if [[ "$t44_code" == 0 ]] && grep -Fxq "display=unset wayland=unset bus=unset" "$work/t44-engine.log" 2>/dev/null; then
  ok "T44 case: the engine runs with no DISPLAY, WAYLAND_DISPLAY or DBUS_SESSION_BUS_ADDRESS"
else
  bad "T44 case: the engine runs with no DISPLAY, WAYLAND_DISPLAY or DBUS_SESSION_BUS_ADDRESS (exit $t44_code)"
  sed 's/^/      | /' <<<"$t44_out"
fi
if [[ "$t44_code" == 0 ]] && grep -Fq "check: test -z" <<<"$t44_out" && grep -Fq ": pass (exit 0)" <<<"$t44_out"; then
  ok "T44 case: the outcome checks run with no display variable"
else
  bad "T44 case: the outcome checks run with no display variable (exit $t44_code)"
  sed 's/^/      | /' <<<"$t44_out"
fi

# A turn cap of eval.cap.turns_per_task_run that the engine reaches (claude prints its
# max-turns line) reads not run: cap, the checks are not run, and the exit is 3, never fail.
out="$(T4_CFG="$cfg_turn_cap" T4_CAP=1 t4_run t4-cut "$ok_case")"
code=$?
has "T4 case: a turn cap the engine reaches reads not run, never fail" "$code" 3 "case skill-t4-001 on claude: not run: cap eval.cap.turns_per_task_run" "$out"
has "T4 case: the checks of a cut case are not run" "$code" 3 "check: grep -qx done out.txt: not run (cap eval.cap.turns_per_task_run)" "$out"
has "T4 case: a fake engine command is named in the verdict line" 0 0 "fake engine command GABO_EVAL_ENGINE_CMD" "$(t4_run t4-label "$ok_case")"

# The login files the engine gets are copied from HOME and removed with the checks: none is kept in scratch.
mkdir -p "$work/t4-home"
printf '{}\n' >"$work/t4-home/.claude.json"
out="$(export HOME="$work/t4-home"; t4_run t4-login "$ok_case")"
code=$?
t4_scratch="$(sed -n 's/^scratch: //p' <<<"$out")"
if [[ "$code" == 0 && -n "$t4_scratch" && -z "$(find "$t4_scratch" -name ".claude.json" 2>/dev/null)" ]]; then
  ok "T4 case: the owner's login copy is removed from scratch with the checks"
else
  bad "T4 case: the owner's login copy is removed from scratch with the checks (exit $code)"
  sed 's/^/      | /' <<<"$out"
fi

out="$(export GABO_EVAL_GABO="gabo --version"; t4_run t4-gabo "$ok_case")"
code=$?
if [[ "$code" == 1 ]] && grep -Fq "refused GABO_EVAL_GABO: 'gabo --version'" <<<"$out" && [[ ! -e "$work/t4-gabo.count" ]]; then
  ok "T4 case: a GABO_EVAL_GABO that is not one executable refuses the case before any engine starts"
else
  bad "T4 case: a GABO_EVAL_GABO that is not one executable refuses the case before any engine starts (exit $code)"
  sed 's/^/      | /' <<<"$out"
fi

out="$(bash "$script" case "$ok_case" --repo "$cr" --config "$cfg_coder" --bogus 2>&1)"
code=$?
has "T4 case: bad usage exits 2" "$code" 2 "usage: eval-run.sh case" "$out"


# Review round 3 (T4): the outcome checks get the engine's environment (no GitHub token, no SSH agent,
# GH_CONFIG_DIR at the scratch folder); a failing mktemp refuses at once; an interrupt removes the login copies.
mkdir -p "$cr/evals/fixtures/t4/env"
printf '%s\n' 'printf "GH_TOKEN=[%s] GITHUB_TOKEN=[%s] GH_ENTERPRISE_TOKEN=[%s] GITHUB_ENTERPRISE_TOKEN=[%s] SSH_AUTH_SOCK=[%s]\n" "$GH_TOKEN" "$GITHUB_TOKEN" "$GH_ENTERPRISE_TOKEN" "$GITHUB_ENTERPRISE_TOKEN" "$SSH_AUTH_SOCK"' 'printf "GH_CONFIG_DIR=[%s]\n" "$GH_CONFIG_DIR"' >"$cr/evals/fixtures/t4/env/envcheck.sh"
ec_case="$(t4_case t4-envchk '.fixture="evals/fixtures/t4/env" | .outcome_checks=["bash envcheck.sh"] | del(.answer)')"
out="$(t4_run t4-envchk "$ec_case")"
code=$?
ecl="$(sed -n 's/^checks log: //p' <<<"$out")"
if [[ "$code" == 0 && -n "$ecl" ]] && grep -Fq 'GH_TOKEN=[] GITHUB_TOKEN=[] GH_ENTERPRISE_TOKEN=[] GITHUB_ENTERPRISE_TOKEN=[] SSH_AUTH_SOCK=[]' "$ecl" && grep -Eq 'GH_CONFIG_DIR=\[[^]]*/gh-config\]' "$ecl"; then
  ok "T4 case: the outcome checks see no GitHub token or SSH agent, and GH_CONFIG_DIR is the scratch folder"
else
  bad "T4 case: the outcome checks see no GitHub token or SSH agent, and GH_CONFIG_DIR is the scratch folder (exit $code)"
  sed 's/^/      | /' "$ecl" 2>/dev/null
fi

out="$(export TMPDIR=/nonexistent-t4-dir/x; t4_run t4-tmp "$ok_case")"
code=$?
if [[ "$code" == 1 ]] && grep -Fq "scratch directory could not be made" <<<"$out" && [[ ! -e "$work/t4-tmp.count" ]]; then
  ok "T4 case: an invalid TMPDIR refuses at once, before any engine starts"
else
  bad "T4 case: an invalid TMPDIR refuses at once, before any engine starts (exit $code)"
  sed 's/^/      | /' <<<"$out"
fi

t4_int_home="$work/t4-int-home"
mkdir -p "$t4_int_home"
printf '{}\n' >"$t4_int_home/.claude.json"
rm -f "$work/t4-int.started"
env HOME="$t4_int_home" GABO_EVAL_ENGINE_CMD="touch $work/t4-int.started; sleep 3" PATH="$work/shim:$PATH" \
  bash "$script" case "$ok_case" --repo "$cr" --config "$cfg_coder" >"$work/t4-int.out" 2>&1 &
t4_int_pid=$!
for _ in $(seq 100); do [[ -e "$work/t4-int.started" ]] && break; sleep 0.1; done
kill -TERM "$t4_int_pid" 2>/dev/null
wait "$t4_int_pid" 2>/dev/null
if [[ -e "$work/t4-int.started" && -z "$(find "$work/tmp" -name .claude.json 2>/dev/null)" ]]; then
  ok "T4 case: an interrupt removes the engine's login copies from scratch"
else
  bad "T4 case: an interrupt removes the engine's login copies from scratch"
  find "$work/tmp" -name .claude.json 2>/dev/null | sed 's/^/      | /'
fi

# --- T42 (intent 0049 S9, S11; issue #1662) ---------------------------------
# case takes --engine as run does: a session config names no engine, so --engine is
# needed; an unknown engine is refused before any engine starts; --engine is not
# refused by a config that names a real engine.
cfg_session="$work/session.yaml"
printf 'runtimes:\n  coder: session\neval:\n  min_tasks: 1\n' >"$cfg_session"
t42_case() { # t42_case <name> <config> [engine args...]: the case command with the fake engine
  local name="$1" cfg="$2"
  shift 2
  FAKE_COUNT="$work/$name.count" FAKE_RUNS="$work/$name.runs" FAKE_FAIL_RUN=0 FAKE_CAP_RUN=0 FAKE_OUTCOME=none \
    GH_TOKEN=gh-secret GITHUB_TOKEN=gh-secret SSH_AUTH_SOCK=/tmp/agent.sock \
    GABO_EVAL_ENGINE_CMD="$fake" PATH="$work/shim:$PATH" \
    bash "$script" case "$ok_case" --repo "$cr" --config "$cfg" "$@" 2>&1
}
out="$(t42_case t42-sess-claude "$cfg_session" --engine claude)"
code=$?
has "T42 case: a session config runs the case with --engine claude" "$code" 0 "case skill-t4-001 on claude: pass" "$out"
out="$(t42_case t42-sess-none "$cfg_session")"
code=$?
if [[ "$code" == 1 ]] && grep -Fq -- "--engine" <<<"$out" && [[ ! -e "$work/t42-sess-none.count" ]]; then
  ok "T42 case: a session config without --engine is refused before any engine starts, naming --engine"
else
  bad "T42 case: a session config without --engine is refused before any engine starts, naming --engine (exit $code)"
  sed 's/^/      | /' <<<"$out"
fi
out="$(t42_case t42-sess-bad "$cfg_session" --engine gemini)"
code=$?
if [[ "$code" == 1 ]] && grep -Fq "refused --engine: gemini" <<<"$out" && [[ ! -e "$work/t42-sess-bad.count" ]]; then
  ok "T42 case: an unknown --engine is refused before any engine starts"
else
  bad "T42 case: an unknown --engine is refused before any engine starts (exit $code)"
  sed 's/^/      | /' <<<"$out"
fi
out="$(t42_case t42-cod "$cfg_coder" --engine codex)"
code=$?
has "T42 case: --engine codex runs the case on codex whatever runtimes.coder says" "$code" 0 "case skill-t4-001 on codex: pass" "$out"

# run: an outcome check sees no GitHub token or SSH agent, and GH_CONFIG_DIR is the scratch folder.
e="$work/t42-env/evals"
mkdir -p "$e"
task "$start" | jq --arg c "env | grep -E '^(GH_TOKEN|GITHUB_TOKEN|GH_ENTERPRISE_TOKEN|GITHUB_ENTERPRISE_TOKEN|SSH_AUTH_SOCK|GH_CONFIG_DIR)=' >envcheck.txt; true" \
  '.outcome_checks = [$c]' >"$e/eval-001.json"
out="$(run_eval t42-env "$e" "$cfg_coder")"
code=$?
t42_scr="$(sed -n 's/.*(scratch \([^;)]*\).*/\1/p' <<<"$out" | head -1)"
t42_env="$t42_scr/tree/envcheck.txt"
if [[ "$code" == 0 ]] && [[ -f "$t42_env" ]] && ! grep -Eq '^(GH_TOKEN|GITHUB_TOKEN|GH_ENTERPRISE_TOKEN|GITHUB_ENTERPRISE_TOKEN|SSH_AUTH_SOCK)=' "$t42_env" && grep -Eq '^GH_CONFIG_DIR=.*/gh-config$' "$t42_env"; then
  ok "T42 run: an outcome check sees no GitHub token or SSH agent, and GH_CONFIG_DIR is the scratch folder"
else
  bad "T42 run: an outcome check sees no GitHub token or SSH agent, and GH_CONFIG_DIR is the scratch folder (exit $code)"
  sed 's/^/      | /' "$t42_env" 2>/dev/null
  sed 's/^/      | /' <<<"$out"
fi

# run: an invalid TMPDIR refuses the run before any engine starts.
out="$(export TMPDIR=/nonexistent-t42-dir/x; run_eval t42-tmp "$e" "$cfg_coder")"
code=$?
if [[ "$code" == 1 ]] && grep -Fq "scratch directory could not be made" <<<"$out" && [[ ! -e "$work/t42-tmp.count" ]]; then
  ok "T42 run: an invalid TMPDIR refuses the run before any engine starts"
else
  bad "T42 run: an invalid TMPDIR refuses the run before any engine starts (exit $code)"
  sed 's/^/      | /' <<<"$out"
fi

# run: an interrupt removes the engine's login copies from scratch.
t42_int_home="$work/t42-int-home"
mkdir -p "$t42_int_home"
printf '{}\n' >"$t42_int_home/.claude.json"
rm -f "$work/t42-int.started"
env HOME="$t42_int_home" GABO_EVAL_ENGINE_CMD="touch $work/t42-int.started; sleep 3" PATH="$work/shim:$PATH" \
  bash "$script" run "$e" --repo "$repo" --head "$head" --config "$cfg_coder" >"$work/t42-int.out" 2>&1 &
t42_int_pid=$!
for _ in $(seq 100); do [[ -e "$work/t42-int.started" ]] && break; sleep 0.1; done
kill -TERM "$t42_int_pid" 2>/dev/null
wait "$t42_int_pid" 2>/dev/null
if [[ -e "$work/t42-int.started" && -z "$(find "$work/tmp" -path '*gabo-eval-run.*' -name .claude.json 2>/dev/null)" ]]; then
  ok "T42 run: an interrupt removes the engine's login copies from scratch"
else
  bad "T42 run: an interrupt removes the engine's login copies from scratch"
  find "$work/tmp" -path '*gabo-eval-run.*' -name .claude.json 2>/dev/null | sed 's/^/      | /'
fi

# A failed mktemp once left the scratch path empty, so the clean-up ran chmod -R and rm -rf on
# /home. The two commands are fakes here: they only write down what they were asked to do.
e="$work/noscratch/evals"
mkdir -p "$e" "$work/noscratch/home"
task "$start" >"$e/eval-001.json"
for c in chmod rm; do
  printf '#!/bin/sh\necho "%s $*" >>"%s"\n' "$c" "$work/noscratch/asked" >"$work/shim/$c"
  chmod +x "$work/shim/$c"
done
out="$(export HOME="$work/noscratch/home" TMPDIR="$work/noscratch/missing"; run_eval noscratch "$e" "$cfg_coder")"
code=$?
rm -f "$work/shim/chmod" "$work/shim/rm"
if [[ "$code" == 1 ]] && grep -Fq "scratch directory could not be made" <<<"$out" && [[ ! -e "$work/noscratch.count" ]] &&
  ! grep -Eq ' /(home|tree|gh-config)(/|$)' "$work/noscratch/asked" 2>/dev/null; then
  ok "an invalid TMPDIR refuses the run before any engine starts and cleans no path outside scratch"
else
  bad "an invalid TMPDIR refuses the run before any engine starts and cleans no path outside scratch (exit $code)"
  sed 's/^/      | /' "$work/noscratch/asked" 2>/dev/null
  sed 's/^/      | /' <<<"$out"
fi

echo "passes: $passes failures: $failures"
[[ "$failures" == 0 ]]
