---
name: gabo-eval-runner
description: "Trigger: eval runner, eval set, evals/*.json, agent eval task, run the eval set, eval pass rate. Validates the agent eval task set and runs its accepted tasks in scratch copies, eval.runs_per_task times."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "1.2"
---
## Activation Contract

Load when a gabo agent proposes, validates or runs the agent eval set of intent 0030. This skill owns the task file format, the set rules and the runner for one run of the set. The CLI gains no command for it (intent 0030 S12); the scripts live in this skill folder. The fixture tests run with no engine: they use a fake engine command, and a real engine is probed only by the intent's own runner probe task.

## Task Set

- The set is `evals/*.json` at the repository root, one JSON object per task, reviewed like code (PD of intent 0030, D2). A baseline and run reports are not tasks and never live there.
- Each task holds these fields:
  - `id`: the task id, lowercase letters, digits and hyphens, for example `eval-001`; unique in the set.
  - `source_issue`: the task issue number the work came from.
  - `source_pr`: the PR number that carried the finished work.
  - `source_wave`: the wave record id the work came from, for example `I0030-20261114T184447Z`.
  - `starting_commit`: the 40-hex commit the coder started from.
  - `task_input`: the task input the coder received, verbatim.
  - `spec_refs`: the S# ids the task links, for example `["S1", "S4"]`.
  - `outcome_checks`: one or more check commands a script can run.
  - `acceptance`: the owner's record, `{"accepted_by": "<login>", "accepted_on": "<YYYY-MM-DD>"}`.
- A task with no `acceptance` (or `acceptance: null`) is never run. The assistant proposes it; only the owner's acceptance adds the record. A proposal is still validated: a malformed one is refused, not skipped.

## Skill Evals

- Next to the end-to-end tasks, each catalog skill may ship one small eval in `evals/skills/<skill>/`, one JSON object per file (intent 0040 S1). A change to a skill adds or updates that skill's eval.
- A skill eval holds `id` (unique across the whole set, tasks included), `skill` (the folder name), `task_input` and `outcome_checks`; `starting_commit` (40 hex), `spec_refs` and `acceptance` are optional and checked the same way as in a task. Only the owner's acceptance adds the record.
- `eval-set.sh check` prints one line per skill eval, `skill <skill>/<file>: accepted`, `skill <skill>/<file>: not accepted` or `skill <skill>/<file>: refused: <reason>`, then `skill evals: <accepted> accepted of <evals> in <skills> skills`. A skill folder with no eval, or a file directly in `evals/skills/`, is refused. Skill evals sit outside `eval.min_tasks` and `eval.max_tasks`, and no skill eval line starts with `accepted `, so `eval-run.sh` never runs one as a task.
- A task or skill eval with no outcome check (no `outcome_checks`, an empty list, or only blank checks) is refused: every case must say how its outcome is checked.

## Skill case run (intent 0049 S9, plan T4)

- `bash <skill dir>/scripts/eval-run.sh case <case file> --config gabo.yaml [--repo <dir>] [--engine <claude|codex|opencode|pi>]` runs one skill case of `evals/skills/`; the `case` word hands over to `eval-case.sh`. `--engine` overrides `runtimes.coder` and is required when it is `session`. The case also holds `fixture`: a relative repository directory with the project the engine works in, with no `.git`, no symbolic link and no `..`. An optional `answer` names a file the scratch project never receives; inside the fixture its copy is removed.
- The fixture is copied to a `mktemp -d` scratch directory as one git commit. The engine gets `task_input` only, with the engine environment of `run`; the owner's login copies are removed after the checks. Each outcome check runs there (`bash -c`, `CI=1`) and prints `check: <cmd>: pass|fail (exit n)`, then `case <id> on <engine>: pass|fail: <reason>`, the engine and checks log paths and `scratch: <path>`. Exit 0 only when the engine and every check pass; a turn cap (`eval.cap.turns_per_task_run`) that the engine reaches reads `not run: cap`, exit 3.
- Refused before any engine starts, as `refused <file>: <reason>`: no acceptance record, a missing `id`, `skill`, `task_input` or `fixture`, a fixture that is not a directory, one with a symbolic link or `.git`, a missing answer file, no outcome check or a blank one, and a token or key pattern anywhere in the file (`eval-set.sh secret <file>`, the task refusal).
- The case command accepts nothing, writes no set, baseline or notice, and never runs a real engine in a fixture test.

## Rules

- A run counts only accepted tasks. A task with no acceptance record that is well formed reads `not accepted` and is skipped.
- A task missing a required field is refused and the field is named: `refused <file>: missing <field>`. A `starting_commit` that is not 40 hex, an `id` or `accepted_on` in the wrong form, a `spec_refs` entry that is not `S<n>`, or an acceptance record without `accepted_by` or `accepted_on`, or whose `accepted_by` is not a string, is refused the same way (`acceptance.accepted_by must be a string`). A second file with an id already in the set is refused as `duplicate id`.
- The minimum comes from `eval.min_tasks` (default 2) and the maximum from `eval.max_tasks` (default 10), read from `gabo.yaml`. Both must be at least 1 and the minimum must not be above the maximum, as config validation requires. The run is refused with `set below minimum: <accepted> of <min>` when accepted tasks are fewer, and with `set above maximum: <tasks> of <max>` when the set holds more files than the maximum.
- The number of runs per task comes from `eval.runs_per_task` (default 1), which must be at least 1 (`refused config: eval.runs_per_task must be at least 1`).
- The script reads the eval block in block style only (`eval:` then indented keys). An inline `eval: {...}` value, a key with no value, a `--config` path that does not exist, or any value the rules above reject is refused with `refused config: <reason>`. It never falls back to the defaults when it cannot read the config, so the counts it applies are the counts `config.Load` gives.
- A proposal that would add a task beyond `eval.max_tasks` is refused with `maximum reached: <n> of <max> tasks (eval.max_tasks); the proposal is not added`. The owner raises the maximum or removes a task; the assistant never does either.
- Secrets: a task file holding a token or key pattern (GitHub tokens, `sk-` keys, AWS access keys, Slack tokens, private key headers) is refused with `refused <file>: token or key pattern`. The check runs on the raw bytes and on every decoded string and key, so a JSON unicode escape does not hide a token. The matched value is never printed, copied or written anywhere. A task, baseline or report never holds a credential (PRD R21).

## Run

- `eval-run.sh run` runs every accepted task `eval.runs_per_task` times, each run with the coder engine of `runtimes.coder` (`claude`, `codex`, `pi` or `opencode`; any other value is refused). The set check runs first and a refused set starts no engine.
- Each run works in its own `mktemp -d` scratch directory. Its `tree` holds the task's `starting_commit` tree with the PR head's changed configuration applied: the diff from `starting_commit` to `--head`, limited to the configuration paths (`gabo.yaml`, `.gabo`, `.claude`, `AGENTS.md` by default, or the paths named with `--config-path`). Other changed paths are not applied.
- The engine runs in `tree` with the task input as its prompt. The GitHub tokens (github.com and enterprise) and `SSH_AUTH_SOCK` are removed from its environment, and `gh` reads an empty config directory of the scratch. It is bounded by `GABO_EVAL_ENGINE_TIMEOUT` seconds (default 600) when `timeout` exists.
- Not a sandbox: the engine keeps the owner's `HOME`, its login and the filesystem, and the head's `.claude` hooks run with the owner's privileges. Run the set only on the owner's machine, for a configuration the owner is reviewing (intent 0030 S3).
- Then each outcome check runs as a script (`bash -c`) in `tree`. Exit 0 reads `pass`, any other exit `fail`. A check the runner did not execute reads `not run (<reason>)`, never `pass`.
- A run passes when the engine exits 0, every check passes and the coder's report holds the method evidence (see Method evidence). A task passes only when all of its runs pass. With two runs and one failing it reads `fail (1 of 2 runs)`, both run lines are kept, and the task line names the reason of the first failing run.
- The report names the engine and `runs per task: <n>`, lists each run with its scratch path, and lists each check. The runner prints every scratch path and never removes one: the parent removes them after use.
- Command: `bash <skill dir>/scripts/eval-run.sh run evals --head <pr head> --config gabo.yaml [--repo <dir>] [--config-path <path>]... [--pr <n>] [--engine <claude|codex|opencode|pi|all>[,...]]...`. Exit 0 when every task passes, 1 on a refusal, a failing task or a notice that was not posted, 2 on bad usage, 3 when a cap paused the run and no task failed.
- Per engine (intent 0040 S1, D1): `--engine <claude|codex|opencode|pi|all>` (repeatable or a comma list) runs the named engines instead of `runtimes.coder`, which is then not read. Each engine is its own eval run: every case runs `eval.runs_per_task` times on it and its caps count apart. The report opens with `engines: <list>`, then one block per engine (`engine: <e>`, its cap lines, its task lines, `case <id> on <e>: pass rate <rate> (<k> of <n> runs)` for each case, its totals and `moved from pass to fail:` lines), then `pass rate per engine:` with one `engine <e>: pass rate <rate> (<k> of <n> cases)` line each. An engine whose binary is not on `PATH` reads `engine <e>: not run: <e> not found on PATH` and is not counted as a fail; with `GABO_EVAL_ENGINE_CMD` set no binary is looked up. `--pr` takes one engine only (`refused --pr: a notice measures one engine`, exit 2); an engine outside the four is refused with exit 2. Without `--engine` the report is the single-engine report below, unchanged.
- The per-engine command lines are not yet probed against a real engine; that probe is a later task of the same intent. The fixture tests use `GABO_EVAL_ENGINE_CMD`, a fake command that the report labels as such.

## Caps (intent 0030 S8, under the rule of intent 0020)

- Two optional caps, set by the owner by hand in `gabo.yaml` under `eval.cap`: `eval.cap.turns_per_task_run` (the turns one task run may take) and `eval.cap.task_runs_per_eval_run` (the task runs one eval run may start). Each has no default: unset, or `null`, means no cap, and the report reads `cap: none set` when neither is set. A value must be a whole number of at least 1; an inline `eval.cap` value is refused. The runner writes no cap value.
- Enforcement follows intent 0020 (S7, D2). A turn cap is enforced by the engine where the engine documents one: claude gets `--max-turns`. Other engines get the limit in their prompt (`Turn limit for this run: <n> turns`), an advisory cap. The report says so per engine and says that gabo does not cap spend. `eval.cap.task_runs_per_eval_run` is enforced by the runner: it counts task runs started, and the next one is not started once the count reaches the cap.
- A cap that fires pauses the run. The task it cut, and every task after it, reads `not run: cap <name>`, never `fail` or `pass`. A task the cap stops before its first run reads only the `not run` line. A run that failed before the cut still makes the run exit 1, and the cut task's line says so. The report reads `status: paused by cap <name>`, gives no pass rate for the set, and ends with `continue or stop?`. The runner never continues by itself: a continue is a new run that the owner starts.
- A turn-cap stop is recognized only for claude: a line of its log that starts with `Error: Reached max turns` (its print-mode message). Any other engine that prints the words is a failing run. The real claude phrase and the advisory engines' compliance are probed by I0030/T17; no engine runs in the fixture tests.

## Method evidence

- S2 runs (intent 0041, issue #1283) must set `GABO_EVAL_GABO` to the head build of gabo before they start. It is read first, so the validator measures the head; a released `gabo` on `PATH` without the `outcome` command fails every run. The coder's `PATH` starts with a link to that build (intent 0041 S6), so `gabo` in its run resolves to the head build.
- The check step of each run (its outcome checks) runs with `CI=1` for that step only, as in CI: the user-level reviewer link is then not checked in the scratch `HOME`.
- The scratch tree of each run is a git repository of one commit (the copied start tree, fixed author and dates, unsigned, no hooks), so a coder can read `git rev-parse HEAD` for its `head_sha`. The head configuration is applied after that commit as uncommitted changes.
- The coder's outcome is one TOON object (intent 0041 S1, S6; intent 0040 S7, S27): the task-mode line asks the engine to write it to `gabo-outcome.toon` at the root of its working directory and to run `gabo outcome validate` on it. An eval case has no pull request: the task-mode line asks for `pr` null, status `HANDED` and the reason in `no_pr`. A run passes only when that file passes `gabo outcome validate`, with `--spec` for each of the task's `spec_refs`, so each linked S# needs its own spec entry (covered or not covered). `gabo outcome validate` is the only reader of the outcome here, the same validator the cycle gates and the reviewer use; the engine's prose report is not parsed.
- A missing file reads `fail: outcome object missing (gabo-outcome.toon)`. An object the validator rejects reads `fail: outcome invalid: <first failing field>`, for example `fail: outcome invalid: spec: S5 entry missing`. A field present as `not run: <reason>` or a not-applicable object, where the schema allows it, is the validator's to accept: the rule asks for the field, not for a pass.
- The validator is the command in the environment variable `GABO_EVAL_GABO`, else `gabo` on `PATH`. A gabo that is missing or has no `outcome` command reads `fail: outcome validator not available (<gabo> outcome validate)`, never a pass.
- A failing outcome check with complete evidence reads `fail: check <cmd> failed (exit <n>)` with the observed exit code. The checks are judged before the outcome object, so a failing check gives its own reason.
- `evalreport_test.go` pins that the script calls `gabo outcome validate` and holds no other parser of the outcome.

## Run report (intent 0030 S6, S7, D3)

- `eval-run.sh run` prints one run report, in this order: `eval-run: head <sha>`, `run id: <id>`, `memory topic: gabo/eval/<head sha>/<run id>`, `changed configuration: <paths>` (the configuration paths the head changes against the starting commits, or `none`), `engine: <engine>`, `runs per task: <n>`, `threshold: <value>` or `threshold: not set` (`eval.pass_threshold`, set by the owner), `baseline: none` or `baseline: <path> at commit <sha>`, the cap lines, one `task <id>: pass|fail|not run` line per task, `tasks: <n>, failing: <n>`, `pass rate: <rate> (<k> of <n> tasks)` and the `moved from pass to fail:` lines. A paused run prints no pass rate.
- The baseline is `evals/baseline/baseline.json`, beside the task set and outside it (`evals/*.json` holds tasks only). It holds `commit` (the 40-hex commit it was taken on), `tasks` (each task id with `pass` or `fail`) and the owner's acceptance. The first run on the current configuration is offered to the owner as the baseline; it becomes the baseline only when the owner accepts it. A baseline that is not valid JSON, whose commit is not 40 hex or whose `tasks` is not an object is refused before any engine runs (`refused baseline: <reason>`).
- With no baseline the report reads `baseline: none` and `moved from pass to fail: not compared (baseline: none)`, and it posts no notice. With a baseline, each task that passed on it and fails now is listed as `moved from pass to fail: <id>: <failed check and its exit code, or the missing field>`.
- The runner never writes the baseline: a run that an agent wants as the new baseline changes nothing until the owner accepts it, and only the owner's acceptance replaces the file.
- The report is printed, not written. The assistant saves it with the existing memory save operation under `gabo/eval/<head sha>/<run id>` at project scope (a `gabo-memory` Records row) and reads it back. Two saved reports are compared by their `pass rate:` lines.
- The pass rate is the tasks that pass over the tasks in the set; a task passes only when all of its runs pass.

## Notice on the PR (intent 0030 S9, D6, PD4, PD5)

Before a run with `--pr <n>`, load `references/notice.md`: it holds the notice, its markers, the author rule, the drop below the baseline, the eval PR rule and the cleared marker. Without `--pr` the run posts nothing.

## Commands

Both validation commands print one line per file and exit 0 when the set may run or the proposal may be added, 1 on any refusal, 2 on bad usage. They write nothing.

- `bash <skill dir>/scripts/eval-set.sh check evals --config gabo.yaml`: validates the whole set. The last line is `set: <accepted> accepted of <tasks> tasks, minimum <min>, maximum <max>` when the set may run.
- `bash <skill dir>/scripts/eval-set.sh propose evals <candidate.json> --config gabo.yaml`: validates one proposed task before it is added to the set for review. A proposal needs no acceptance record yet, and its id must not be used by a task or a skill eval.
- `bash <skill dir>/scripts/eval-set.sh config <min_tasks|max_tasks|runs_per_task|pass_threshold> --config gabo.yaml`: prints one validated count, or the pass threshold (a number from 0 to 1; nothing when unset). The runner reads its runs per task and its threshold this way.

## Wave cases (intent 0040 S3, plan T5)

`bash <skill dir>/scripts/wave-case.sh generate evals --stamps <stamps> --id <eval id> --issue <n> --pr <n> --wave <id> --intent <NNNN-slug> --start <commit> --task-input <file> --check <file>... --spec <S#>... --config gabo.yaml --approved-by <login> --approved-on <YYYY-MM-DD>` turns a closed wave into an end-to-end case. The stamps are the file `wave-record.sh stamp` writes for the wave. The case holds the starting commit, the intent, the tasks (from the `session-started` stamps), the expected merged result (the `pr-merged` stamps), the task input and the outcome checks.

- It writes `<evals>/<eval id>.json` only when every check passes: the wave is closed (`wave-started` and `wave-reported` stamps), `repo.name` in the config is `testeos-z/gabo-ai`, the starting commit exists in `--repo`, and `eval-set.sh propose` accepts the case. The approval flags are the owner's recorded approval, copied into the case as its acceptance; without both flags the case is not added.
- Any refusal writes nothing and exits 1 with the reason on stderr. Exit 2 is bad usage.
- The generator runs no engine and makes no network call. The case carries its inputs, so `eval-run.sh` replays it from the starting commit.

## Hard Rules

- Never write a token, key or credential into a task file, a proposal, a baseline or a report. When a source PR printed a secret, the task is not proposed with that text.
- Never accept a task on the owner's behalf. The owner's acceptance is a human decision.
- The runner never pushes, opens a PR, writes to the tracker, or calls `gh` without `--pr`. Its one write to the repository host is the notice of the section Notice on the PR, on that PR only. Otherwise it writes only inside its scratch directories, and it never runs an engine in the repository.
- Values the owner sets (the pass threshold and the cap) are never written by this skill.
