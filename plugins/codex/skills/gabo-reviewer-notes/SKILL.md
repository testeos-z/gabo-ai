---
name: gabo-reviewer-notes
description: "Trigger: how the reviewer works, review layers, coder-side review, review verdict, VERDICT line, reviewer marker comment, why blocked, merge gate. Explains both gabo review layers for other agents."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "2.2"
---
## Activation Contract

Use when an agent needs to understand or explain a review result. Agents never run or influence the reviewer-side gate themselves; the coder runs the user-level reviewer script itself after every push.

## Review layers

| layer | required | who declares it | what it decides |
|---|---|---|---|
| Coder-side review (optional) | no | the `methodology` slot adapter | nothing about merging; it only helps the coder before pushing |
| Reviewer-side gate (mandatory) | yes, for every PR into `dev` | `review.checks` and the user-level `gbai-reviewer` skill | the verdict and the merge gate |

### Coder-side review (optional)

- The `methodology` slot adapter declares whether a coder reviews its own work before pushing and how (for example a methodology adapter that runs the coder-side review only when its review tool reports it on).
- It runs inside the coder's worktree with the coder's tools. Its outcome (granted, declined, passive, off, unavailable) is reported by the coder, never posted as a verdict.
- It never replaces, skips or weakens the reviewer-side gate. A methodology without coder-side review is valid.

### Reviewer-side gate (mandatory)

- After every push the coder runs the scripts of the user-level `gbai-reviewer` skill itself (`~/.claude/skills/gbai-reviewer/scripts/`) through its shell, no relay agent in between (intent 0015 S3, S4, D5): it validates `PR #<n> head <40-hex sha>` (or `PR #<n> head <40-hex sha> engine <engine>`, see Review engine), runs the script and acts on its final `VERDICT` line (D20). For a task PR it exports `REVIEWER_BASE_BRANCH=<intent-branch>` into the script's environment (the scripts test-merge and read policy against that base and refuse any other); for the intent PR it leaves the default (`repo.integration_branch`). It never reviews, edits, comments or merges as the reviewer.
- The scripts live outside every repository, so PR code cannot modify the code that reviews it. They refuse to run when they are not under the user-level skills dir or are writable by others.
- Each run has two parts: the repository checks (`review.checks` in `gabo.yaml`) and the code read of the diff. Both must pass for a clean verdict.
- The code read follows the review policy in `REVIEW.md`, read from the PR base (the intent branch for a task PR, the integration branch (`dev`) for the intent PR) at the base commit the comment names, never from the PR head, so a PR that edits it is judged by the base copy. Without `REVIEW.md` on the base the review fails closed: for an intent PR the comment says `review policy: not run: no policy file on `dev``, and no clean verdict is given.
- The code read runs three passes in one review: `bugs`, `security` and `compliance` (the compliance pass compares the diff with spec.md, plan.md and the design principles). Each finding carries its pass tag, `[bugs]`, `[security]` or `[compliance]`, and is marked Important or Nit.
- Only an Important finding caused by the pull request is blocking. Style and naming are nits; at most five nits are listed, with the count of the rest. A nit never blocks.
- The comment opens with the `VERDICT` line, then the checks section, then the code read section, which ends with its `code read:` line: `code read: pass`, `code read: fail: <finding>` or `code read: not run: <reason>`.
- RDD never replaces the reviewer: a coder-side RDD outcome, granted or not, is never a substitute for the checks, the code read or the merge gate.

### Review engine

- Fixed engine: a fixed `runtimes.reviewer` reviews every wave on that engine; the request carries no `engine` field and one is refused.
- Optional `engine` field (intent 0013 S11): only when `runtimes.reviewer` is `session`, the request is `PR #<n> head <40-hex sha> engine <engine>`, where `<engine>` is the engine of the wave that requests the review (the coder's `gabo-engine:` value). It is required under `session`. The coder passes it to the scripts as an argument; they accept it only when `runtimes.reviewer` on the PR base is `session` and the engine is listed in `runtimes.assistant` there, else they print `PREFLIGHT-FAILED` with the reason.
- `codex` and `opencode`, fixed or resolved from `session`, need the isolation pass marker of that engine.

## Review profiles and the review plan

- `review.profiles` in `gabo.yaml` (read from the integration branch) narrows the checks a PR runs: a profile matches the changed paths and runs its checks. An unmatched path, a `full: true` profile, a change to `gabo.yaml` or to `.gabo/review/`, or a plan that cannot be built makes the review run the whole `review.checks` list (fail closed). Keys, subcommands and examples are in the `gabo-reviewer` SKILL.md.
- The verdict comment gains a `### Review plan` section right after the verdict line: the matched profiles, the rubrics, each check run, each skipped check with its reason, and `full list: <reason>` when the plan failed closed. A project without profiles gets no such section.
- The model review always runs, and it runs nothing outside the plan (S18). On Codex that is enforced by the prompt only: `-s read-only` blocks writes but has no command allowlist (spec open question 18).

## Reviewer isolation

- Own clone: the scripts work in their own state dir (`~/.local/state/gabo/reviewer`) with their own clone of the repository, never the coder's worktree; never edit or build inside it.
- They re-read the PR and skip a head that moved; they test-merge the pinned head into a fresh copy of the PR base. A merge conflict is blocking.
- Checks run with their own `HOME`, their own build and module cache and `CI=true`, in a clean environment (`env -i`) inside a credential-free copy of the merged tree. Only the variables named in `review.check_env` (from the base `gabo.yaml`) are added, with values from the reviewer's own environment; one unset or empty fails the checks. The agent review never gets them.
- The agent review runs read-only in a clean environment with no `gh` or git credentials: with a model token configured it gets an empty `HOME` of its own and only that token; without one it uses the owner's model login.
- This is trust-based, not an OS-user boundary.

## Modes and placement

- Single-user mode (the local default): the scripts run as the owner with the owner's `gh` login; no extra users. The preflight refuses unless the scripts run from a clean checkout of the PR base (intent branch or integration branch). A base that is neither `dev` nor an existing intent folder is skipped without verdict or merge. An intent pour (intent 0032 S5, D6, amended by A1: the PR head is the intent branch pouring into the integration branch) merges despite configured human-only paths, already approved on the task PRs, only when every pour commit is proven approved (associated with a merged PR based on the intent branch); built-in human-only paths always hold, and it is still held by an eval notice. The marker is trust-based in this mode.
- Isolated mode: a separate reviewer user and identity, available only through the `reviewer_placement` or `agent_host` adapter; the bundled scripts refuse `REVIEWER_MODE=isolated`.
- Placement: only `local` is implemented in the first release (D6). Separate server, GitHub Actions and GitLab CI placements are Later.

## Verdict

- The verdict comes from local evidence (checks, conflict, findings), never from an agent's message. One verdict per pushed head (R26); a head that already has one is skipped.
- The verdict comment carries the marker `<!-- gbai-reviewer-bot sha=<head> -->` with the reviewed head SHA and the footer `🤖 gabo reviewer`. It never approves: GitHub forbids approving your own PR.
- The run ends with one `VERDICT` line: `VERDICT PR #<n> head <sha> verdict=<clean|blocking|error|skipped> merge=<merged|needs-human-merge|skipped|none>`.
- Merge gate: the newest marker comment by the owner's login must sign the current head and be clean; merges go only into `dev`, pinned to the reviewed SHA, never `main`, never PRs touching `review.human_only_paths`.

## Hard Rules

- Do not argue with a verdict; fix the findings and push a new head.
- Read the marker comment on the PR for findings; the `VERDICT` line only states the outcome.
- Never post a comment, PR body or review containing the marker, even quoted; a forged marker could sign a head the reviewer never checked.
- A coder-side review result is never presented as the gate's verdict.
