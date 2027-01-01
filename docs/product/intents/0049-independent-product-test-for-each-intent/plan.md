# Plan 0049 Independent product test for each intent

| field | value |
|---|---|
| intent | [0049-independent-product-test-for-each-intent](intent.md) |
| spec | [spec](spec.md) (S1 to S19 accepted by the owner 2026-12-31) |
| status | Approved by the owner 2026-12-31 ("aprobados"), with the proposed answers of the fixed questions and of the open questions below. The owner ordered the wave on 2026-12-31 ("inicia la nueva ola pera mejorar los test", then "inicia la ola en automatico"). Intent issue: [#1610](https://github.com/testeos-z/gabo-ai/issues/1610) |
| owner | gabo-dev-lead |
| date | 2026-12-31 |

In short: 43 tasks in two parts. Part one (T1 to T23, T42 and T43) gives shorter final reports, slow check lines and the reading page; it does not need intent 0048. Part two (T24 to T41) gives the product tests of a complete intent; it waits for 0048. The [proof document](proof.md) says how a person sees each result.

## Steps

1. **Gates (T1 to T4).** T1 and T2 change the PRD and the TRD, and wait for the owner. T3 completes the design of the page. T4 gives a way to run one skill case.
2. **Final report (T5 to T9): S14.** The record, the selection by the review plan, the reuse, the results of the reviewer, and the rules in the skills.
3. **Slow checks (T10): S15.**
4. **Reading and approving (T11 to T19): S16 to S19.** The keys and questions, the comparison, the page, the server, the command, the approval, and the rules of the assistant.
5. **Tests of part one (T20 to T23).** An independent author writes the first cases and the three scripts.
6. **Amend 0048 (T24).** Nothing after this step starts before 0048 is on `dev`, and each task also waits for the 0048 requirement named in "Task details".
7. **Rows of the proof document (T25 to T30): S5 to S8, S10, S12.**
8. **Final run and summary (T31 to T36): S2 to S4, S6, S8, S9, S11 to S13.**
9. **Tests of part two (T37 to T41).** The same rules as step 5.
10. **`gabo check` update (TRD 8.5):** T11 (reading keys), T25 and T26 (proof document). T17 keeps its output valid. The other tasks add nothing that `gabo check` should verify.

**Limits (accepted, spec question 3).** At most 3 final runs for this intent, and at most 2 attempts of the author for each behavior. When a limit is reached, the owner decides.

**Who writes what.** An independent author is a fresh `gabo-pm` session that wrote no code of this intent. It gets the spec, the proof document and the user docs, never a diff or a coder report. It may draft T22 and T23 while the code is built; their dependencies only hold the last step, because a script must run once on the real build before a person merges it.

## Tasks

Task ids are local to the intent. A dependency in another intent is written `<NNNN>/T<n>`. `depends_on` and `unblocks` mirror each other; `—` means none. A removed task keeps its row, marked "(removed <YYYY-MM-DD>)", and the traceability check ignores it.

Intent 0048 has no plan, so it has no task ids to cite. When its plan exists, its ids are added to `depends_on` of T24 to T41, through a plan change.

| id | title | spec refs | depends_on | unblocks | acceptance | size |
|---|---|---|---|---|---|---|
| T1 | PRD and TRD change for S14, S15 and the third agent | S3, S14, S15, D3, D6, D7 | — | T5, T6, T10, T20, T34 | Check: every row of spec section 5 about TRD 9.2, TRD D8, PRD R27, 0046 D9 and S17, 0040 S27, and 0027 S8 and S18 has its amended text; TRD 9.2 holds the exact shape of a `reused` entry, of a `not run` entry and of the slow check line, and names the command with which the reviewer writes its results (open question 4); no code in the PR; the owner merges it. | S |
| T2 | PRD and TRD change for reading and approving | S16, S17, S18, S19, D8, D9, D10 | — | T11, T13, T15, T17, T21 | Check: PRD 10.1, 10.2 and R31, and TRD D18, D24 and 9.3, have the amended text of spec section 5; the TRD gives the exact forms of `gabo read` (open, translation, chat answer, close), the two `reading` keys with their values, and the Markdown library if one is added; no code in the PR; the owner merges it. | S |
| T3 | Design of the reading page | S17, S18, S19 | — | T14, T18 | Check: spec section 3 has the components with their states, the keyboard order, the confirmation of the button, the marks of a translation, and the text of each error case; every state of S17 to S19 has a place on the page; no requirement text changes; the owner merges it. | S |
| T4 | Run one skill case | S2, S3, S4, S6, S8, S9, S11, S12 | — | T12, T19, T20, T34, T36 | Test first: script tests with a fake engine fail; then one command runs one case of `evals/skills/` in a scratch copy of its fixture project, prints one line for each check and keeps the output; a case with no acceptance record, no fixture or no check is refused; the answer file is never copied to the scratch project; `check` and `run` print the same as before. | M |
| T5 | Record of the checks that ran | S14, D6 | T1 | T7, T8 | Test first: Go tests with a fake clock fail; then a result is found only with the same identity (commit content, command, content of its script, machine, gabo version, names set in `review.check_env`), when it passed and is less than 24 hours old: found at 23:59, not at 24:00; an unreadable record reads as no result; two writers at once leave one whole record; the file is outside the repository and only its user can read it. | M |
| T6 | The final report runs only what the review plan selects | S14 | T1 | T7 | Test first: CLI tests on a fixture repository fail; then a task that changes only documentation runs only the checks of `docs`, and each other `review.checks` command has an entry `not run: no matched profile needs it` with exit -1; no profiles, an unknown base or an uncommitted change runs the full list; a `script:` check runs from its base copy; `gabo reviewer plan` prints the same as before; the outcome still validates. | M |
| T7 | The final report reuses a proven result | S14, D6 | T5, T6 | T9, T22 | Test first: use-case tests with fakes fail, one for each case of S14; then a second run on the same commit starts no passed check, and its entry keeps output and exit code and shows `reused` with who, commit and time; an uncommitted change, another command, another version, an earlier failure or 24 hours runs it again; a merge with other content is not reused; the schema accepts `reused` as optional and an old outcome still validates. | M |
| T8 | The reviewer writes its results | S14 | T5 | T22 | Test first: a reviewer script test fails; then each check that ran on the merge leaves a record with `reviewer`, its seconds and the content of the merge; values of `review.check_env` are removed from the kept output; an older gabo, or a record that cannot be written, changes neither the verdict nor the comment; with passing results of the coder the reviewer still runs its whole plan; existing reviewer tests pass unchanged. | M |
| T9 | Rules of the coder and of the done gate for the new entries | S1, S14 | T7 | — | Test first: skill text tests fail; then the coder skill, its two agent prompts and the done gate describe `reused` and `not run`; the gate accepts `not run` only with the reason of the plan; no other duty of the coder changes, and the other coder and gate tests pass unchanged. | S |
| T10 | Slow checks in the wave report | S15, D7 | T1 | T22, T33 | Test first: script tests fail, one for each case; then 121 seconds gives one line and 120 none; 60 to 80 gives one line with both times; 10 to 18 gives none; 100 to 124 gives the line of a check over 120 seconds, without "was"; a failed check never counts as grown; the first reviewed task is found also when an earlier wave of the intent has another run id; the line is in the report and in its summary; merge tests pass unchanged. | M |
| T11 | The two reading keys | S16 | T2 | T12, T16 | Test first: config tests fail; then `reading.languages` and `reading.place` are read from the user files only; in `gabo.yaml` they are ignored with one warning; a bad language or place fails `gabo check` with the key and the file; `gabo config show` prints both; a file without them works as before. | S |
| T12 | The two questions and the `open page` adapter | S16, D9 | T4, T11 | T19 | Test first: skill text tests and one skill eval fail; then both questions are asked at setup, or at the first document, with no value chosen in advance; the answers go to the global user file and can be changed at any time; a contract with the one operation `open page` says how a tool is used, with Orca only as an example; a tool without adapter gives the link. | M |
| T13 | Compare a translation with its original | S17, D10 | T2 | T14 | Test first: Go tests fail; then a program lists headings, table rows and ids of a document, and refuses a translation that lacks, adds or reorders one, with the reason; a changed code block, number or quote is refused too. | M |
| T14 | The document as an HTML page | S17 | T3, T13 | T16 | Test first: Go tests fail; then intent, spec, plan and proof document each give a page with the original and each accepted language, the mark of a translation, and the reason of each language left out; HTML inside the document is shown as text; the page loads nothing from outside and runs no script of the document. | M |
| T15 | The local server of the page | S17, S18, S19 | T2 | T16 | Test first: Go tests fail, one for each case; then the page listens only on this machine, at a random address; a request without that address, from another site or with another host is refused and writes nothing; at 12 hours of an invented clock it closes; when it closes no translated copy is left, and copies of a run that was killed are removed at the next start. | M |
| T16 | The command `gabo read` and its places | S16, S17, S19, D8 | T11, T14, T15 | T18 | Test first: Go tests with a fake opener fail; then the document opens in the browser, or gives only the link, or goes to the chat, as `reading.place` says; a place that fails gives the reason and the link; a remote session never listens on another address; the browser place never calls Orca; other files are refused; help, README and the matrix describe the command. | M |
| T17 | Write an approval in the document | S18 | T2 | T18 | Test first: Go tests fail, one for each case; then an approval of a spec adds one row in section 7 with name, date and channel, and sets the status; a plan is approved together with its proof document; any other byte stays the same; if a file changed since it was opened nothing is written; an unknown table is refused; nothing is committed; `gabo check` accepts the result. | M |
| T18 | Approve with the button or in the chat | S18 | T3, T16, T17 | T19, T23, T43 | Test first: Go tests of the server fail; then the button exists only for a spec that waits, or a plan with its proof document; pressing and confirming writes one row with `page`; the chat form writes `chat` only while the document is open; two answers at once write one row; an intent or an accepted spec has no button; a changed file is refused with the offer to open it again. | M |
| T19 | The assistant opens documents for the person | S16, S17, S18, S19 | T4, T12, T18 | — | Test first: skill text tests and the skill evals fail; then the assistant translates from the open version, starts `gabo read`, uses the chosen place, and falls back to the link and then to the chat; it records only an explicit yes and asks when the answer is unclear; with the owner absent it opens nothing and the document waits. | M |
| T20 | Invented shop, fake tracker and host, first cases | S1, S14, S15 | T1, T4 | T21, T37, T38, T39, T40 | Check: the shop has the command `shop hours` and a payment page; the fake tracker and host keep what they receive; cases `S1.1`, `S14.4` and `S15.1` start with the command of T4; the project and the request do not give the answer; each answer file is in its own folder; nothing is real. | M |
| T21 | Cases of the reading page | S16, S17, S18, S19 | T2, T20 | — | Check: cases `S16.1`, `S17.2`, `S17.3` and `S19.1` exist with their translations and a browser command with an empty profile; `S17.2` has good and bad translations; `S19.1` declares a tool that fails; each has its answer file; `gabo check` accepts the documents of each case. | M |
| T22 | Scripts `outcome-reuse` and `slow-checks` | S14, S15 | T7, T8, T10 | — | Check: each prints one line for each behavior and the number of cases, and fails when a case did not run; each is run once with a wrong expected result and fails; then it passes on the real build; both runs are pasted in the PR; a person merges it. | M |
| T23 | Script `read-page` | S17, S18, S19 | T18 | — | Check: the same rules as T22, for `S17.2`, `S18.3`, `S18.5` and `S19.4`; it leaves no process and no folder behind; a person merges it. | M |
| T24 | Amend the spec of 0048 | S2, S3, S5, S6, S7, S8, S10, S11, S12, S13 | — | T25, T27, T31, T32, T34, T37, T38, T39, T40 | Check: every row of spec section 5 about 0048 has its amended text there; the document has one name; the project keys that declare a tool and its services are named, and the TRD 9.3 table has them; open questions 8 to 10 here have an answer; no code in the PR; the owner merges it. | M |
| T25 | `gabo check`: a product test for each promised behavior | S1, S5 | T24 | T26, T41 | Test first: Go tests fail, one for each case of S5; then a behavior without a row is named by its id (`S2.2`); a requirement with only a `script` or `code` row is named; an `internal` mark needs its reason and the approval; an intent without the document prints the same as before. | M |
| T26 | `gabo check`: tool, services, comparison and context rows | S6, S7, S10 | T25 | T28, T30, T41 | Test first: Go tests fail; then a row without its tool, a `temp-project-command` row without `exact` or `partial`, and a `context` row that names no earlier journey are each refused with the row id; a complete document prints nothing new. | S |
| T27 | Protect the two script bases | S10 | T24 | — | Test first: script tests fail; then `api-smoke` stops without a pass when its port already answers, and leaves that server running; `temp-project-command` passes with `exact` when only the temporary folder differs, and fails on any other difference; both leave nothing behind. | S |
| T28 | Which existing journeys an intent can affect | S6, S7, S8 | T26 | T29, T36 | Test first: use-case tests with fakes fail; then the plan of an intent prints the journeys that its whole diff and its dependents reach, found with the declared tool; without that tool it prints `impact: unknown` and the rows of the document; it lists each skipped command; `gabo reviewer plan` without an intent prints the same as before. | M |
| T29 | Which rows run again after a fix | S12 | T28 | T36 | Test first: Go tests of the rule fail; then a row that the fix does not reach keeps its result and its commit; a row reached directly or through a dependent runs again; with `unknown` impact all of them run; at the limit of the plan nothing runs. | M |
| T30 | A row counts only when it really ran | S7, S8 | T26 | T33, T36 | Test first: script tests fail, one for each case; then no test selected, a missing case file and a skipped command each give `not run` with the reason, although the exit code is 0; a service starts only with the row that declares it and is gone after it; a tool that is missing gives `not run: <tool> not available`; no close row runs on a task pull request. | M |
| T31 | Start the agent of the final run without credentials | S11 | T24 | T36 | Test first: a script test with a fake engine fails; then the agent starts as its own process with a clean environment; a token of the parent is not in it; its input holds only the proof document, the user docs and how to open the product; an engine that cannot start this way gives `not run` with its name; one real run on each engine is pasted in the PR. | M |
| T32 | Evidence without credentials or personal data | S13 | T24 | T33 | Test first: script tests with a fake token fail; then evidence with a token pattern or an email address is held back, and its row says why; the text seen always goes with the row; a screenshot is attached only when the adapter of the host can do it; each published reference opens. | M |
| T33 | The close summary | S3, S6, S13, S15 | T10, T30, T32 | — | Test first: script tests fail; then the summary lists each promised behavior and each context row with its result, or `unknown` with its reason; it shows the impact, the rows approved without the owner, the slow checks, the versions of the document and of each script, and the questions for the owner; a green suite is never given as proof. | M |
| T34 | The independent author and the third agent | S2, S3, S4, S8, D2, D3 | T1, T4, T24 | T35 | Test first: skill text tests and skill evals fail; then a missing product test starts a fresh `gabo-pm` session with the spec and the user docs, and no diff or coder report; a session that wrote code of the intent writes no product script; at most 2 attempts for each behavior; a fresh `gabo-plan-reviewer` that wrote neither answers `AGREE`, or the row waits; a test that asks more than the accepted text waits for the owner. | M |
| T35 | Merge rows that the third agent approved | S3 | T34 | — | Test first: tests of the merge script fail; then a pull request that only adds rows for accepted text, with an `AGREE` on that head and the owner absent, can merge; one that edits or deletes a row, touches the spec, adds a script or has no `AGREE` waits for a person; any doubt waits. | M |
| T36 | Rules of the final run | S4, S6, S8, S9, S11, S12 | T4, T28, T29, T30, T31 | — | Test first: skill text tests and skill evals fail; then the final run is on the complete, synced branch; a rule for agents is tried in a scratch repository; a pass without evidence is `not run`; a contradiction with the product is a question; a disagreement that the text does not settle stops only its row; after a fix only the rows of T29 run; at 3 runs the owner decides. | M |
| T37 | Cases of the author and of the approval | S2, S3, S4 | T20, T24 | — | Check: cases `S2.1`, `S3.1`, `S3.2` and `S4.3` exist under the rules of T20, each with its answer file. | M |
| T38 | Cases of the context and of the tools | S6, S7 | T20, T24 | — | Check: cases `S6.1`, `S6.2`, `S6.3`, `S7.1` and `S7.2` exist under the rules of T20; `S6.1` breaks an earlier journey, and only its answer file says so. | M |
| T39 | Cases of rows that did not run and of agent rules | S8, S9 | T20, T24 | — | Check: cases `S8.1`, `S8.2`, `S8.3`, `S9.1` and `S9.2` exist under the rules of T20; `S8.2` has one script that can fail and one that cannot. | M |
| T40 | Cases of faults, repeats and evidence | S11, S12, S13 | T20, T24 | — | Check: cases `S11.1`, `S12.1`, `S12.2` and `S13.1` exist under the rules of T20; no file that the agent receives mentions the fault; the only token is the invented one. | M |
| T41 | Proof document of 0049 in the final format | S5, S13 | T25, T26 | — | Check: the document has the final name and columns, with the same rows and no lost behavior; `gabo check` passes with the checks of T25 and T26; each script and case it names exists; a person merges it. | S |
| T42 | A skill case runs with a session engine | S9, S11 | — | — | Test first: script tests with a fake engine fail; then `case` takes `--engine` as `run` does, and `runtimes.coder: session` without it is refused with a message that names the option; in `run`, an outcome check sees no GitHub token or SSH agent, an invalid temporary folder is refused, and an interrupt leaves no login copy. Added 2026-12-31 from T4 and T20 ([#1662](https://github.com/testeos-z/gabo-ai/issues/1662)). | S |
| T43 | Finish the approved design of the reading page | S17, S18 | T18 | — | Test first: Go tests fail; then the confirmation has its title, its text and the buttons Cancel and Approve, with the focus on Cancel; the closed page says whether the document was approved; an accepted spec reads "Read only"; a changed document is named; no other page can show this one in a frame. Added 2027-01-01 from T18 ([#1671](https://github.com/testeos-z/gabo-ai/issues/1671)). | S |

### Task details

- **Risk** uses the numbers of the high-risk list: 1 stored data, 2 security, 3 contracts that others use, 4 concurrency, 5 delivery or dependencies, 6 no test would notice. A task with a number gets its own pull request and an independent verifier, besides the checks of its author.
- Paths marked new do not exist today; the others were checked at commit `0ee75be3`. Each code task also changes its tests and the help or user docs of what it changes.
- "Waits for" is what the table above cannot hold: a person, or a requirement of 0048 that must be built first.

| id | who | edit surface | proof rows it makes possible | waits for | risk |
|---|---|---|---|---|---|
| T1 | gabo-dev-lead (TRD, specs), gabo-pm (PRD) | `docs/product/TRD.md`, `docs/product/PRD.md`, and the specs of 0027, 0040 and 0046 | — | the owner accepts question 9 of the spec and merges | 3 |
| T2 | gabo-dev-lead (TRD), gabo-pm (PRD) | `docs/product/TRD.md`, `docs/product/PRD.md` | — | the owner accepts questions 8, 11 and 13 of the spec, answers open questions 5 to 7 here, and merges | 3 |
| T3 | gabo-frontend | `docs/product/intents/0049-independent-product-test-for-each-intent/spec.md`, section 3 only | — | the owner accepts questions 11 and 12 of the spec and merges | none |
| T4 | coder | `apps/cli/internal/skills/gabo-eval-runner/SKILL.md`, `apps/cli/internal/skills/gabo-eval-runner/scripts/eval-run.sh`, `apps/cli/internal/skills/gabo-eval-runner/scripts/eval-set.sh`, their tests in `apps/cli/internal/skills/gabo-eval-runner/scripts/tests/` | the rows that use a case | — | 2: it starts an engine with the login of the person |
| T5 | coder | `apps/cli/internal/checkrecord/` (new; same way of writing as `apps/cli/internal/knownprojects/knownprojects.go`), `AGENTS.md` (layout list) | P31, P32, P35 | — | 4, and 1 (new stored format) |
| T6 | coder | `apps/cli/cmd/gabo/outcome.go`, `apps/cli/internal/outcome/skeleton.go`, their tests; it uses `apps/cli/internal/slices/reviewplan/read.go` as it is | P30, P34, P40 | — | 3: outcome format |
| T7 | coder | `apps/cli/cmd/gabo/outcome.go`, `apps/cli/internal/outcome/skeleton.go`, `schemas/worker-outcome.schema.json` and its copy in `apps/cli/internal/outcome/schema/`, their tests | P31, P32, P39 | — | 3 and 4 |
| T8 | coder | `apps/cli/internal/skills/gabo-reviewer/scripts/review-head.sh`, tests `apps/cli/internal/skills/gabo-reviewer/scripts/tests/review.test.sh` and `apps/cli/internal/skills/gabo-reviewer/scripts/tests/stubs.sh`, `apps/cli/cmd/gabo/reviewermodel.go`, `docs/feature-matrix.md` | P33 | a person merges it: the reviewer’s own files always need one | 2 (guard) and 4 |
| T9 | coder | `apps/cli/internal/skills/gabo-coder/SKILL.md`, `apps/cli/internal/skills/gabo-cycle/references/outcomes.md`, `apps/cli/internal/agents/gabo-worker-coder.md`, `apps/cli/internal/agents/gabo-worker-profile.md`, text tests in `apps/cli/internal/skills/` | P1 | — | 3: prompts that other projects use |
| T10 | coder | `apps/cli/internal/skills/gabo-wave-report/scripts/wave-record.sh` and its test, `apps/cli/internal/skills/gabo-wave-report/SKILL.md`, `apps/cli/internal/skills/gabo-cycle/references/outcomes.md`, `apps/cli/internal/skills/gabo-assistant/references/wave-close.md` | P36, P37, P38 | — | none |
| T11 | coder | `apps/cli/internal/config/config.go`, `apps/cli/internal/config/keyclass.go`, `apps/cli/internal/config/classtable.go`, `schemas/gabo.user.schema.json`, their tests | P43, P44 | — | 3: config format |
| T12 | coder | `apps/cli/internal/skills/gabo-setup/SKILL.md`, `apps/cli/internal/skills/gabo-setup/references/ask-details.md`, `apps/cli/internal/skills/gabo-config-writer/SKILL.md`, `apps/cli/internal/skills/gabo-contract-open-page/` (new), `docs/feature-matrix.md` | P43, P44, P53 | — | none |
| T13 | coder | `apps/cli/internal/slices/read/` (new) | P46, P55 | — | none |
| T14 | coder | `apps/cli/internal/slices/read/` (new), `apps/cli/go.mod` and `apps/cli/go.sum` if T2 names a library | P45, P46, P47 | — | 2 (text that could run), 5 if a library is added |
| T15 | coder | `apps/cli/internal/slices/read/` (new) | P47, P52, P55 | — | 2 and 4 |
| T16 | coder | `apps/cli/internal/slices/read/command.go` (new), `apps/cli/internal/slices/read/adapters/` (new), `apps/cli/cmd/gabo/root.go`, `apps/cli/cmd/gabo/factories.go`, `apps/cli/cmd/gabo/root_test.go`, `docs/feature-matrix.md`, `README.md` | P45, P53, P54 | — | 2 |
| T17 | coder | `apps/cli/internal/slices/read/` (new), `apps/cli/internal/skills/gabo-dev-lead/templates/plan.md`, `apps/cli/internal/skills/gabo-pm/templates/spec.md`, `apps/cli/internal/skills/gabo-pm/SKILL.md` | P48, P49, P50 | — | 2 (who can write an approval) and 3 (templates) |
| T18 | coder | `apps/cli/internal/slices/read/` (new) | P48, P49, P50, P51 | — | 2 and 4 |
| T19 | coder | `apps/cli/internal/skills/gabo-assistant/SKILL.md`, `apps/cli/internal/skills/gabo-assistant/references/reading.md` (new), `apps/cli/internal/skills/gabo-pm/SKILL.md`, `apps/cli/internal/skills/gabo-dev-lead/SKILL.md`, `evals/skills/gabo-assistant/` | P43 to P46, P49, P53, P54, P56 | — | 2: an agent records an answer |
| T20 | independent author | `evals/fixtures/0049/` (new), `evals/answers/0049/` (new), `evals/skills/` | P1, P8, P33, P36, P37, P41 | the owner accepts each case, as the eval rules ask | none |
| T21 | independent author | `evals/fixtures/0049/` (new), `evals/answers/0049/` (new) | P43 to P51, P53, P54, P56 | the owner accepts each case | none |
| T22 | independent author | `.gabo/review/checks/outcome-reuse` (new), `.gabo/review/checks/slow-checks` (new) | P35, P38 | a person merges it, to `dev` | 2: it runs inside the reviewer |
| T23 | independent author | `.gabo/review/checks/read-page` (new) | P55 | a person merges it, to `dev`; open question 7 | 2: it runs inside the reviewer |
| T24 | gabo-pm, with gabo-dev-lead for the TRD | the spec of 0048 once it is on `dev`, `docs/product/TRD.md` | — | 0048 on `dev` with its draft corrected; question 8 of the spec; the owner merges | 3 |
| T25 | coder | `apps/cli/internal/slices/check/intents.go`, a new file for the proof document in `apps/cli/internal/slices/check/`, their tests | P2, P10, P11 | 0048 S1 and S2 | 3: projects run this check |
| T26 | coder | the file of T25 in `apps/cli/internal/slices/check/`, its tests | P10, P23 | 0048 S1 and S2 | 3 |
| T27 | coder | the two bases that 0048 adds in `apps/cli/internal/slices/reviewerchecks/bases/`, `apps/cli/internal/slices/reviewerchecks/bases_test.go` | P22, P23 | 0048 S6 | none |
| T28 | coder | `apps/cli/internal/slices/reviewplan/`, `apps/cli/internal/slices/reviewermodel/plan_command.go`, `apps/cli/internal/config/config.go`, `schemas/gabo.project.schema.json` | P12, P13, P40 | 0048 S8 | 3: plan output and config |
| T29 | coder | `apps/cli/internal/slices/reviewplan/` | P26, P27 | 0048 S10 | 4: a wrong rule reuses a stale result |
| T30 | coder | `apps/cli/internal/skills/gabo-reviewer/scripts/review-head.sh` and its tests, `apps/cli/internal/slices/reviewplan/` | P8, P15, P16, P17, P19 | 0048 S8 and S11; a person merges it | 2 (guard) |
| T31 | coder | a new script in `apps/cli/internal/skills/gabo-cycle/scripts/` (new folder) and its test | P24, P25 | 0048 S9; open question 10 | 2 |
| T32 | coder | a new script in `apps/cli/internal/skills/gabo-wave-report/scripts/` and its test, `apps/cli/internal/skills/gabo-contract-repository-host/SKILL.md` | P28, P29 | 0048 S10 and S12 | 2 |
| T33 | coder | a new script in `apps/cli/internal/skills/gabo-wave-report/scripts/` and its test, `apps/cli/internal/skills/gabo-wave-report/SKILL.md`, `apps/cli/internal/skills/gabo-assistant/references/wave-close.md` | P4, P5, P19, P29, P42 | 0048 S12 and S16 | 3: report format |
| T34 | coder | `apps/cli/internal/skills/gabo-pm/SKILL.md`, `apps/cli/internal/skills/gabo-plan-reviewer/SKILL.md`, `apps/cli/internal/skills/gabo-assistant/SKILL.md`, `apps/cli/internal/skills/gabo-cycle/SKILL.md`, `evals/skills/gabo-pm/` (new), `evals/skills/gabo-plan-reviewer/` (new) | P3, P5, P6, P7, P18 | 0048 S3 and S7 | 3: prompts |
| T35 | coder | `apps/cli/internal/skills/gabo-reviewer/scripts/merge-head.sh`, `apps/cli/internal/skills/gabo-reviewer/scripts/common.sh`, `apps/cli/internal/skills/gabo-reviewer/scripts/tests/merge-head.test.sh` | P5, P6 | 0048 S7; a person merges it | 2 (guard) |
| T36 | coder | `apps/cli/internal/skills/gabo-cycle/references/landing-branches.md`, `apps/cli/internal/skills/gabo-cycle/references/close-and-report.md`, `apps/cli/internal/skills/gabo-assistant/references/wave-start.md`, `apps/cli/internal/skills/gabo-review-e2e/SKILL.md`, `evals/skills/gabo-cycle/` (new) | P8, P9, P12 to P14, P20, P21, P24, P26, P27, P41 | 0048 S3, S9 and S10 | 3: prompts |
| T37 | independent author | `evals/fixtures/0049/` (new), `evals/answers/0049/` (new) | P3 to P7, P9 | 0048 S1 and S2 (format of the document) | none |
| T38 | independent author | `evals/fixtures/0049/` (new), `evals/answers/0049/` (new) | P12 to P16, P29 | 0048 S1 and S2 | none |
| T39 | independent author | `evals/fixtures/0049/` (new), `evals/answers/0049/` (new) | P17 to P21, P29 | 0048 S1 and S2 | none |
| T40 | independent author | `evals/fixtures/0049/` (new), `evals/answers/0049/` (new) | P24 to P28 | 0048 S1 and S2 | none |
| T41 | independent author | `docs/product/intents/0049-independent-product-test-for-each-intent/proof.md` | P2, P10, and the whole close | 0048 S1 and S2; a person merges it | none |
| T42 | coder | `SKILL.md`, `scripts/eval-case.sh`, `scripts/eval-run.sh` and their tests, in `apps/cli/internal/skills/gabo-eval-runner/` | the rows that use a case | — | 2 |
| T43 | coder | `apps/cli/internal/slices/read/`, one test in `apps/cli/internal/slices/check/`, section 3 of the spec | P48, P50, P55 | — | 2 |

T1, T2, T3 and T24 are changes of planning documents: each has its own issue and pull request, with no code. These four and the author tasks are not for coders. In the tracker they carry `needs-user`, so that a wave does not give them to a coder; the assistant starts them.

### What can run in parallel

`gabo.yaml` allows 3 coders at once. Tasks on one line can run together; tasks that share a file go one after the other.

- Now, once the plan is approved: T4. T1, T2 and T3 can be written together, and each waits for the owner.
- After T1: T5, T6 and T10.
- After T5 and T6: T7 and T8. Then T9, not at the same time as T10 (both edit `outcomes.md`).
- After T2: T11, T13, T15 and T17. The last three share a new folder, so each keeps to its own files.
- T42 waits for nothing, and T43 only for T18.
- After T1 and T4: T20. After T2 and T20: T21. Both can run next to any code task.
- In order, one by one: T14, T16, T18, T19.
- After T24 and what each one waits for in 0048: T25, T27, T31, T32, T34, and the cases T37 to T40.
- After T26: T28 and T30, one after the other (both edit the review plan). After T28: T29. T33, T35 and T41 can run next to them, each after its own dependencies. T36 comes after T28 to T31.

## End run and close

1. All tasks are merged and the branch is synced with `dev` (0032 S9). The scripts of T22 and T23 are already on `dev`.
2. The assistant starts one agent that wrote no code and no test of this intent. It does the `agent` rows of the proof document on the complete branch, and opens each answer file only after it saves its record. The three scripts run too.
3. A row in `fail` goes to a coder. After the fix, only the rows it can affect run again. This counts as another final run, up to 3.
4. The assistant shows the summary. The owner reads it, does the rows P42 and P56, and accepts or waives in writing each row that is not a pass.
5. The intent pull request is opened, and the owner merges it: it changes files of the reviewer, which always need a person.

Part one reaches `dev` before part two (open question 1, approved). Then P1, P8, P30 to P40 and P43 to P56 are done at the end of part one, by the same kind of agent and by hand, because the final run of 0048 does not exist yet. That counts as one of the 3 runs. P41 and P42 need the final run and its summary, so they are done only at the end.

## Risks to the plan

| risk | impact | mitigation |
|---|---|---|
| The owner changes a detail of S14 to S19 | T1 to T3, T5 to T23 | None of them starts before his answer; T1 and T2 fix every name and format before the code |
| 0048 changes, or takes long | T24 to T41 | Part one does not use it; T24 is reviewed against 0048 as built |
| The record reuses a result that is not true any more | T5, T7, T8 | Only passes, 24 hours, exact identity; the reviewer never reads it, and any doubt runs the check |
| The page lets another site or program approve | T15, T17, T18 | Random address, checks of site and host, exact version. A program of the same user can still do it: a written limit (spec question 13) |
| An error in the reviewer or merge scripts lets something through | T8, T30, T35 | Each one alone, doubt means "a person decides", existing tests unchanged, and a person merges |
| The author sees the code and copies its mistakes | T20 to T23, T37 to T41 | A fresh session with a fixed input; answers in their own folder |
| Skill cases give different results each time | T12, T19, T34, T36 | The number of runs comes from `eval.runs_per_task`; the report shows each run |

## Open questions

The owner approved the proposed answers of questions 1 and 4 to 10 with the plan on 2026-12-31, and question 2 is answered: he accepted those details (spec section 7). Question 3 was answered with the start of the wave. The text that each answer needs in the PRD, the TRD or 0048 still waits for his merge (T1, T2, T24).

1. Does part one reach `dev` before part two? The close rules of a wave pour what is merged and mark the intent as done, also when other tasks are blocked. **Proposed (auto)**: yes, two pours, and the intent stays open until the second. Tradeoff: one more close, and one exception to that rule. (owner)
2. Does he accept the details of S14 to S19? They are questions 8, 9, 11 and 13 of the spec. (owner)
3. Which product card holds the intent? Answered: [#1454 Test reviewer](https://github.com/testeos-z/gabo-ai/issues/1454) (as intent 0048; taken by the assistant when the owner ordered the wave, 2026-12-31, and told to him).
4. How does the reviewer write its results? It is a shell script and the identity is computed by gabo, so it needs a command that spec section 5 does not list. **Proposed (auto)**: one more subcommand of `gabo reviewer`, named in T1. (owner, with T1)
5. What does "the page closes" mean? A program cannot know for sure that a person closed a browser tab. **Proposed (auto)**: a close button on the page, an approval, an order of the assistant, or the 12 hours. Tradeoff: after closing only the tab, the copies can stay up to 12 hours. (owner, with T2)
6. How is a plan approved together with its proof document, and where is it written? The plan has no approval table, and the page opens one document at a time. **Proposed (auto)**: the plan gets the same table as the spec; the button works only after both were opened, and both exact versions count. The name in the record is the `alias` of the person, or else the git name. Also, a spec that is accepted only in part, like this one, would have no button; the rest is accepted in the chat. (owner, with T2)
7. How does the script of P55 test 12 hours without waiting? **Proposed (auto)**: `gabo read` accepts a shorter time to close, never a longer one. (owner, with T2)
8. How does a program know that a row was approved before its behavior's text last changed (S5)? The row keeps no version of the text. **Proposed (auto)**: a short hash of the text next to the id, as in [#1605](https://github.com/testeos-z/gabo-ai/issues/1605). (owner, with T24)
9. Where does a project declare its tools, its services and the way to count the tests that ran (S6, S7, S8)? The spec names no key, and gabo cannot count the tests of an unknown tool. **Proposed (auto)**: optional keys in `gabo.yaml`; a row whose tool gives no count is `not run`. (owner, with T24)
10. Is a clean environment enough for "without credentials" (S11)? An agent that keeps the home folder of the person can still read files with logins. **Proposed (auto)**: also a temporary home that holds only the login of the engine; an engine that cannot do it gives `not run`. (owner, with T24)
