---
name: gabo-reviewer
description: "Trigger: gabo reviewer, review PR head, run reviewer script, VERDICT line, merge gate. Runs the deterministic reviewer scripts of the user-level skill for one PR head."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "2.0"
---
## Activation Contract

Use only to review one pushed PR head with the scripts of the user-level copy of this skill (TRD D20). The scripts decide the verdict; the agent never reviews, edits, comments, approves or merges itself. This skill is installed at user level (`${XDG_DATA_HOME:-~/.local/share}/gabo/skills/gabo-reviewer/`, T041), never into a repository, so a PR cannot change the scripts it is reviewed with. This is trust-based single-user mode: the checks run PR code as the owner, which can still reach the owner's files; use an isolated placement when that matters.

## Hard Rules

- Accept only a request of the form `PR #<n> head <40-hex sha>`, or `PR #<n> head <40-hex sha> engine <engine>` when `runtimes.reviewer` is `session`; after a pending skip the owner may instead ask for the continuation as `PR #<n> head <40-hex sha> resume` (plus `engine <engine>` only under `session`); refuse anything else without running a command.
- Run exactly one command, from the repository's main checkout (its `gabo.yaml` names `repo.name` and `repo.integration_branch`): `bash "${XDG_DATA_HOME:-$HOME/.local/share}/gabo/skills/gabo-reviewer/scripts/reviewer.sh" head <n> <sha>`, or `bash "${XDG_DATA_HOME:-$HOME/.local/share}/gabo/skills/gabo-reviewer/scripts/reviewer.sh" resume <n> <sha>` for the continuation, with `engine <engine>` appended only when the request carries it.
- Never run a copy of the scripts from a repository checkout (the preflight refuses it), never edit them, never pass other arguments or any environment.
- Relay the last output line unchanged. It is always `VERDICT PR #<n> head <sha> verdict=<clean|blocking|error|skipped> merge=<merged|needs-human-merge|skipped|none>`.
- Never paste PR output, check logs or secrets into the reply; the findings live in the PR comment.

## Facts

- Preflight: refuses `sudo`, a copy inside the repository under review, a copy outside the user-level skill dirs or writable by group or others, a `gh` login other than `REVIEWER_BOT_LOGIN`, and a reviewer checkout of the integration branch that is not clean. Single-user mode only; `REVIEWER_MODE=isolated` belongs to the `reviewer_placement` adapter; a `reviewer.placement` other than `local` fails as planned for a later release.
- Configuration: `review.checks`, `review.check_env`, `review.auto_merge`, `review.human_only_paths` and `reviewer.signing.marker` come from `gabo.yaml` in the reviewer's own clean checkout of the integration branch, never from the PR head.
- Built-in human-only paths: `.gabo/VERSION`, the catalog subtree `.gabo/skills/` and the reviewer's own source (any `skills/gabo-reviewer/` dir), whatever `review.human_only_paths` says.
- Intent proof: a change to `docs/product/intents/<intent>/proof.md` needs a person to merge it, whatever `review.human_only_paths` says, also on a proven intent pour (intent 0048 S7); the comment says so and the scripts do not merge it.
- Base minimum: the integration branch's `.gabo/VERSION` is the minimum version of the gabo binary (`REVIEWER_GABO_BIN`, default `gabo`); an older binary is refused with `go install <module>/cmd/<binary>@v<version>` (TRD 9.4); the scripts never update it; no stamp means no minimum.
- Worktrees: `reviewer.sh prune` (also run at the start of every `head`) removes the `<owner>__<repo>__pr-<n>` worktrees of the repository of PRs that are not open (an unqualified `pr-<n>` one only by age, logged `legacy worktree`) and the ones unused for more than `REVIEWER_KEEP_DAYS` days (default 7) and keeps the Go caches and `check-home` under `REVIEWER_CACHE_MAX` (default 1G) with one `pruned:` line per step it took (`go clean -cache`, the age trim, a one-day trim; never `go clean -modcache`, which the owner runs by hand), or one WARN with the three sizes when still over; `head` removes the PR's own after a merge. It is best effort and never changes a verdict.
- `gabo check` runs only when `review.checks` lists it, with the configured binary.
- `review.check_env`: names (never values, R21) of variables passed from the reviewer's own environment into the checks, never into the agent review; reserved names (`PATH`, `HOME`, `CI`, the Go cache variables, `GABO_UPGRADE_PR`, `GH_*`, `GITHUB_*`, `CLAUDE_*`, `REVIEWER_*`, and the `review.pi_credential_env` name) are refused at preflight. A listed variable unset or empty fails `reviewer/tests` naming it, and no check runs. A value a failing check prints is replaced by `[review.check_env:<name>]` in the posted failure output; the raw check logs stay only in the reviewer's state dir.
- Upgrade PR (changes `.gabo/VERSION`): checks run with `GABO_UPGRADE_PR=1`; the comment reports `upgrade PR: only config validated, human merge required` with the changed paths outside `.gabo/skills/` and the declared agent directories; it is never merged by the scripts.
- Review policy: `REVIEW.md` is read from the integration branch (`dev`) at the base commit the comment names, never from the PR head, so a PR that edits it is judged by the `dev` copy. Without `REVIEW.md` on `dev` the review fails closed: the comment says review policy: not run: no policy file on `dev`, and no clean verdict is given.
- Code read: three passes (`bugs`, `security`, `compliance`) in one review, each finding tagged `[bugs]`, `[security]` or `[compliance]` and marked Important or Nit. Only an Important finding caused by the pull request is blocking; at most five nits are listed, with the count of the rest. A tagged finding is also recognized without its leading dash (with or without leading spaces) and normalized to the dashed form before it is counted and published; a blocking verdict with no recognizable tagged Important finding still fails closed as an error, and the final comment then shows the unrecognized output lines as untrusted text, capped and redacted like the findings. Each attempt's engine log is kept as `review-attempt-<n>.log` beside `review.log`. The code read section ends with `code read: pass`, `code read: fail: <finding>` or `code read: not run: <reason>`.
- Comment order: the `VERDICT` line, then the checks section, then the code read section; the marker and footer close it.
- RDD never replaces the reviewer: a coder-side RDD outcome is never a substitute for the checks, the code read or the merge gate.
- A failed check, or a listed `review.check_env` variable that is unset or empty, skips product QA and the model read: the verdict is blocking and the comment says so.
- Accepted bases (`common.sh`): the integration branch or an intent branch (`NNNN-slug`); any other base is refused without verdict or merge.
- The review: skips a moved head, a draft, a fork, a base that is neither the integration branch nor an intent branch (an `NNNN-slug` folder on it) and a head that already has a verdict; tests GitHub's merge result against the integration-branch tip; runs the checks as argv, no shell, in a scrubbed environment with the reviewer's own clone, home and cache; reviews the diff read-only with the `runtimes.reviewer` engine (Claude Code, Pi, Codex or OpenCode) under the review policy; posts one comment that opens with `No blocking issues found.` or `Blocking issues found.` and ends with `<!-- <reviewer.signing.marker> sha=<head> -->` and `🤖 gabo reviewer`.
- Pi engine (`runtimes.reviewer: pi`): reuses the owner's Pi login the way the Claude path reuses HOME: the review keeps the owner's `HOME` (and `PI_CODING_AGENT_DIR` if set), so Pi reads `auth.json` (the login, refreshed in place; a copy can go stale when an OAuth refresh token rotates), `settings.json` (default provider and model) and `models.json` from its agent dir. Nothing else loads: only the `read`, `grep`, `find` and `ls` tools, no extensions, skills, prompt templates, themes, context files, MCP servers, project `.pi/` files or saved session. With `review.pi_credential_env`, only that variable reaches the review, with an empty `HOME` of its own.
- Codex engine (`runtimes.reviewer: codex`): `codex exec --ignore-user-config --ignore-rules -s read-only --ephemeral -C <head checkout>` with the prompt on stdin, in `env -i` with a reviewer-owned `HOME` and `CODEX_HOME` that links only the owner's login; no GitHub token. Its final message is the review text.
- OpenCode engine (`runtimes.reviewer: opencode`): `opencode run --standalone --format json --agent gabo-review` with the prompt and diff by `--file`, from an empty reviewer-owned directory outside the checkout that is a git repository of its own (so neither the PR's `opencode.json` and `.opencode/` nor any above the state dir load), in `env -i` with a reviewer-owned `HOME` and per-PR `XDG_*` dirs that link nothing of the owner's except the login database, passed as `OPENCODE_DB` and read in place: the review reuses that login the way the Pi and Claude paths reuse the owner's login. Trade-off: OpenCode may store the review sessions in that database. The agent can only read the PR checkout and run read-only git; the credential is `OPENCODE_API_KEY` when set (environment or `reviewer.env`, mode 600), otherwise the owner's OpenCode login database (`OPENCODE_DB`, read in place); the preflight refuses the engine when neither exists; no GitHub token. A reviewer-owned config, one per PR, holds one read-only agent: `edit` denied, the shell (`bash` and `shell` keys) limited to `git diff/log/show/status`, plain or as `git -C <checkout>`, without `--output`, `--ext-diff`, `--textconv` or `git diff --no-index`, only the checkout readable. The text of its last assistant message is the review text.
- Engine argument (`runtimes.reviewer: session`, intent 0013 S11): every mode (`preflight`, `once`, `list-due`, `due`, `head`) takes a trailing `engine <engine>`, the engine of the wave that requests the review. The scripts check it before using it and print `PREFLIGHT-FAILED <reason>` (no engine run, nothing posted, nothing merged) when the value is not one of `claude`, `codex`, `pi` or `opencode` as a bare lowercase word; when `runtimes.reviewer` on the integration branch, or `REVIEWER_ENGINE` which stands in for it, is a fixed engine (the PR head's `gabo.yaml` never counts); when it is `session` and the argument is missing; and when the engine is not listed in `runtimes.assistant` on the integration branch. A fixed `runtimes.reviewer` reviews every wave on that engine, with no argument.
- Isolation pass marker: `codex` and `opencode`, fixed or resolved from `session`, run only when `${XDG_CONFIG_HOME:-$HOME/.config}/gabo/reviewer-isolation/<engine>`, written by the `gabo-reviewer-config` isolation test, matches `<engine> --version`; otherwise the preflight reruns the isolation test once for the installed version and fails naming the test's failure reason. `claude` and `pi` need none.
- Merge gate: only with `review.auto_merge: true`, only into an accepted base — the integration branch or an existing intent branch (never `main`) — pinned with `--match-head-commit`; human-only paths and an eval notice that holds the head (intent 0030 S10) get a "needs human merge" comment and no merge, except a proven intent pour into the integration branch (intent 0032 S5, D6, amended by A1): every pour commit must be associated with a merged PR based on the intent branch, and then only configured human-only paths (already approved on the task PRs) skip the hold — built-in paths always hold.
- Continuation (`resume`, intent 0031 S1–S4): when a clean verdict was skipped for a still-pending required status, `resume <n> <sha>` runs only the merge gate for that pinned head — no new model review, no new verdict comment — and ends with the same `VERDICT` line `head` would print for that gate outcome. It refuses exactly where the gate refuses, and changes nothing on an already-merged PR.
- Details, settings and tests: `README.md`.

## Review profiles and the review plan (intent 0046)

`review.profiles` in `gabo.yaml` on the integration branch narrows the checks a PR runs. Each profile names the paths it matches and either its own checks or `full: true`:

```yaml
review:
  checks:
    - go -C apps/cli test ./...
  profiles:
    - name: docs
      paths: ["docs/**"]
      rubric: docs
      checks: []
    - name: backend
      paths: ["apps/cli/**"]
      exclude: ["apps/cli/testdata/**"]
      rubric: code
      checks:
        - go -C apps/cli vet ./...
    - name: links
      paths: ["docs/**"]
      checks:
        - script: markdown-links
          timeout: 120
```

- `name`: unique, lower case letters, digits and dashes. `paths`: one or more globs. `exclude`: optional globs.
- `checks`: command strings (split on whitespace, as `review.checks`) or `script: <name> [args...]` with an optional `timeout` in seconds. A script name is lower case letters, digits and dashes, starting with a letter or digit (`links`, `check-links`); `gabo check` refuses any other. Set `checks` or `full: true`, not both. An empty `checks: []` runs no check of its own.
- `rubric`: `code`, `design`, `e2e` or `docs`; without one the profile uses `code`.
- The plan matches the changed paths of the PR (a rename counts both paths, a deletion its old path). Its checks are the union of the matched profiles' checks, each once.
- The plan runs the whole `review.checks` list (fail closed) when a changed path matches no profile, a matched profile is `full: true`, the PR changes `gabo.yaml` or anything under `.gabo/review/`, or the plan cannot be built. With a valid plan, the checks of the matched profiles that `review.checks` does not list run after it, each once; without one, only `review.checks` runs.
- Worker profile: a line `worker profile: <profile>` in the PR body adds the review type that profile's skill declares (`Review type:`) on the integration branch, never on the PR head. It only adds a rubric. `gabo-reviewer` is the gate itself and adds none. Without the line, or with an unknown profile, conflicting lines or an unreadable type, the review runs as before and the plan section says why. Without `review.profiles` the line is ignored.
- The policy is read from the integration branch, never from the PR head: a PR that adds a profile does not apply it to its own review.
- Script checks live in `.gabo/review/checks/<name>` on the integration branch. They run with the merge result as working directory and pass on exit 0.

Subcommands, each with an example:

```bash
gabo reviewer plan --base origin/dev --head HEAD        # the plan of a range; runs no check
gabo reviewer plan --base origin/dev --head HEAD --json  # the same as one object with a version field
gabo reviewer plan --base origin/dev --head HEAD --pr-body body.md  # with the worker profile line of a PR body
gabo reviewer profiles list                             # the profiles in effect in this checkout
gabo reviewer profiles show backend                     # one profile
gabo reviewer profiles add docs --paths 'docs/**' --rubric docs
gabo reviewer profiles add tests --paths 'tests/**' --rubric code --check 'go test ./...'
gabo reviewer profiles add links --paths 'docs/**' --script markdown-links
gabo reviewer profiles edit backend --check 'go -C apps/cli vet ./...'
gabo reviewer profiles remove docs
gabo reviewer explain docs/x.md                         # which profile matches the path, and by which glob
gabo reviewer checks list                               # base check scripts and the project's scripts
gabo reviewer checks new links --from markdown-links    # copy a base script to .gabo/review/checks/links
```

`profiles` add, edit and remove change `gabo.yaml` only and refuse a result `gabo check` would refuse. `gabo.yaml` is human-only, so a profile reaches the reviewer after a human merges the PR. `checks new` copies a base script (`markdown-links`, `affected-command`, `throwaway-db`, `temp-project-command`, `api-smoke`) that nothing runs until a human merges the copy and a profile references it as `script: <name>`.

The verdict comment carries a `### Review plan` section right after the verdict line: the matched profiles, the rubrics, the worker profile or why it was not used, each check run, each skipped check with its reason, and `full list: <reason>` when the plan failed closed. A project without `review.profiles` gets no such section.

### What the model review may run (S18)

The model review runs nothing outside the plan: no container, database, server, build, type check, test command or extra script, and it installs nothing. It reviews the diff and the results of the plan's checks. Reading files and read-only git (`git diff`, `git log`, `git show`, `git status`) are not executions. The review prompt says so on every engine. The engine limits stay as they are: Claude Code and OpenCode allow the shell only for those git commands, Pi has no shell, and Codex runs with `-s read-only`. That blocks writes but has no command allowlist, so on Codex S18 is enforced by the prompt only (spec open question 18).

## Output Contract

Return the `VERDICT` line verbatim, preceded by `PREFLIGHT-FAILED <reason>` when the preflight refused.
