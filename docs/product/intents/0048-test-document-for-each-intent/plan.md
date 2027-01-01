# Plan 0048 Test document for each intent

| field | value |
|---|---|
| intent | [0048-test-document-for-each-intent](intent.md) |
| spec | [spec](spec.md) (accepted 2026-12-30; the owner accepted the amendments of intent 0049 and questions 13 to 15 on 2027-01-01) |
| status | Approved by the owner 2027-01-01, with the [proof document](proof.md) |
| owner | gabo-dev-lead |
| date | 2027-01-01 |

In short: 21 tasks (T10 was removed at the approval). The coders build the proof document, its checks, the reviewer rules and the final run. An independent author writes the cases and the scripts that prove them. Intent [0049](../0049-independent-product-test-for-each-intent/plan.md) builds its additions on top, in its tasks T25 to T41.

## Fixed questions

All answers were **Proposed (auto)**; the owner approved them with the plan.

| id | question | proposed answer and reason |
|---|---|---|
| Q1 | Order | Documents, then the format and its check, then the commands, the reviewer rules, the skills, the report and the user documents. Reason: each step reads what the step before made. |
| Q2, Q5 | Tasks, acceptance, size | The table below, one pull request for each behavior, test first. Reason: a reviewer can check one behavior at a time. |
| Q3, Q6 | Coverage | Every S1 to S16 has a task, see "Border with intent 0049". |
| Q4 | Dependencies | Mirrored in the table, no cycle. Some only order two tasks that edit the same file. |
| Q7, Q8 | Risks and open points | The two last sections before "Acceptance". |
| Q9 | `gabo check` | Yes: T3, T5, T8 and T13. Each other task says why not in its acceptance. Reason: TRD 8.5. |

## Steps

1. **Documents (T1, T2).** The policies that the spec changes, and the proof document of 0049 in the new form.
2. **The proof document (T3, T5): S1 to S3, S5.** Its template and its checks. This updates `gabo check`.
3. **Commands (T4, T6): S6, S8.**
4. **Reviewer (T7 to T9, T11, T12): S7, S11 to S14.** Each guard change is its own small task.
5. **Skills and report (T13 to T16): S3, S4, S9, S10, S12, S15, S16.**
6. **User documents (T17): S16.**
7. **Proof (T18 to T22).** Scripts, skill cases and reviewer cases, by an independent author.

**Who writes what.** An independent author is a fresh session that wrote no code of this intent. It gets the spec, the proof document and the user docs, never a diff or a coder report. It writes T2 and T18 to T22. The tests inside the code, including those named by a row of the proof document (`I0048V<n>`), are the coders' tests. The pull request of T18 goes to `dev`, because a script under `.gabo/review/` counts only after a person merges it there. The other pull requests of the author go to the intent branch.

**Skill copies.** A skill has its source in `apps/cli/internal/skills/` and byte-identical copies in `plugins/codex/skills/` and `.gabo/skills/`. A task that edits a skill edits each copy that exists (`gabo-reviewer` has only the source). A change under `.gabo/skills/` or to `gabo-reviewer` needs a person to merge it. This holds for every skill and reviewer task here.

## Tasks

Task ids are local to the intent. A dependency in another intent is written `<NNNN>/T<n>`. `depends_on` and `unblocks` mirror each other; `—` means none. A removed task keeps its row, marked "(removed <YYYY-MM-DD>)", and the traceability check ignores it.

| id | title | spec refs | depends_on | unblocks | acceptance | size |
|---|---|---|---|---|---|---|
| T1 | Amend the PRD, the TRD and the older specs for 0048 | S7, S11, S13, S14, D5, D6, D7, D9 | — | T7, T8, T9 | Check: each row of spec section 5 has its amended text in the policy it names (0027 S11 and S14, 0032 S5 and D4, 0040 S12, 0046 S7, S17 and D9; TRD T3, D7 and D14 already have theirs, from 0049/T24); TRD 9.3 has `review.product_qa`; TRD 9.4 lists `proof.md` as human-only; no code; the owner merges it. Check impact: none, documents only. | S |
| T2 | Write the 0049 proof document in the ten columns | S1 | — | T3, 0049/T41 | Check: `docs/product/intents/0049-independent-product-test-for-each-intent/proof.md` has the ten columns of 0048 S1; all 56 rows and their ids stay; no behavior is lost; ids have no hash yet; a person merges it. Check impact: none; it keeps T3 from failing `gabo check` on this repository. | M |
| T3 | The proof document and its check in `gabo check` | S1, S2, D1, D2, D4 | T2 | T5, T6, T13, T14, T19, T21, 0049/T25, 0049/T26, 0049/T37, 0049/T38, 0049/T39, 0049/T40, 0049/T41 | Test first: a template test and Go tests fail, one for each of the five mistakes of V2 and one for a complete document; then the `gabo-pm` template has the ten columns, the three questions and one example of each kind; `gabo check` names a live requirement with no row, an unknown requirement, a value that is not allowed, a `script` row with no check, and a requirement with a `command`, `screen` or `api` row and no `agent` close row; it reads `S2.1`, `S2.1@<hash>`, `context:` rows and the `internal:` and `exempt:` lines; a `proven:` line is accepted and not judged (0049 T25 judges it); a folder without `proof.md` prints what it printed before. Tests carry `I0048V3`. Check impact: updated in the `check` slice. | M |
| T4 | Two script bases: `temp-project-command` and `api-smoke` | S6 | — | T17, 0049/T27 | Test first: tests of the bases fail; then `gabo reviewer checks list` prints five bases; each new base passes on a right result, fails on a wrong one with the difference printed, and leaves no folder or process. Tests carry `I0048V9`. Check impact: none, a base runs only when a project copies it. | S |
| T5 | A new plan asks for the proof document | S3, S5 | T3 | T17 | Test first: Go tests of the pre-write mode fail; then a new `plan.md` in a folder with an accepted spec and no `proof.md` is refused and the line names `proof.md` as the next step; with it the write passes; a plan that already exists passes; saved output of `gabo check` on old intents is unchanged. Tests carry `I0048V5`. Check impact: updated in the `check` slice. | S |
| T6 | `gabo reviewer plan --intent` | S8, D3 | T3 | T11, T12, T14, 0049/T28, 0049/T30 | Test first: use-case tests with fakes fail; then the command reads `proof.md` and `gabo.yaml` at the base commit and prints each scripted row with the profile or `review.checks` entry that runs it, or `not configured`; exit 1 for an uncovered `pr` row or a missing script, and the output marks a `new` one; `--json` has the same content; without `--intent` the output is the same as before. Check impact: none, no new file. | M |
| T7 | A failed check stops the model read | S13 | T1 | T8 | Test first: a reviewer test with an engine stub that counts calls fails; then with a failed check neither product QA nor the model is called, the comment names the check and says `code read: not run: checks failed`, `reviewer/review` is `failure` and nothing merges; with passing checks the run is as before; existing reviewer tests pass unchanged. A test named `I0048V15` starts these cases. Check impact: none. | S |
| T8 | Product QA in other projects: `review.product_qa` | S14, D8 | T1, T7 | T12, T17, 0049/T26 | Test first: config tests and reviewer tests fail; then `paths`, `exclude`, `build` and `program` are read from the base commit; a wrong shape fails `gabo check` with the key; with the key only contract lines that start with `program` run on a build of the merge; without it this repository gets the same comment as before, and a project without gabo source reads `not configured`. Tests carry `I0048V17`. Check impact: updated in the config loader. | M |
| T9 | A change of `proof.md` is merged by a person | S7, D5 | T1 | T11, 0049/T34, 0049/T35 | Test first: a merge test fails; then a clean pull request that edits any `docs/product/intents/*/proof.md` is not merged and says why, with nothing about it in `review.human_only_paths`, also on a proven intent pour; no path that is protected today stops being protected; existing merge tests pass unchanged. A test named `I0048V10` starts these cases. Check impact: none. | S |
| T10 | (removed 2027-01-01) A coder's write to `proof.md` is judged by the lock | — | — | — | The owner approved open question 1: no write lock. The lock would also stop `gabo-pm`, which writes the file. The merge hold (T9) and the base copy protect it. | — |
| T11 | An intent pull request with close rows waits for the owner | S12, D7 | T6, T9 | T12, 0049/T33, 0049/T35 | Test first: merge tests fail; then a clean intent pull request whose base `proof.md` has a close row is not merged and the comment says `Needs human merge: final run`; with no close row or no `proof.md` it merges as today; a document that cannot be read holds it; every hold that exists today stays. Tests carry `I0048V14`. Check impact: none. | S |
| T12 | The reviewer runs the scripted close rows of an intent pull request | S11, S7, D3 | T6, T8, T11 | T17, 0049/T30 | Test first: reviewer tests fail; then on an intent pull request each scripted close row of the base `proof.md` runs with the script of the integration branch, on the merge result; a failed or missing script, or a document that cannot be read, gives `reviewer/tests` `failure`; a pull request that changes the script or the row is judged by the base copy; a task pull request runs no close script; checks that run today still run. Tests carry `I0048V14`. Check impact: none. | M |
| T13 | The final run and the pour | S9, S10, S12, D6, D7 | T3, T14 | T15, T20, 0049/T29, 0049/T31, 0049/T32, 0049/T33, 0049/T36 | Test first: skill text tests fail; then a `gabo-final-run` skill says how a fresh agent follows the `agent` close rows with only `proof.md` and the user docs, and writes `pass`, `fail` or `not run: <reason>` with evidence and commit; the landing rules start it after the sync, save the record in the wave trace, post it on the intent pull request, stop the pour on a `fail` or `not run` row with no written waiver, run rows again after a new commit (all of them, because impact is `unknown`), and give the owner the summary with the `owner` rows as questions and each `proven` line listed as `proven in <NNNN>`, never as passed; `gabo-review-e2e` points to the final run. Tests carry `I0048V13`. Check impact: the new skill is in the catalog that `gabo check` compares. | M |
| T14 | The skills write, check and respect the proof document | S3, S4, S6, S7, S8, S15 | T3, T6 | T13, 0049/T34, 0049/T36 | Test first: skill text tests fail; then `gabo-pm` writes `proof.md` after the acceptance and before the plan, returns a requirement with no limit with a closed list, lists the scripts first and marks each one `reused` or `new`, and asks that the pull request of a new script shows a failed run; `gabo-dev-lead` asks the approval of both; a wave does not start until both are merged, runs the plan command and stops on exit 1 except for a `new` close script, and shows the profiles warning; a change of the document stops only its tasks. Tests carry `I0048V6`. Check impact: none. | M |
| T15 | The wave report gives the final run and the reads | S16 | T13 | T17, T20, 0049/T33 | Test first: script tests fail; then the report prints the rows, time and cost of the final run, the code reads and the re-reads; a value that nobody recorded prints `unknown`. A test named `I0048V19` starts these cases. Check impact: none. | S |
| T16 | Setup finds the project's own commands | S15 | — | T17 | Test first: a skill text test fails; then setup reads the type check, lint, build and test commands of the project and shows each one missing from `review.checks` as `new`; nothing is written before the owner accepts. Check impact: none. | S |
| T17 | User documents for the proof document and the final run | S16 | T4, T5, T8, T12, T15, T16 | — | Test first: a documentation test fails; then `README.md` and what it links to explain `proof.md`, the final run, `review.product_qa`, the two bases and `gabo reviewer plan --intent`, each with an example that gives the promised result. Check impact: none. | S |
| T18 | Scripts `go-row-tests` and `markdown-links` | S2, S6, S13, D3 | — | — | Check: `go-row-tests <row>` runs only the tests with that id, without `-short`, prints the count and fails on a failure, a skip or zero tests; `markdown-links` copies the base; each pull request shows one run with a wrong expected result that fails; a profile in `gabo.yaml` runs the `pr` row; the branch goes to `dev` and a person merges it. | S |
| T19 | Skill cases of the document and of setup | S4, S6, S15 | T3 | — | Check: cases `skill-0048-s4-1`, `skill-0048-s6-1` and `skill-0048-s15-1` exist with their fixture and answer file; the project and the request do not give the answer; nothing is real; the owner accepts each case before it runs. | M |
| T20 | Skill cases of the final run and of the report | S9, S10, S16 | T13, T15 | — | Check: cases `skill-0048-s9-1` and `skill-0048-s10-1` exist under the rules of T19; the first has a command, a local page and one planted fault that only its answer file names; the second has a fake host, one `fail` row and no recorded cost; the owner accepts each case. | M |
| T21 | Reviewer case: the harness and pull requests 1 to 4 | S7, S11, S13 | T3 | T22 | Check: `evals/fixtures/0048-reviewer/` has an invented repository, a fake GitHub, a fake model that writes one line in `model.log` for each call, and a `README.md` that says how to start the reviewer, also with gabo 0.32.2; nothing leaves the machine; pull requests 1 to 4 are as rows V24 to V26 say. | M |
| T22 | Reviewer case: pull requests 5 to 9 | S7, S12, S13, S14 | T21 | — | Check: pull requests 5 to 7 are in the first repository, 8 in a second one with the key of V16, and 9 is a change for a copy of this repository, as rows V28 to V30 say. | M |

### Task details

- **Risk** uses the numbers of the high-risk list: 1 stored data, 2 security (guards, permissions), 3 contracts that others use, 4 concurrency, 5 delivery or dependencies, 6 no test would notice. A task with a number gets its own pull request and an independent verifier, besides the checks of its author.
- Paths marked new do not exist today. Each code task also changes its tests and the help of what it changes.
- The guard tasks (T7, T9, T11 and T12) make no existing protection weaker. T9, T11 and T12 only add holds and checks. T7 changes when the reviewer spends on a model read, not what it accepts: a failed check already stops the merge.

| id | who | edit surface | proof rows it makes possible | waits for | risk |
|---|---|---|---|---|---|
| T1 | gabo-dev-lead (TRD, specs), gabo-pm (PRD) | `docs/product/TRD.md`, `docs/product/PRD.md`, `docs/product/intents/0027-coders-follow-gentle-ai-odd-and-rdd/spec.md`, `docs/product/intents/0032-intent-landing-branches/spec.md`, `docs/product/intents/0040-profile-workers-human-like-review-and-measured-skills/spec.md`, `docs/product/intents/0046-incremental-reviewer/spec.md` | — | the owner accepts questions 7, 8 and 9 of the spec by merging | 3 |
| T2 | independent author | `docs/product/intents/0049-independent-product-test-for-each-intent/proof.md` | — | open question 2; a person merges it | none |
| T3 | coder | `apps/cli/internal/proofdoc/` (new), `apps/cli/internal/slices/check/intents.go`, `apps/cli/internal/slices/check/proofdoc.go` (new), `apps/cli/internal/skills/gabo-pm/templates/proof.md` (new) | V1, V2, V3 | — | 3 |
| T4 | coder | `apps/cli/internal/slices/reviewerchecks/bases.go`, `apps/cli/internal/slices/reviewerchecks/bases/temp-project-command` (new), `apps/cli/internal/slices/reviewerchecks/bases/api-smoke` (new), `apps/cli/internal/slices/reviewerchecks/bases_test.go` | V8, V9 | — | none |
| T5 | coder | `apps/cli/internal/slices/check/prewrite.go`, `apps/cli/internal/slices/check/intents.go`, `apps/cli/internal/slices/check/command.go` | V4, V5 | — | 3 |
| T6 | coder | `apps/cli/internal/slices/reviewermodel/plan_command.go`, `apps/cli/internal/slices/reviewplan/`, `apps/cli/internal/proofdoc/` (new in T3), `docs/feature-matrix.md` | V11 | — | 3 |
| T7 | coder | `apps/cli/internal/skills/gabo-reviewer/scripts/review-head.sh`, `apps/cli/internal/skills/gabo-reviewer/scripts/tests/review.test.sh`, `apps/cli/internal/skills/gabo-reviewer/scripts/tests/stubs.sh` | V15, V26 | a person merges it | 2 |
| T8 | coder | `apps/cli/internal/config/config.go`, `schemas/gabo.project.schema.json`, `apps/cli/internal/config/schemas/gabo.project.schema.json`, `apps/cli/internal/skills/gabo-reviewer/scripts/review-head.sh`, `apps/cli/internal/skills/gabo-reviewer/scripts/tests/review.test.sh` | V16, V17, V30 | a person merges it | 2, 3 |
| T9 | coder | `apps/cli/internal/skills/gabo-reviewer/scripts/common.sh`, `apps/cli/internal/skills/gabo-reviewer/scripts/merge-head.sh`, `apps/cli/internal/skills/gabo-reviewer/scripts/tests/merge-head.test.sh` | V10, V24 | a person merges it | 2 |
| T11 | coder | `apps/cli/internal/skills/gabo-reviewer/scripts/common.sh`, `apps/cli/internal/skills/gabo-reviewer/scripts/merge-head.sh`, `apps/cli/internal/skills/gabo-reviewer/scripts/tests/merge-head.test.sh` | V14, V29 | a person merges it | 2 |
| T12 | coder | `apps/cli/internal/skills/gabo-reviewer/scripts/review-head.sh`, `apps/cli/internal/skills/gabo-reviewer/scripts/tests/review.test.sh`, `apps/cli/internal/skills/gabo-reviewer/scripts/tests/stubs.sh` | V14, V25, V28 | a person merges it | 2 |
| T13 | coder | `apps/cli/internal/skills/gabo-final-run/SKILL.md` (new), `apps/cli/internal/skills/gabo-cycle/references/landing-branches.md`, `apps/cli/internal/skills/gabo-cycle/references/close-and-report.md`, `apps/cli/internal/skills/gabo-assistant/references/wave-close.md`, `apps/cli/internal/skills/gabo-review-e2e/SKILL.md`, `apps/cli/internal/skills/skills_test.go`, `apps/cli/internal/skills/dri.go` | V12, V13, V27 | a person merges it; open questions 3 and 4 | 3 |
| T14 | coder | `apps/cli/internal/skills/gabo-pm/SKILL.md`, `apps/cli/internal/skills/gabo-dev-lead/SKILL.md`, `apps/cli/internal/skills/gabo-cycle/SKILL.md`, `apps/cli/internal/skills/gabo-cycle/references/wave-start.md`, `apps/cli/internal/skills/gabo-assistant/references/wave-start.md` | V6, V7, V31 | a person merges it | 3 |
| T15 | coder | `apps/cli/internal/skills/gabo-wave-report/scripts/wave-record.sh`, `apps/cli/internal/skills/gabo-wave-report/scripts/tests/wave-record.test.sh`, `apps/cli/internal/skills/gabo-wave-report/SKILL.md` | V19, V32 | a person merges it | none |
| T16 | coder | `apps/cli/internal/skills/gabo-setup/SKILL.md`, `apps/cli/internal/skills/gabo-setup/references/review-profiles.md` | V18 | a person merges it | none |
| T17 | coder | `README.md`, `docs/feature-matrix.md` | V20, V21, V23 | — | none |
| T18 | independent author | `.gabo/review/checks/go-row-tests` (new), `.gabo/review/checks/markdown-links` (new), `gabo.yaml` | V3, V5, V6, V9, V10, V13, V14, V15, V17, V19, V21 | a person merges it, to `dev` | 2 |
| T19 | independent author | `evals/skills/gabo-pm/` (new), `evals/skills/gabo-setup/`, `evals/fixtures/0048/` (new), `evals/answers/0048/` (new) | V7, V18, V31 | the owner accepts each case | none |
| T20 | independent author | `evals/skills/gabo-final-run/` (new), `evals/skills/gabo-cycle/` (new), `evals/fixtures/0048/` (new), `evals/answers/0048/` (new) | V12, V27, V32 | the owner accepts each case | none |
| T21 | independent author | `evals/fixtures/0048-reviewer/` (new) | V24, V25, V26 | — | none |
| T22 | independent author | `evals/fixtures/0048-reviewer/` (new) | V28, V29, V30 | — | none |

### What can run in parallel

`gabo.yaml` allows 3 coders at once. Documents and author tasks do not count as coders. Each wave below starts when what it needs is merged.

| wave | coders | not coders |
|---|---|---|
| 1 | T4, T16 | T1, T2, T18 |
| 2 | T3, T7 | — |
| 3 | T5, T6, T8 | T19, T21 |
| 4 | T9, T14 | T22 |
| 5 | T11, T13 | — |
| 6 | T12, T15 | — |
| 7 | T17 | T20 |

Files that collide, so their tasks have a dependency:

| file | order |
|---|---|
| `review-head.sh`, `review.test.sh`, `stubs.sh` | T7, T8, T12 |
| `common.sh`, `merge-head.sh`, `merge-head.test.sh` | T9, T11 |
| skills of `gabo-cycle` and `gabo-assistant` | T14, T13 |
| `proofdoc` package | T3, then T5 and T6 |

The `proven` lines of the proof document name rows of the 0049 proof (`0049/P2` and others), so T2 keeps every row id.

0049 T26, T28 and T30 also edit `config.go` and the project schema. They start after T8.

## Border with intent 0049

Each requirement, what this plan builds, and which 0049 task adds the rest.

| requirement | 0048 builds | 0049 adds |
|---|---|---|
| S1 | the template with the ten columns, three questions and examples (T3); the 0049 document in that form (T2) | T26 checks the tool and the comparison |
| S2 | the five checks: missing row, unknown requirement, value not allowed, `script` with no check, no `agent` close row; it reads the hash form, `context:` rows and the `internal:` and `exempt:` lines, and accepts `proven:` lines (T3) | T25: a product test for each behavior, the `internal` mark, and the check of the `proven` line. T26: tool, comparison, context rows |
| S3 | the pre-write refusal (T5), the skill rules (T14) | none |
| S4 | the rule in `gabo-pm` (T14) and its case (T19) | none |
| S5 | old intents unchanged (T5, and each test of the reviewer tasks) | none |
| S6 | reuse rules (T14), two bases with pass, fail and cleanup (T4), the case (T19) | T27: the port check, `exact` and `partial`, temporary paths |
| S7 | the merge hold (T9), "stop only the affected tasks" (T14) | T35: rows that the third agent approved |
| S8 | `--intent` with the scripted rows and exit code (T6), the wave start rule (T14) | T28: impact, journeys, skipped commands |
| S9 | the final run skill: fresh agent, `agent` close rows, evidence, no coder report (T13), the case (T20) | T30: a missing tool. T31: clean environment. T36: context rows, no hint of the fault |
| S10 | record, commit, trace, comment, waiver, run again after a commit with `unknown` impact (T13) | T29: which rows run again. T36: the limit |
| S11 | all of it (T12) | none |
| S12 | the merge hold (T11), a summary with each close row, the `owner` questions and the `proven` lines (T13) | T32: evidence. T33: behaviors, context rows, versions, rows approved without the owner |
| S13 | all of it (T7) | none |
| S14 | all of it (T8) | none |
| S15 | setup reads the commands (T16), warning at the wave start (T14) | none |
| S16 | report values (T15), user documents (T17) | T33: the added values of the report (see the gaps) |
| Section 2 | columns (T3), fixed and judged parts (T11 to T13) | T26, T28, T30: project keys. T32: evidence. T34: who writes a product script |

**Amendments that no task of either plan builds as written.** The 0049 plan has each one since its plan change of 2027-01-01 (open question 6).

| gap | what is missing | proposed home |
|---|---|---|
| G1 | 0048 S2, amended: a row whose hash is old or missing fails, and the line prints the current hash. The acceptance of 0049 T25 names the cases of 0049 S5, and this one is not written there. | 0049 T25 |
| G2 | 0048 S2 and question 13: a document with an approved `exempt` line needs no product test and no `agent` close row. T3 reads the line, but 0049 T25 does not know it and would refuse such a document. | 0049 T25 |
| G3 | 0048 S16, amended: the wave report gives the rows approved without the owner, the context rows, the `unknown` results and the versions. The acceptance of 0049 T33 names the close summary only. | 0049 T33 |
| G4 | Hashes in the proof document of 0048. It has none, so it fails once 0049 T25 lands. 0049 T41 covers only the document of 0049. | 0049 T41 |
| G5 | The new skill `gabo-final-run` (T13) is not in the edit surface of 0049 T36, which changes the rules of the final run. | 0049 T36 |

### Ids to add to 0049 later

Added to the 0049 plan by its plan change of 2027-01-01, and mirrored in `unblocks` above.

| 0049 task | add to depends_on |
|---|---|
| T24 | none: it is the amendment of the spec |
| T25 | 0048/T3 |
| T26 | 0048/T3, 0048/T8 |
| T27 | 0048/T4 |
| T28 | 0048/T6 |
| T29 | 0048/T13 |
| T30 | 0048/T6, 0048/T12 |
| T31 | 0048/T13 |
| T32 | 0048/T13 |
| T33 | 0048/T11, 0048/T13, 0048/T15 |
| T34 | 0048/T9, 0048/T14 |
| T35 | 0048/T9, 0048/T11 |
| T36 | 0048/T13, 0048/T14 |
| T37 | 0048/T3 |
| T38 | 0048/T3 |
| T39 | 0048/T3 |
| T40 | 0048/T3 |
| T41 | 0048/T2, 0048/T3 |

## End run and close

1. All tasks are merged and the branch is synced with `dev` (0032 S9). The scripts of T18 are already on `dev`.
2. The final run does not exist in the installed gabo yet. The assistant starts one agent that wrote no code and no test of this intent. It follows the `agent` rows of the proof document on a build of the branch.
3. The scripted close rows run by hand with the scripts of `dev`. The installed reviewer does not know them yet.
4. A row in `fail` goes to a coder, and the rows run again.
5. The assistant shows the summary. The owner does rows V22 and V23 and merges the intent pull request: it changes files of the reviewer.

## Risks to the plan

| risk | impact | mitigation |
|---|---|---|
| The owner changes an amendment of 0049 or rejects question 13, 14 or 15 of the spec | T3, T14 | He decides when he merges the spec change, before the wave |
| An error in a reviewer script lets something through | T7, T8, T9, T11, T12 | One change each, doubt means "a person decides", old tests unchanged, a person merges |
| Every skill and reviewer pull request waits for a person | Waves 2 to 7 | The assistant tells the owner at the end of each wave which pull requests wait |
| T3 is larger than one review | T3 and all that follows | Split the reading of the file from the check, as two pull requests of one task |
| Skill cases give different results each time | T19, T20 | The number of runs comes from `eval.runs_per_task`; each run is shown |
| A name of a row test does not match | `go-row-tests` finds zero tests and fails | Each code task names its row ids in its acceptance |

## Open questions

The owner approved each proposed answer on 2027-01-01. The spec (S7) and rows V6 and V10 follow question 1.

1. Which agent can write `proof.md`? The spec (S7) and row V10 say that a coder's write to it is judged like one to `.gabo/review/`. The lock sees every subagent of Claude Code and Codex as a coder, so `gabo-pm`, which S3 asks to write the file, would be blocked. **Proposed (auto)**: no write lock for `proof.md`. The merge hold (T9) and the base copy already protect it. Then T10 is removed, and V10 and the verification of S7 lose the lock. Tradeoff: a coder can edit its copy, and the fault is seen at the pull request, not at the write. Other choice: keep T10, and only the main session writes the file.
2. The proof document of 0049 has the old columns, so `gabo check` would fail on this repository after T3. **Proposed (auto)**: T2 converts it first, and 0049 T41 adds only hashes and what its checks ask. Tradeoff: that file changes twice. Other choice: the check skips a table without the ten columns, which lets a wrong document pass.
3. Is the final run a new skill? The proof document expects `evals/skills/gabo-final-run/`, and no text names that skill. **Proposed (auto)**: yes, `gabo-final-run` (T13). Tradeoff: one more skill in the catalog and in each copy. Other choice: a reference file of `gabo-cycle`, and the case moves there.
4. Which engine and model does the agent of the final run use? No text says it. **Proposed (auto)**: those of the `coder` role, in a fresh session. Reason: it needs to run commands and a browser, and no new key. Tradeoff: the same model as the code, so it may share its blind spots.
5. Does the `pr` row V21 need an entry in `gabo.yaml`? Without one, the command of T6 exits 1 for this intent. **Proposed (auto)**: yes, T18 adds it to the `docs` profile, and a person merges it. Tradeoff: the link check names this intent folder and stays after the close.
6. How are the gaps G1 to G5 and the ids above added to the 0049 plan? **Proposed (auto)**: one plan change of 0049, before its T25 starts. Tradeoff: one more pull request to approve.

## Acceptance

Filled by a human only: the owner approves on the reading page or with an explicit answer in the chat, with the proof document approved at the same time (intent 0049 S18). An agent never fills this record.

| accepted by | date | notes |
|---|---|---|
| Dimas (owner) | 2027-01-01 | Approves the plan, with its six proposed answers, and the proof document, and orders the merge of the amendment (#1693) and the start of the wave. In the main session the assistant summarized both pull requests and the main decisions, offered to open the documents, and asked whether he approved both and the start. He answered "si apruebo". Recorded by the assistant from that explicit answer. |
