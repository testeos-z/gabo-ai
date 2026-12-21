# Plan 0046 Incremental reviewer

| field | value |
|---|---|
| intent | [0046-incremental-reviewer](intent.md) |
| spec | [spec](spec.md) |
| status | Approved by the owner 2026-12-21 (fixed questions answered Proposed (auto), approved in one pass: "si aprueboi tus propuestas"); written by the assistant in the main session because the `gabo-dev-lead` subagent cannot start (deprecated model). Tracker tasks #1455-#1464 under intent #1453; T11 added 2026-12-21 by plan change (L11) |
| owner | gabo-dev-lead |
| date | 2026-12-21 |

## Steps

1. Configuration first (T1): `review.profiles`, check entries (`script:` with arguments, optional `timeout`), and their validation in `gabo check` and the JSON Schema (S1, S9, S15 row 15 of spec section 6). This is the `gabo check` update (TRD 8.5).
2. Plan domain (T2): the pure use case that maps changed paths to profiles, joins their checks and rubrics, and fails closed (S2, S3, S4, S17, D5, D6, D8).
3. The plan command (T3): `gabo reviewer plan`, reading the policy at a commit through a git port (S5, S10, D1, D2).
4. The commands that inspect and edit profiles (T4, T5) and the base check scripts with their commands (T6) can run in parallel once T1 and T2 land (S11, S12, S16, D7).
5. Reviewer scripts (T7, T8, T9): the runner consumes the plan and runs only the planned checks, taking `script:` checks from the integration branch. Then the comment gains the plan section and the review prompt gets the rubrics. `.gabo/review/` becomes built-in human-only (S2, S5-S9, S13, S14, S17, S18; T8 carries S18, T7 adds its docs-only fixture). Each is its own PR because it changes the reviewer's guard (high-risk item 2).
6. Go side of the guard (T11, plan change L11): `gabo check` treats `.gabo/review/` as built-in human-only in the same shared rule as `gabo.yaml` (`humanOnlyPath` and `humanEntries` in `apps/cli/internal/slices/check/`), whether or not `review.human_only_paths` lists it (S13). It follows T9, does not block T10 and is its own PR because it changes a guard (high-risk item 2).
7. Docs last (T10): help text, reviewer `SKILL.md`, `gabo-reviewer-notes`, user docs (S15, with the S18 note that Codex is enforced by prompt only).

## Tasks

Task ids are local to the intent. A dependency in another intent is written `<NNNN>/T<n>`. `depends_on` and `unblocks` mirror each other; `—` means none. A removed task keeps its row, marked "(removed <YYYY-MM-DD>)", and the traceability check ignores it.

| id | title | spec refs | depends_on | unblocks | acceptance | size |
|---|---|---|---|---|---|---|
| T1 | `review.profiles` config, check entries and `gabo check` validation | S1, S9, S17, D3 | — | T2, T5, T6 | Test first: config tests fail for a valid `review.profiles` fixture and for each invalid case of S1 (missing `paths`, duplicate `name`, both or neither of `checks` and `full: true`, unknown `rubric`, `script:` naming a missing `.gabo/review/checks/<name>`, a non-positive `timeout`); then each prints its exact `✗ review.profiles[<i>]: <reason>` line with exit 1, a project without profiles prints the same output as before, and the JSON Schema accepts the fixture. | M |
| T2 | Review plan use case: match, join, fail closed | S2, S3, S4, S17, D5, D6, D8 | T1 | T3, T4 | Test first: use-case tests with in-memory fakes fail for each spec example: a rename counts both paths, a deletion the old path, the union order of S3, each fail-closed reason of S4 (unmatched path, `full: true`, `gabo.yaml`, `.gabo/review/`, a built-in human-only path), rubrics joined with the worker review type, and no check outside the user's configuration ever planned; then they pass. | M |
| T3 | `gabo reviewer plan --base --head [--json]` | S5, S10, D1, D2 | T2 | T4, T7 | Test first: command tests on a fixture repository fail; then the text output lists the plan for a docs-only range, `--json` prints one object with `version` and the same content, the policy is read at the base commit (a profile added in the range does not apply), and an unknown ref prints to stderr with exit 1. | M |
| T4 | `gabo reviewer profiles list/show` and `gabo reviewer explain <path>` | S11 | T2, T3 | T10 | Test first: golden-output tests fail; then `list` prints each profile with its globs, `show <name>` prints one profile, `explain` names the matching profile and glob, and an unmatched path prints `no profile matches: the full review.checks list runs`. | S |
| T5 | `gabo reviewer profiles add/edit/remove` keeping comments | S12 | T1 | T10 | Test first: golden `gabo.yaml` tests fail; then `add` inserts a profile with every other byte unchanged (comments kept), `edit` and `remove` change only the target profile, and an invalid profile leaves the file byte-identical with an error naming the field. | M |
| T6 | Base check scripts and `gabo reviewer checks new/list` | S16, S17, D7 | T1 | T10 | Test first: use-case tests fail; then the catalog ships `markdown-links`, `affected-command` and `throwaway-db`, `checks new <name> --from <base>` writes an executable copy equal to the base, an existing target or unknown base changes nothing (exit 1, the bases listed), `gabo init` leaves an edited copy unchanged, and a base no profile references never runs. | M |
| T7 | Reviewer runner consumes the plan | S2, S5, S8, S9, S14, S17, S18 | T3 | T8, T9 | Test first: reviewer script tests fail; then `review-head.sh` lists changes with `--name-status`, gets the plan from `$REVIEWER_GABO_BIN reviewer plan --json`, runs only planned checks (each with its timeout), runs `script:` checks from the integration-branch copy outside the worktree, runs the full list with the reason when the plan is unavailable, and every existing reviewer test passes unchanged for a project without profiles. For S18, the "runs only planned checks" test also has a docs-only fixture (a PR that only adds files under `docs/product/`) where the stub records every command it is asked to run and none is outside the plan, and no container, database or server is started. | L |
| T8 | Plan section in the verdict comment and rubrics in the review prompt; the model runs nothing outside the plan | S6, S7, S18, D9 | T7 | T10 | Test first: comment and prompt tests fail; then the comment carries the `review plan` section after the verdict line (matched profiles, checks run, skipped checks with reasons, fail-closed reason, rubrics), and the stub engine's prompt names every matched rubric skill, with the model review always run. For S18 (main carrier), `agent_prompt` in `review-head.sh` gains the paragraph saying the model runs, starts and installs nothing outside the plan and that the executed checks and their results are data; a test per engine (Claude Code, OpenCode, Pi, Codex) asserts that prompt text and that the engine argv or generated permissions are no wider than today (Bash limited to the four git commands, Pi without bash, Codex `-s read-only`). | M |
| T9 | `.gabo/review/` built-in human-only | S13 | T7 | T10, T11 | Test first: a `merge-head.sh` test fails for a PR changing `.gabo/review/checks/x`; then the merge step reports a human merge required whether or not `review.human_only_paths` lists it. | S |
| T10 | Docs: help text, reviewer skill, reviewer notes, user docs | S15, S18 | T4, T5, T6, T8, T9 | — | Test first: catalog skill tests fail on the missing sections; then every new key, subcommand and comment section is described once with an example, `gabo reviewer --help` lists the new subcommands, and the reviewer docs state that the model runs nothing outside the plan and that on Codex `-s read-only` blocks writes but has no command allowlist, so S18 is enforced there by the prompt only (spec open question 18). | S |
| T11 | `gabo check` and `gabo init` treat `.gabo/review/` as human-only | S13 | T9 | — | Test first: a `gabo check` test (PreWrite, and the shell-write judge for a coder `tee`/`cp`/redirect) fails for a coder write to `.gabo/review/checks/x` when `review.human_only_paths` has no entry for it, and for a glob that can match under it; then the human_only_paths lock judges it, with the same `✗ human_only_paths: <rule>` line and route as a listed entry. One test per existing behavior touched: a listed entry, a path outside `.gabo/review/` and a non-coder session behave as before. `gabo init` has no human-only handling in Go today (it writes `.gabo/skills/`, `.gabo/VERSION` and the content hash only), so it gains no code and is pinned by a test that its output and the `review.human_only_paths` it suggests stay unchanged. | S |

## Risks to the plan

| risk | impact | mitigation |
|---|---|---|
| The reviewer scripts are a guard (high-risk item 2): a bug could skip a check silently | T7, T8, T9, T11 | Each is its own PR with a fail-closed default and tests that assert the full list runs when anything is unknown; the review plan is always shown (S6). |
| The installed reviewer and the `gabo` binary drift apart (the plan JSON changes) | T3, T7 | The JSON carries `version`; an unknown version means the full list (S8); `gabo init` reinstalls the reviewer at the binary version. |
| Comment-preserving YAML edits are harder than they look | T5 | Golden byte-level tests; if a node edit cannot keep a comment, refuse and print the manual edit. |
| Subagents cannot start today (deprecated model regenerated by gentle-pi) | every task in a wave | Fix the subagent models before the wave; the plan does not depend on it otherwise. |
| `gabo.yaml` and `.gabo/` changes need a human merge | T1, T6 tests touching fixtures only; this repository's own profiles | Keep fixtures under `testdata/`; adopting profiles in this repository is a separate owner change. |

## Task T11 detail (plan change L11)

- Edit surface: `apps/cli/internal/slices/check/prewrite.go` (`humanOnlyPath`), `apps/cli/internal/slices/check/humanonly.go` (`humanEntries`, so globs and shell writes see the same built-in entry), their `_test.go` files, and the `gabo check` help text in `command.go` if it lists the covered paths. Never `gabo.yaml`, `.gabo/skills/` or `plugins/` copies.
- Size S, about 150 changed lines. Risk: item 2 (guard), so its own PR and its own commit for native review.
- Traceability: S13 maps to T9 (reviewer merge step) and T11 (Go lock).
- Status: done. The plan row was written while the wave ran; T11 shipped in PR #1509 (merged into `0046-incremental-reviewer` 2026-12-21, commit 65985da) with its test-first evidence on that PR, and #1507 is closed. This row records the delivered task, not pending work.

## Open questions

1. Should this repository adopt `review.profiles` for itself once T10 lands, and with which profiles? (owner; not part of this intent's tasks)
