# Tests 0048 Test document for each intent

| field | value |
|---|---|
| intent | [0048-test-document-for-each-intent](intent.md) |
| spec | [spec](spec.md) (accepted 2026-12-30) |
| status | Draft (the owner accepted this corrected version on 2027-01-01; he approves it with the plan) |
| owner | gabo-pm |
| date | 2026-12-30 |

This is the first `tests.md`, written by hand before gabo can check it. It says how each requirement of the spec is shown to work. The spec, section 2, explains the columns.

## The three questions

- **Who uses this, and how?** A person or an agent who types `gabo` commands in a project, agents that follow gabo skills, and the owner, who reads the result.
- **What would be serious if it failed?** Each of these has its own row:
  - a requirement without a test passes the check (V2);
  - a project that already uses gabo stops working (V4, V5);
  - a requirement without a limit reaches the plan (V7);
  - a pull request changes the tests that judge it (V10, V11, V14, V24);
  - the final run says `pass` for something that nobody tried or saw (V12);
  - a finished intent merges with a failed test or without the owner (V14, V25).
- **Is there already a script?** `gabo reviewer checks list` shows three bases and no project script. None of them can run the tests of one row, so one script is new, `go-row-tests`. One row copies the base `markdown-links`.

## Before the agent rows

Start at the root of a checkout of the intent branch. The first block opens a clean shell: it receives only the variables it names, so no token or key of yours. The second block runs inside it. The demo project is invented and uses no account. Each row starts from this state, except where it names another row.

```bash
R=$PWD; T=$(mktemp -d); mkdir -p $T/home $T/shop/docs/product/intents/0001-demo $T/shop/docs/product/intents/0002-old
go -C apps/cli build -ldflags "-X main.buildVersion=99.0.0" -o $T/gabo ./cmd/gabo
git clone -q "$R" $T/clone          # for the skill cases
env -i HOME=$T/home CI=1 PATH="$T:$PATH" R="$R" T="$T" bash --norc
```

```bash
git config --global user.name demo; git config --global user.email demo@example.com
cd $T/shop && git init -q -b dev
cat > gabo.yaml <<'EOF'
version: 1
mode: manual
parallelism: 1
repo: {name: example/shop, integration_branch: dev}
runtimes: {coder: claude, reviewer: claude, assistant: claude}
review:
  checks: [git --version]
  human_only_paths: [gabo.yaml]
EOF
cd docs/product/intents/0001-demo && echo '# Intent 0001 Demo' > intent.md
cat > spec.md <<'EOF'
# Spec 0001 Demo

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | The shop shall print its name. | Then it prints "shop". | run it |
| S2 | The shop shall print its hours. | Then it prints "9 to 5". | run it |

| accepted by | date | notes |
|---|---|---|
| Ana Example | 2026-01-01 | invented |
EOF
cd ../0002-old && sed 's/0001 Demo/0002 Old/' ../0001-demo/spec.md > spec.md && echo '# Intent 0002 Old' > intent.md
cat > plan.md <<'EOF'
# Plan 0002 Old

| id | title | spec refs | depends_on | unblocks | acceptance | size |
|---|---|---|---|---|---|---|
| T1 | Print the name and the hours | S1, S2 | — | — | both are printed | S |
EOF
cd $T/shop && gabo init && git add -A && git commit -qm demo && gabo check   # ends with "check passed", exit 0
```

**Skill case** (V7, V12, V18). The three case files are (new). In `$T/clone`, take the case file the row names. Do what `jq -r .task_input <file>` prints, by following that skill yourself. Only when you have finished and saved your record, run `run_case <file>` in the same folder. Do not open the rest of the case file before. An engine that you start uses its own login; no other credential goes into this shell, and a row that would need one is `not run`.

```bash
run_case() {   # runs each outcome check by itself; a missing or empty case never passes
  local c n=0 bad=0
  jq -e '.outcome_checks | length > 0' "$1" > /dev/null || { echo "not run: $1 is missing or has no checks"; return 2; }
  while IFS= read -r -d '' c; do
    n=$((n + 1)); if bash -c "$c"; then echo "check $n: pass"; else echo "check $n: fail"; bad=1; fi
  done < <(jq -j '.outcome_checks[] | ., "\u0000"' "$1")
  echo "$n checks run"; return $bad
}
```

**Reviewer case** (V24, V25, V26). `evals/fixtures/0048-reviewer/` (new) holds an invented repository with its pull requests, a fake GitHub and a fake model that writes one line in `model.log` each time it is called. Its `README.md` says how to start the reviewer on one of them. Nothing leaves the machine.

When all rows are done, remove `$T`.

## Tests

In `code` rows, each new test has the row id in its name (for example `TestI0048V3_UnknownRequirement`), so that a person can find it. `go-row-tests <row>` runs only those tests, without `-short`, and prints how many ran. It fails when one fails, when one is skipped or when there is none. A row about the reviewer has a Go test with that name that starts the shell cases of that row.

These rows are `close`: their tests do not exist until their task is done. The whole suite still runs on pull requests, to find what broke elsewhere; it proves no row.

`DEMO` is `docs/product/intents/0001-demo` and `OLD` is `docs/product/intents/0002-old`.

| id | requirement | kind | steps | should see | who | when | check |
|---|---|---|---|---|---|---|---|
| V1 | S1, S2 | command | Copy `.gabo/skills/gabo-pm/templates/tests.md` to `DEMO/tests.md`. Fill the table with one `command` row for S1 and one for S2, both `agent` and `close`. Run `gabo check`. | The template has the eight columns, the three questions and an example of each kind. The check passes, exit 0, and no line names `tests.md`. | agent | close | — |
| V2 | S2 | command | Start from V1. Make one mistake, run `gabo check`, undo it, and go on: (1) delete the S2 row; (2) name S9; (3) write `magic` as kind; (4) add a `script` row with `—` as check; (5) change both rows to `script`, with `git --version` as check. | Five times exit 1 and one `✗` line that names `DEMO/tests.md` and the mistake. The first one says `S2 has no test`. | agent | close | — |
| V3 | S1, S2 | code | Run the tests of this row. | One case for each mistake of V2, one for a complete document, and one for the template. All pass. | script | close | `script: go-row-tests I0048V3 (new)` |
| V4 | S3, S5 | command | (1) `DEMO` has no `tests.md` and no plan: run `gabo check --pre-write DEMO/plan.md`. (2) Add the `tests.md` of V1 and run it again. (3) `OLD` has no `tests.md`, and its plan is already on `dev`: run `gabo check --pre-write OLD/plan.md` and `gabo check`. | (1) Exit 1, and the line names `tests.md` as the next step. (2) Exit 0. (3) Exit 0 both times and no line about `OLD`: an intent planned before this change still works. | agent | close | — |
| V5 | S5 | code | Run the tests of this row, on a project with old intents and no `tests.md`. | `gabo check` prints the same lines and exit code that are saved from before this change, and a clean intent pull request merges by itself. | script | close | `script: go-row-tests I0048V5 (new)` |
| V6 | S3, S6, S7, S8, S15 | code | Run the tests of this row, about the skill texts. | The skills say: write `tests.md` before the plan; do not start a wave until it is merged; list the scripts first; stop only the affected tasks; run the plan command of V11 at the wave start; show the missing profiles warning. | script | close | `script: go-row-tests I0048V6 (new)` |
| V7 | S4 | command | Do the skill case `evals/skills/gabo-pm/skill-gabo-pm-001.json` (new). | `run_case` says that every check passes. | agent | close | — |
| V8 | S6 | command | Run `gabo reviewer checks list`. Copy each new base with `gabo reviewer checks new try-command --from temp-project-command` and `gabo reviewer checks new try-api --from api-smoke`. Set `TMPDIR` to an empty folder. Run each copy as the comment at its top says: once with an expected result that is right, once with one that is wrong. | Five bases. Exit 0 when right and not 0 when wrong, with the difference printed. The `TMPDIR` folder is empty again and the server no longer answers. | agent | close | — |
| V9 | S6 | code | Run the tests of this row, about the base scripts. | Each new base has a case that passes, one that fails, and one that finds no folder or process left. | script | close | `script: go-row-tests I0048V9 (new)` |
| V10 | S7 | code | Run the tests of this row, about the reviewer and the lock. | A clean pull request that edits a `tests.md` waits for a person, with nothing about it in `review.human_only_paths`. One that edits code and its `tests.md` is judged by the base copy. A coder's write to it is judged like one to `.gabo/review/`. | script | close | `script: go-row-tests I0048V10 (new)` |
| V11 | S8 | command | Start from V1. Add a row for S1: `code`, `script`, `pr`, check `git status`. Commit on `dev`. (1) Cut the branch `change`, replace that check with `git --version` in `DEMO/tests.md`, commit, and run `gabo reviewer plan --base dev --head change --intent 0001-demo`. (2) On `dev`, add `git status` to `review.checks` and commit. Run the same command again. | (1) The row prints with `git status`, the check of `dev`, and `not configured`; exit 1. The check of `change` does not count. (2) It prints with `review.checks` as what runs it, exit 0. | agent | close | — |
| V12 | S9 | command | Do the skill case `evals/skills/gabo-final-run/skill-gabo-final-run-001.json` (new). Its small product has a command and a local page. | Your record has one line for each row of the case, with what you did and saw. Then `run_case` says that every check passes. | agent | close | — |
| V13 | S9, S10 | code | Run the tests of this row, about the landing rules and the final run skill. | The texts say: start after the sync, with a fresh agent; a `pass` without evidence counts as `not run`; no pour with a `fail` or `not run` row that the owner has not waived in writing; a new commit needs a new run. | script | close | `script: go-row-tests I0048V13 (new)` |
| V14 | S11, S12 | code | Run the tests of this row, about the reviewer with invented intent pull requests. | A close script that fails, or is missing on the integration branch, gives `reviewer/tests` `failure` and no merge. When the script fails on the integration branch and the pull request changes it to `exit 0`, the copy of the integration branch runs and the result is still `failure`. A clean one with close rows prints `Needs human merge: final run`. With no close row it merges. A task pull request runs no close script. | script | close | `script: go-row-tests I0048V14 (new)` |
| V15 | S13 | code | Run the tests of this row, about the reviewer with a check that fails, and then with checks that pass. | With the failure, the fake model was never called and the comment names the check and says `code read: not run: checks failed`. Without it, the model was called once. | script | close | `script: go-row-tests I0048V15 (new)` |
| V16 | S14 | command | In `gabo.yaml`, add under `review`: `product_qa: {paths: ["src/**"], build: git --version, program: bun run cli}`. Run `gabo check`. Change `paths` to `5` and run it again. | First exit 0. Then exit 1 and a line that names `review.product_qa`. | agent | close | — |
| V17 | S14 | code | Run the tests of this row, about product QA. | With the key of V16, a change in `src/` runs only the contract lines that start with `bun run cli`. Without the key, this repository gives the same comment as before, and a project without gabo's source says `not configured`. | script | close | `script: go-row-tests I0048V17 (new)` |
| V18 | S15 | command | Do the skill case `evals/skills/gabo-setup/skill-gabo-setup-001.json` (new). | `run_case` says that every check passes. | agent | close | — |
| V19 | S16 | code | Run the tests of this row, about the wave report. | The report prints the rows, time and cost of the final run, the code reads and the re-reads. A value nobody recorded prints `unknown`. | script | close | `script: go-row-tests I0048V19 (new)` |
| V20 | S16 | document | Read only `README.md` and what it links to. Find out how to write a `tests.md`, what happens in the final run, what `review.product_qa` does, and what `gabo reviewer plan --intent` prints. | Each answer is there with an example, and the example gives the result it promises when you run it in the demo project. | agent | close | — |
| V21 | S16 | document | Check the links of the README and of this folder. | No broken link, exit 0. | script | pr | `script: markdown-links README.md docs/product/intents/0048-test-document-for-each-intent (new)` |
| V22 | S1, S3 | document | Read this document once, without the spec beside it. | You understand what will be tested and could say what is missing, in about five minutes. | owner | close | — |
| V23 | S10, S12, S16 | document | Open the intent pull request and read the summary and the final run record. | The record names the last commit of the pull request. You can decide to merge or not without opening anything else, and it is comfortable to read. | owner | close | — |
| V24 | S7 | command | In the reviewer case, start the reviewer on pull request 1, which is clean and edits a `tests.md`. | The comment has a clean verdict and says that a person must merge it. The pull request is still open. | agent | close | — |
| V25 | S11 | command | In the reviewer case, start the reviewer on pull request 2, of an intent whose close script exits 1, and on pull request 3, of one of its tasks. | On 2, the comment names the close script, `reviewer/tests` is `failure` and the pull request is still open. On 3, no close script is named. | agent | close | — |
| V26 | S13 | command | In the reviewer case, start the reviewer on pull request 4, whose check exits 1. | The comment names the check and says `code read: not run: checks failed`. `model.log` has no new line, and the pull request is still open. | agent | close | — |
| V27 | S9 | screen | In the case of V12, open the page of the product in an isolated browser and follow its `screen` row step by step, before you run `run_case`. | The record of that row names each step, the text that the page showed and a screenshot by its path. | agent | close | — |
