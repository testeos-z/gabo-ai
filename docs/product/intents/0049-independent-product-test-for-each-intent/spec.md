# Spec 0049 Independent product test for each intent

| field | value |
|---|---|
| intent | [0049-independent-product-test-for-each-intent](intent.md) |
| status | Accepted (S1 to S19 by the owner 2026-12-31, in two answers, see section 7) |
| owner | gabo-pm |
| contributors | — |
| date | 2026-12-31 |

In short: the coder tests its own change, as today. gabo tests the complete intent as a product, inside the whole project. Each promised behavior gets a product test written from the spec by an agent that did not write the code. The tests run on the complete intent branch at close, together with the existing journeys the intent can affect. Apart from that, a task stops repeating checks that already passed on the same code, and slow checks are shown. Each person can also read and approve gabo's documents on a page, in the languages and the place they choose.

**What is decided.** The two levels (S1), the independent author (S2), the third agent (S3) and the duty to look at the whole project (S6), by the owner on 2026-12-31 (intent L1, L2, L5). In S1 to S13, everything marked **Proposed (auto)** was accepted by the owner in one pass on 2026-12-31 (section 7); section 2 gives its reason and tradeoff.

**Added after that acceptance.** S14 and S15 (intent L6, L7), and S16 to S19 (intent L8, L9). In each one, only what is marked **Decided** comes from the owner. He accepted the details marked **Proposed (auto)** there, and D6 to D10, on 2026-12-31, with the plan and the proof document (section 7).

**Built on intent 0048.** S14 to S19 do not depend on it; S14 and S15 go first in the plan. For the rest: `tests.md`, its rows, the final run and `gabo reviewer plan --intent` come from intent 0048. Its spec was accepted on 2026-12-30, but it is not on `dev` and has no plan and no code. It is named here without a link because its files are not on this branch. Note (2027-01-01, T24): [0048](../0048-test-document-for-each-intent/spec.md) is on `dev` now, and the document that this text calls `tests.md` is named `proof.md` (question 8).

## 1. Requirements

Words used here:

- **Promised behavior**: one Given/Then of a requirement in the accepted spec that a user can see.
- **Product test**: a close row of `tests.md`, of any kind except `code`, that tries a promised behavior on the finished product. A `code` row is a coder's test.
- **Independent author**: an agent that wrote none of the intent's code. **Third agent**: one that wrote neither the code nor the test.
- **Row**, **close row** and **final run**: as in 0048.
- **Final report** (S14): the outcome of a task that `gabo outcome new` prepares. It is not the final run.
- **Page** (S17): the local page that shows one document. **Original**: the English file in the repository.

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | **Decided (L5).** The coder's tests shall show that a change makes sense by itself, and gabo shall make sure that the complete intent works as a product. gabo adds nothing to the coder's work, and the coder's tests are not product tests. | Given a task pull request Then its duties and its review are the same as before this intent, and only repeated runs are avoided (S14); Given a promised behavior covered only by the coder's tests Then it still has no product test. | Existing coder and reviewer tests unchanged, except those of `gabo outcome new` (S14); Go unit test of the `check` slice |
| S2 | **Decided (L1).** When a promised behavior has no product test, an agent that did not write the code shall write one. Running the whole suite shall never take its place. | Given a promised behavior with no product test Then an independent author writes it before the intent closes; Given only a green whole suite Then the behavior is still unproven. | Skill eval with a fixture intent that lacks one product test |
| S3 | **Decided (L2).** When the owner is absent, a third agent may approve a new test that only demonstrates an accepted requirement, and the owner shall see it at close. A test that changes the meaning of the requirement shall wait for him. | Given the owner absent and a new product test for accepted text, When the third agent agrees, Then the test counts and the close lists it as approved without the owner; Given a test that expects something the accepted text does not say Then it waits for the owner. | Skill evals, one case for each outcome; test of the close summary |
| S4 | **Proposed (auto).** Product tests shall be written from the accepted spec, before the plan or at the latest while the code is built, and run on the complete, synced intent branch at close. The author receives the spec and the user docs, not the code or the coder's report. If a product test and the code disagree, the accepted text decides; if it is not enough, the owner decides, and only that behavior waits. | Given the author's input Then it holds no diff and no coder report; Given a task pull request Then no product test of the intent runs on it; Given a disagreement that the text does not settle Then one question goes to the owner and the other rows go on. | Test of the author's input; text test of the close; skill eval with a fixture disagreement |
| S5 | **Proposed (auto).** Each promised behavior shall have an id (`S3.1`) and a product test that names it, and each requirement shall have at least one `agent` close row. One row may cover several behaviors. A requirement that no user can see is marked `internal: <reason>`; that mark, and any other exemption, needs the owner's approval. A row approved before its behavior's text last changed does not count. | Given S1, a payment screen with only a `script` row, Then `gabo check` exits 1 and names S1; Given S3 gains `S3.2` and the only row names `S3.1` Then it names `S3.2`; Given only `code` rows and no `internal` mark Then it names the requirement; Given an intent without `tests.md` Then nothing changes. | Go unit tests of the `check` slice, one per case |
| S6 | **Decided (L5):** gabo shall make sure that the complete intent makes sense in the whole project. **Proposed (auto).** `tests.md` shall also have `context` rows: existing journeys, taken from earlier product tests and the user docs, that the intent can affect. At close they are chosen from the whole diff of the intent and what depends on it, found with a tool the project declares. Without that tool the impact is `unknown`: the rows named in `tests.md` run, and the report says that others may be affected. The agent also reports any contradiction with the rest of the product. | Given an intent that changes a file used by an earlier journey Then that journey is tried on the complete branch; Given no tool Then the summary shows `impact: unknown` with the journeys tried, and a green whole suite does not replace it; Given a new behavior that contradicts the user docs of another feature Then the summary shows it as a question for the owner. | Go use-case tests with fakes; skill eval with a fixture intent that breaks an existing journey |
| S7 | **Proposed (auto).** Each product row shall declare its tool and the services it needs. A `screen` row may use any tool the project declares, such as one for mobile or desktop. A tool that is not available gives `not run`; nothing replaces it. | Given a row that declares a database Then the database starts only when that row runs; Given a declared mobile tool that is not installed Then the row reads `not run: <tool> not available` and no browser is used. | Go unit tests of the row format; script test with a stub service |
| S8 | **Proposed (auto).** A product row shall count only when it really ran and is able to fail. Its exact command ran, its case file exists and at least one test was selected; otherwise it is `not run: <reason>`, never a pass. Before it is approved, a new `script` row runs once with a wrong expected result and must fail. An `agent` row needs evidence of what was seen. | Given a filter that matches no test, a missing case file, or a command the plan skipped, Then the row is `not run` although the exit code is 0; Given a script that also passes with the wrong expected result Then it is not approved; Given an `agent` pass with no evidence Then it is `not run`. | Script tests, one per case; skill cases run by `gabo-eval-runner` |
| S9 | **Proposed (auto).** When the product is a rule that an agent follows, its product test shall run the case in a scratch repository. Reading the skill's text does not prove it. | Given an unmerged `tests.md` Then the case shows that no task is launched; Given a `fail` row with no waiver Then it shows that no intent pull request is opened. | Skill evals on a fixture repository, with a fake tracker and host |
| S10 | **Proposed (auto).** The two script bases of 0048 S6 shall protect their result. `api-smoke` stops without a pass when the port already answers before it starts its server. `temp-project-command` takes an `exact` or `partial` comparison, declared in the row, and normalizes temporary paths. | Given an old server on the port Then the script exits non-zero and says so; Given outputs that differ only in the temporary folder Then `exact` passes; Given a row with no comparison declared Then `gabo check` fails. | Script tests of both bases; Go unit test of the row |
| S11 | **Proposed (auto).** The agent of the final run shall not be told about any planted or known fault, and shall start without credentials. A row that needs one is `not run`. | Given its full input for a fixture with a planted fault Then nothing mentions the fault, and the affected row ends in `fail` with what was seen; Given a token in the parent environment Then the agent cannot read it. | Skill eval with a planted fault; environment test on each supported engine |
| S12 | **Proposed (auto).** After a fix at close, only the rows that the fix can affect shall run again; the others keep their result and name the commit where they were tried. With `unknown` impact every row of the final run is repeated. The plan sets a limit of repetitions; when it is reached, the owner decides. | Given a fix that does not reach a row or what it depends on Then the row is not repeated and its earlier commit is shown; Given `unknown` impact Then it is repeated; Given the limit is reached Then nothing more runs and the question goes to the owner. | Go unit tests of the reuse rule; skill eval of the limit |
| S13 | **Proposed (auto).** Published evidence shall hold no credentials or personal data and shall open from the summary. The summary shall list each promised behavior and each context row with its result, or `unknown` with its reason, and name the version of `tests.md` and of each script used. | Given evidence with a planted fake token Then it is not published and the row says why; Given a behavior whose rows did not run Then the summary shows `unknown: <reason>`; Given a summary Then each evidence reference opens from it. | Script tests of the report with a fake token; check on the first intent that uses it |
| S14 | **Decided (L7).** When the code is exactly the same, the final report shall use what was already proven. When it changed, it shall run only what corresponds to the change. The reviewer keeps running its own checks. **Proposed (auto).** A result is reused only when it passed, is less than 24 hours old, and has the same identity: the same content of the commit with nothing uncommitted, the same command (with the content of its `script:` file), and the same environment (machine, gabo version, and which `review.check_env` names are set). Anything else, or a record that cannot be read, runs the check. What corresponds to the change is the review plan (0046) for the whole task, from its base, with its rule of running the full list when in doubt. A reused result says so and names who ran it, on which commit and when. | Given a commit whose checks already passed Then `gabo outcome new` starts none of them, and each entry keeps its output and exit code and shows `reused` with its origin; Given a task that changes only documentation, in a project with a `docs` profile, Then only the checks of that profile run and each other one reads `not run: no matched profile needs it`; Given an uncommitted change, another command, another gabo version, an earlier failure or a result of 24 hours or more Then the check runs; Given passing results of the coder Then the reviewer still runs every check of its plan; Given a reviewer's result on a merge whose content differs from the head Then it is not reused; Given a project with no `review.profiles` and changed code Then the full list runs, as today. | Go use-case tests with fakes, one per case; CLI tests on a fixture repository; existing reviewer script tests unchanged |
| S15 | **Decided (L7).** When a check takes more than two minutes, or grows between tasks, the summary shall say so. **Proposed (auto).** The times are those of the reviewer's runs. When a task had several reviews, both warnings use the last one whose checks all passed. "Grows" means that a passing check took at least 25 % and at least 20 seconds more than in the first reviewed task of the same intent. The line names the check, the task and the times, in the wave report and its summary, and in the close summary of S13 when that exists. It is a warning: it changes no verdict, merge or exit code. | Given a check of 121 seconds Then the summary has one line with its name, task and time; Given one of 120 seconds that did not grow Then it has none; Given a check that goes from 60 to 80 seconds Then the line shows both times, and from 10 to 18 seconds there is none; Given a slow check and a clean review Then the pull request merges as before. | Script tests of the report, one per case; existing merge tests unchanged |
| S16 | **Decided (L8).** gabo shall ask in which languages the person wants to read, as a list, and where. The place shall not be tied to Orca. **Proposed (auto).** It asks at setup, or at the first document when the answer is missing, with no value chosen in advance. The places are the person's browser, a tool they use, only the link, or the chat. A tool is reached through an adapter with one operation, `open page`; Orca is one example. Both answers are saved in the global user file (`reading.languages`, `reading.place`), never in the project's, and can be changed at any time. | Given no saved answer When the first document is ready Then gabo asks both questions and saves the answers in the global user file; Given saved answers Then the next document opens with no question; Given a person who asks for another language or place Then the next document uses it; Given two people in one project Then each one gets their own, and `gabo.yaml` does not change. | Go tests of the config and its schema; skill eval of the two questions |
| S17 | **Decided (L8).** gabo shall open a document as an HTML page in the languages of the list. **Proposed (auto).** It opens `intent.md`, `spec.md`, `plan.md` and the proof document, one at a time, and the original is always one of the choices. The assistant writes each translation from the open version of the file. The page marks it as a translation and says that the original decides. Ids, code, numbers and quotes are not translated. A program compares headings, rows and ids with the original, and a translation that does not match is not shown. HTML inside the document is shown as text. Translations are temporary, stay outside the repository and are deleted when the page closes. | Given the languages Spanish and French Then the page offers both and the original, and each translation carries its mark; Given a translation that lacks a row or an id Then that language is not offered and the page says why; Given a document with HTML inside Then it is shown as text and nothing runs; Given a closed page Then no translated copy is left and the repository has no new file; Given each of the four documents Then each one opens. | Go tests of the page and of the comparison; skill eval of a translation |
| S18 | **Decided (L8).** The page shall have an approval button. **Proposed (auto).** The person approves with it or with an explicit answer in the chat while the document is open; an agent never approves for them. The approval belongs to the exact original that was opened: if the file changed, it is refused and must be opened again. The button exists only for a document that waits for approval: a spec, or the plan together with its proof document. An approval writes the name, the date and the channel (`page` or `chat`) in the document's record and its status; it commits, pushes and merges nothing. The page listens only on this machine, at a random address, and refuses requests that come from another site or address. | Given a spec that waits When the person presses the button Then its section 7 has one row with name, date and `page`, its status is Accepted and nothing was committed; Given an explicit yes in the chat with the document open Then the same row says `chat`, and with an unclear answer nothing is written and gabo asks; Given a file that changed after it was opened Then the approval is refused and gabo offers to open it again; Given an intent, or a spec already accepted, Then there is no button; Given a request from another site, or without the random address, Then it is refused and nothing is written. | Go tests of the server and of the record, one per case; skill eval of the chat answer |
| S19 | **Proposed (auto).** When the chosen place does not work, gabo shall say why and give the link. When the person cannot reach the link, as in a remote or cloud session or with no browser, the document and its approval go through the chat. The page is never opened to the network to solve it. With no answer it closes after 12 hours, and nothing is approved. When the owner is absent, no page opens and the document waits. | Given a tool that fails to open the page Then the person gets the link and the reason; Given a remote session Then the document is shown in the chat, and the page listens on no other address; Given a machine without Orca and the place `browser` Then the page opens and Orca is never called; Given 12 hours with no answer Then the page is closed and the document still waits. | Go tests with a fake opener and an invented clock; skill eval of the remote case |

## 2. Design

**Two levels.**

| | level 1: the change | level 2: the intent |
|---|---|---|
| question | does this change make sense by itself? | does the complete intent work, and does it fit the project? |
| who | the coder, with its own TDD | an agent that did not write the code |
| when | on each task, as today | written from the spec; run once on the complete branch at close |
| rules | 0027 S15, S28, S29; not changed here | this spec, over 0048 |

**The path.** Accepted spec → `gabo-pm` writes the product tests and the first context rows in `tests.md` → the owner approves them with the plan (0048 S3) → the coders build, with their own tests → a missing product test is written and approved while they build → all tasks are merged and the branch is synced → the impact adds context rows → the final run → summary → owner.

**Who the independent author is.** No new role: `gabo-pm` already writes `tests.md` in 0048 and writes no code. For a test that is missing later, a fresh `gabo-pm` session does it. 0048 lets the main session write the scripts; here, a session that wrote code of the intent may not write or adapt them.

**How a product test is protected.** Nothing new is needed. Its row changes only through its own pull request (0048 S7), its script waits for a person under `.gabo/review/` (0046 S13), and both are read from the integration branch (0048 S11).

**Repeated checks.** gabo keeps a record of each check it ran, on the machine and outside the repository: the identity of S14, the exit code, the kept output, the time and who ran it. `gabo outcome new` writes and reads it. The reviewer writes its own results and never reads the coder's. Checks that a coder starts by hand leave no record, so they are not reused. The record is not a gate: it only fills the coder's report, and the reviewer's own run stays the proof.

**Reading and approving.** The assistant writes the translations and starts the page with a new command, `gabo read <document>`. gabo serves the page, compares the translations, checks that the file did not change and writes the record. The chat answer is recorded by a second form of the same command, which works only while the document is open. In the chat place there is no page: the command keeps the version that was shown there. The tool is written again inside gabo; no code is copied.

**Security limits of the page.** The random address and the checks of S18 stop other sites and other machines. They do not stop a program of the same user on the same machine, and that includes an agent: it could press the button or record an answer that nobody gave. gabo cannot prove that a person did it. The record names the channel, and what goes to the integration branch still passes by a person where it does today.

**Fixed and judged parts.** Fixed, by a program: S5, S7, S8, S10, S14, S15, the comparison of S17, the protections of S18, the choice of S12 and the version data of S13. Judged, by an agent or the owner: what each test checks, the first context rows, contradictions with the product, and the final run.

**Cost.** Nothing was measured here. The coder's tests and duties and the review of a task cost the same as today. S14 avoids at most one of the three full runs seen in one task of a consumer project, the one of the final report (about 4.5 minutes there); the runs before the review and in the reviewer stay. S17 adds one agent translation for each language and each opened version, also not measured; reading only the original costs none. An intent adds one author run when a product test is missing, one approval run when the owner is absent, and the context rows at close. It saves the journeys that a fix does not affect.

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | What gabo tests | each code change again / the complete intent | **Decided (L5)**: the complete intent, in the whole project | S1, S6; nothing changes for the coder |
| D2 | Who writes a missing product test | the coder / the whole suite instead / an agent that did not write the code | **Decided (L1)**: an agent that did not write the code. **Proposed (auto)**: `gabo-pm`. Reason: the role exists and writes no code. Tradeoff: it also wrote the spec, so it may share its blind spots | S2; no new role |
| D3 | Who approves when the owner is absent | always wait / the author / a third agent | **Decided (L2)**: a third agent. **Proposed (auto)**: `gabo-plan-reviewer` in a fresh session. Reason: it already judges with no earlier context. Tradeoff: its skill gains one more kind of input | S3; anything but `AGREE` waits for the owner |
| D4 | When product tests are written and run | after the code, on each task / from the spec, run at close | **Proposed (auto)**: from the spec, run at close. Reason: the test cannot copy the code, and only the complete branch is the product. Tradeoff: a fault in the whole is found late | S4 |
| D5 | How a product test shows it can fail | run it before and after the code / run it once with a wrong expected result | **Proposed (auto)**: a wrong expected result. Reason: one short run, for new and existing behavior alike. Tradeoff: it proves the comparison, not that every fault would be seen | S8 |
| D6 | How the final report avoids repeated runs | trust the coder's word / reuse a recorded result of the same code / always run | **Decided (L7)**: reuse. **Proposed (auto)**: only from gabo's own record. Reason: a program compares the code, nobody declares it. Tradeoff: checks started by hand are not reused | S14 |
| D7 | What a slow check is compared with | the task before / the first task of the intent / an average | **Proposed (auto)**: the first reviewed task of the intent. Reason: a check that grows a little each time is still seen. Tradeoff: a first run on a busy or idle machine moves the comparison | S15 |
| D8 | What serves the page | a script in a skill, which needs Bun or Node / a command of the gabo program | **Proposed (auto)**: a command, `gabo read`. Reason: every project already has gabo and may not have the other two, and the protections are tested once. Tradeoff: it widens what the gabo program does (section 5) | S16 to S19 |
| D9 | How a tool opens the page | names of tools inside gabo / an adapter | **Decided (L8)**: not tied to Orca. **Proposed (auto)**: an adapter with one operation, `open page`, named in the person's own file. Reason: PRD 10.1 keeps each tool out of the program. Tradeoff: a tool with no adapter gives only the link | S16, S19 |
| D10 | Who translates | a translation service / the assistant | **Proposed (auto)**: the assistant. Reason: no new service, and the document does not leave for another provider. Tradeoff: the program checks the structure, not the meaning, so the original decides | S17 |

### Reason and tradeoff of each proposal

| id | reason | tradeoff |
|---|---|---|
| S4 | A test written from the code repeats its mistakes. | A fault of the whole appears at close, not in a task. |
| S5 | One journey does not represent a whole product, and an old row can hide a new promise. | More ids to write, and more agent rows at close. |
| S6 (how) | Each stack has its own way to find dependents, and earlier tests already describe real journeys. | A project without that tool, or with few written journeys, sees less and is told so. |
| S7 | A team chooses its tools, and services cost time. | The row gets longer; a missing tool leaves it unproven. |
| S8 | An exit code of 0 can mean that nothing ran. | Some rows that look green will read `not run`. |
| S9 | An agent can ignore a rule that is well written. | Evals are slower and cost more than text tests. |
| S10 | An old server or a temporary path can change the result. | One more value to declare in the row. |
| S11 | An agent that knows the fault finds it without testing. | Products that need a real account keep rows `not run`. |
| S12 | Repeating every journey after each fix costs without proving more. | A wrong impact could reuse a result that is no longer true. |
| S13 | The owner must see what is not proven, and evidence can leak. | Some evidence will be held back, so its row needs a new run. |
| S14, identity | A result is worth reusing only if nothing that could change it is different. | A tool updated on the machine, a new value of a variable or an ignored file is not noticed until the 24 hours pass. |
| S14, only passes | A failure may already be fixed, or may have been an accident. | A failed check is always paid again. |
| S14, review plan | The reviewer already chooses by the same rule, so both agree. | A project without profiles saves nothing when the code changed. |
| S14, reviewer's result | It is the most careful run, and it is the same code when the base did not move. | When the base moved, the check runs again. |
| S15, reviewer's times | Every task has them, and they come from a clean environment. | A slow check that only the coder sees is not shown. |
| S15, last review that passed | It is the review of the code that stays, and a failed check can stop early. | A slow run in an earlier review, or in a task whose checks never all passed, is not shown. |
| S15, 25 % and 20 seconds | A small check that doubles from 2 to 4 seconds is noise. | Both numbers are a judgment, not a measurement; load can still cause a false warning. |
| S15, only a warning | A slow check can still be right. | It can be ignored. |
| S16, own file | Each person of a team reads in their own way. | Each person answers once on each machine. |
| S16, four places | They cover a desktop, a tool, a remote session and no page at all. | One more question at setup. |
| S17, temporary copies | The original stays the only document. | The same translation is written again when it is reopened. |
| S17, structure check | A missing row is the error that a reader cannot see. | It does not find a wrong meaning. |
| S18, exact version | An approval must belong to what was read. | A small correction asks for a new reading. |
| S18, spec, and plan with proof | They are the ones the owner approves today; the intent is only read. | He cannot approve the intent with the button. |
| S19, link and then chat | He can always read, and nothing is exposed. | In the chat there is no button, and long tables are harder to read. |
| S19, 12 hours | A forgotten page should not stay open. | A long pause means opening it again. |

### The 28 points of the review

"Coder's method" means that the point is about the tests of a single change (level 1), out of scope by L5.

| point | subject | where it goes |
|---|---|---|
| 1 | One agent journey is enough for the whole document | S5 |
| 2 | Screens are limited to a browser | S7 |
| 3 | Scope and services are not declared | services: S7; scope: S6, by impact |
| 4 | A documentation pull request runs `go test -short` | repository config, separate change |
| 5 | Behavior proven only with skill text | S9 |
| 6 | V4 step 3 reads like a new plan | correction of the 0048 draft |
| 7 | Configured does not mean executed | S8 |
| 8 | An old test can hide a new criterion | S5, then S2 |
| 9 | Nothing finds the dependents of a change | S6, for the complete intent |
| 10 | Ten rows use the whole suite as proof | correction of the 0048 draft: V3, V5, V6, V9, V10, V13, V14, V15, V17 and V19 are coder's tests, not product tests, so S7, S11 and S13 of 0048 need a product row or an `internal` mark (S5) |
| 11 | "Fails before, passes after" does not fit every change | coder's method: it is the TDD of a change. A product test shows it can fail in S8 |
| 12 | An earlier failure can be false | coder's method: there is no earlier run at level 2 (D5) |
| 13 | The coder could exempt itself | coder's method: a change owes gabo no test, so there is nothing to exempt. The exemption of a promise is the owner's (S5) |
| 14 | Author and coder can block each other | S4 |
| 15 | The coder can edit the test | coder's method for its own tests (0027 S29 and the `test_files` lock stay). Product tests are already protected (section 2) |
| 16 | Skill cases pass although their file is missing | S8; also correction of the 0048 draft (V7, V12, V18) |
| 17 | Nobody notices a deleted old test | coder's method: it is about existing code tests. Deleting a product row waits for a person (0048 S7) |
| 18 | The copy a test is read from is not proven | correction of the 0048 draft (V11 with a different base and head; V14 with a pull request that alters its own close script) |
| 19 | An old server can answer | S10 |
| 20 | How results are compared is not defined | S10 |
| 21 | The agent knows there is a planted fault | S11; also correction of the 0048 draft (V12) |
| 22 | The agent could inherit credentials | S11; also correction of the 0048 draft (its preparation block) |
| 23 | The screen journey is not demonstrated | correction of the 0048 draft (V12: its product needs a screen, as 0048 S9 already promises) |
| 24 | Each commit repeats every journey | S12 |
| 25 | No limit of repetitions or spend | S12 |
| 26 | Evidence can expose data or stay on one machine | S13 |
| 27 | The report hides what was not proven and the versions used | S13 |
| 28 | The proposed flow is incomplete | S2 (independent author), S6 and S12 (impact again after a fix), S4 and S11 (an agent as user at close); the drawing itself is not a product file |

**Out of scope.** The tests of a single change: how the coder writes them, whether they fail first, who edits them and how a task is reviewed. S14 does not touch this: it only avoids running a check again for the final report. Making a slow check faster is the project's work. Also out: editing or commenting on the page, a page on a server, a page for other files, and proof that a person pressed the button. The change of the `docs` profile (point 4): it edits `gabo.yaml`, which a person merges, and does not need this intent. The corrections to the 0048 draft, made in 0048. A dependency tool made by gabo, an environment like production, and tests for closed intents.

## 3. UX and app flow (optional)

Only the page of S16 to S19 is graphical. This is the design by `gabo-frontend` (plan task T3). It adds no requirement and changes no requirement text. The repository has no `DESIGN.md`, so no rule id is cited; the accessibility rules below apply until one exists. Command output, the summaries and the wave report are in S5, S6, S8 and S13 to S15.

**Surfaces.**

| surface | entry points | primary action | empty and error states |
|---|---|---|---|
| Reading page | the person's browser, their tool (through the `open page` adapter, D9), or the link | read, switch language, and approve when the document waits | a language not offered; a file that changed; a page that closed; no document waiting (read only); a plan whose proof document is not opened yet |
| Chat | the place `chat`, or no page can be reached (S19) | read the document as it was opened, and answer | an unclear answer: gabo asks again and writes nothing |

**Journeys.** One per changed path. One call of `gabo read` opens one document.

**J1. Read and approve on the page** (S16 to S18)
- Trigger: a document is ready, or the person asks to read one.
- Actors: the person; the assistant, which writes the translations; the program, which serves the page and writes the record.
- Steps: (1) gabo reads the saved languages and place; with none saved, it asks both questions in the chat first (S16). (2) The assistant writes the translations, and the program compares them with the original. (3) The page opens at the chosen place, for one document, on a random address on this machine. (4) The person reads and switches language. (5) On a document that waits, the person presses Approve, reads "You approve as {name}" and confirms. (6) The program checks that the file is the one that was opened, and writes one row in the approval table of that document: section 7 of a spec, or the plan's own table.
- Decision points: does the place work? (no: the reason and the link, then J2); does the translation match? (no: that language is not offered); is the owner present, by gabo's existing owner-present rule? (no: no page opens and the document waits); for a plan, is its proof document opened too? (no: the button is disabled); did the file change? (yes: refused, open again); does the document wait for approval? (no: no button).
- Outcome: one row with the name, date and `page`; status Accepted; nothing committed, pushed or merged.
- Failure: the cases of the messages table. The page closes with its close button, with an approval, with `gabo read --close` or after twelve hours; closing only the browser tab does not close it.
- Escalation: the close summary lists each document that still waits.

**J2. Read and approve in the chat** (S18, S19)
- Trigger: the place is `chat`, the link cannot be reached (a remote or cloud session, or no browser), or the place failed.
- Actors: the person; the assistant.
- Steps: (1) gabo shows the document in the chat, in the version it opened. (2) The person reads, asks and answers. (3) An explicit yes writes the row with `chat`.
- Decision points: is the answer an explicit yes? (unclear: nothing is written and gabo asks again); did the file change? (yes: the current text is shown again).
- Outcome: the row says `chat`, or the document still waits.
- Failure and escalation: as in J1. With no answer the document waits, and nothing is approved.

**Flow.**

```mermaid
flowchart TD
  A["Document ready"] --> B{"Languages and place saved?"}
  B -- "no" --> C["Ask both questions in the chat"]
  B -- "yes" --> D["Translate and compare"]
  C --> D
  D --> E{"Owner present, by the existing rule?"}
  E -- "no" --> W["No page opened: document waits"]
  E -- "yes" --> F{"Saved place"}
  F -- "chat" --> H["Chat: document as it was opened"]
  F -- "browser, tool or link" --> G{"Page opens?"}
  G -- "no: reason and link" --> L{"Link reached?"}
  L -- "no" --> H
  L -- "yes" --> P["Reading page"]
  G -- "yes" --> P
  P -- "close button, --close or 12 hours" --> X["Page closed: nothing approved"]
  P -- "Approve and confirm, spec" --> M{"File unchanged?"}
  P -- "Approve and confirm, plan" --> Q{"Proof document opened too?"}
  Q -- "no" --> N["Approve disabled: open the proof document too"]
  N --> P
  Q -- "yes" --> M
  H -- "explicit yes" --> M
  H -- "unclear answer" --> H
  M -- "no" --> R["Refused: open again"]
  M -- "yes" --> O["Row written: page or chat"]
  O --> Y["Page ends: Accepted shown"]
```

**Components.** Stories are written with the code (T14 and T18), not in this design. Interface text stays in English; only the body of a document is translated.

| component | level | states | stories | used by |
|---|---|---|---|---|
| Button: Approve, Cancel, Close page | atom | default, hover, focus, disabled (Approve of a plan until its proof document is opened too), loading (while the row is written) | to add with the code (T18) | Reading page, Approval dialog |
| Status badge: Waiting for approval, Accepted, Read only, Changed: open again, Closed | atom | default | to add with the code (T14) | Reading page |
| Translation banner | atom | default | to add with the code (T14) | Document view |
| Language list: the original and the offered translations, each named in its own language | molecule | default, hover, focus, disabled (while a translation loads), empty (only the original is offered; a notice gives the reason) | to add with the code (T14) | Reading page |
| Notice: a language not offered, HTML shown as text, a failed place, a refused request | molecule | default (information), error (refused, failed) | to add with the code (T14, T18) | Reading page, Chat |
| Approval dialog: the line "You approve as {name}", Cancel, Approve | organism | default, focus (on Cancel), loading | to add with the code (T18) | Reading page |
| Approval panel: status and Approve button; absent for intents and accepted specs | organism | default, hover, focus, disabled (plan, until its proof document is opened too: "Open the proof document too, then approve: ask gabo to open it"), loading, error (file changed) | to add with the code (T18) | Reading page |
| Document view: the text of one document in the chosen language, with its banner and notices | organism | default, loading ("Preparing the translation"), error (language not offered) | to add with the code (T14) | Reading page |
| Reading page: one document per page, with its footer note | page | default, loading (page opens), error (place failed, page closed), ended (after an approval), empty (no document waits: read only) | to add with the code (T14) | Reading page |

The chat surface has no components: it uses the wording of the messages table.

**Keyboard order.** The page can be used only with the keyboard: every action is possible with the keyboard alone.
1. Language list: a list of links, each language a Tab stop; choosing one opens it. The page runs no script, so the keys are those of links.
2. Notices and the translation banner: read by a screen reader when they appear; they are not focus stops.
3. Document view: one focus stop; the arrow keys and Page Down scroll it.
4. Approval panel: Approve, which is absent when no document waits and disabled for a plan until its proof document is opened too. Enter opens the dialog.
5. Approval dialog: a page of its own, with no script. Focus starts on Cancel, and Tab moves to Approve. Cancel goes back to the document and writes nothing.
6. Close page: the last stop.

**Confirmation of the approval.** The dialog title is "Approve this document?". Its first line is "You approve as {name}". {name} is the `alias` in the person's user file, or else their git name; the dialog does not ask for it and does not change it. Then: "You approve the English original of {document} as it is now. Today's date and the channel `page` are written in its approval table: section 7 for a spec, the plan's own table for a plan. Nothing is committed, pushed or merged." On the plan it adds: "The approval covers the plan and its proof document, and both must be opened first." The buttons are "Approve" and "Cancel". Focus starts on Cancel, and nothing is approved by default.

**Marks of a translation.**
- A banner at the top of the document view, as text and not only colour: "Translation into {language}, made by gabo from the English original. The English original decides."
- The original has no banner and is labelled "English (original)" in the language list.
- Ids, code, numbers and quotes are shown as in the original, not translated.
- A translation shows the footer note "Temporary translation: deleted when this page closes."

**Accessibility.**
- Contrast: body text at least 4.5:1 against its background; control borders, the focus ring and status badges at least 3:1.
- Labels: every control has a visible text label. A status is written in words, never only as a colour or an icon.
- Keyboard: every control is reached with Tab and shows a visible focus ring. The confirmation is a page of its own: Tab moves between Cancel and Approve, and nothing else is on it.

**States of S17 to S19 on the page.** Failures before a page exists (a place that fails, an owner who is absent) are shown in the chat: the page has no state for them.

| requirement | state | where it shows |
|---|---|---|
| S17 | languages offered: the original and each accepted translation | Language list |
| S17 | a translation marked as one | Translation banner, and the selected language in the list |
| S17 | a language not offered | Notice next to the language list |
| S17 | HTML inside the document | Notice above the text: it is shown as text |
| S17 | one document per page; the others are opened by asking gabo again | Reading page, with the title of its one document |
| S17 | page closed, translated copies deleted | Footer note; the closed state of the reading page |
| S18 | button only for a document that waits | Approval panel; absent for intents and accepted specs, whose status reads Read only |
| S18 | plan whose proof document is not opened too | Approval panel, disabled, with "Open the proof document too, then approve: ask gabo to open it" |
| S18 | approval recorded | Status badge Accepted; focus moves to it; the page then shows the ended state |
| S18 | file changed after opening | Notice in the approval panel, with the request to ask gabo to open it again |
| S18 | request from another site or without the random address | Refused response, with no document content |
| S18 | explicit yes or unclear answer in the chat | Chat surface (no page element) |
| S19 | place failed: reason and link | Chat |
| S19 | link not reached, remote session | Chat surface |
| S19 | page listens on no other address | No page element; only the local random address is used |
| S19 | close by the close button, by an approval, by `gabo read --close` or after twelve hours | Reading page, closed state without an approval, or ended state with one |
| S19 | owner absent | No page opens; the document waits, shown in the chat and in the close summary |

**Messages.**

| case | what happened | why | what to do next |
|---|---|---|---|
| the file changed | "Not approved. The document changed after you opened it." | The approval belongs to the text you read, and the file is different now. | Ask gabo to open it again: gabo opens the current text. |
| an answer that is not a yes | "Not approved yet. Your answer is not a clear yes." | An approval needs an explicit yes, and nothing was written. | Answer yes or no. gabo asks again. |
| a plan before its proof document | "Approval is not open yet for this plan." | The plan is approved together with its proof document, and that one was not opened. | "Open the proof document too, then approve: ask gabo to open it." |
| a language not offered | "French is not offered for this document." | Its translation lacks a row or an id of the original, so it may not match. | Read the English original, or ask gabo to translate it again. |
| HTML inside a document | "This document contains HTML. It is shown as text." | A document never runs HTML. | Nothing to do; read it as text. |
| the place failed | "The page did not open in {place}." | The tool gave this reason: {reason}. | Open the link, or answer in the chat. |
| no page can be reached | "No page can be reached from this session." | A remote or cloud session, or no browser. | The document is shown in the chat. |
| request refused | "Request refused. This page works only on this machine, from the link gabo opened." | The request came from another site, or without the random address. | Ask gabo to open the document again. |
| page closed without an approval | "This page is closed. Nothing was approved." | The page was closed, or twelve hours passed, before any approval. | Ask gabo to open the document again. |
| page ended after an approval | "Accepted by {name} on {date} with {channel}. This page has ended." | The approval was written; the page closed with it. | Nothing to do. |
| owner absent | "No page was opened. The document waits for you." | The owner is away, so no page opens and nothing is approved. | Ask gabo to open it when you are back. |
| no approval here | "This document does not wait for approval." | Intents and accepted specs are read only. | Read it; nothing to do. |

## 4. DB migration steps (optional)

Not applicable: no stored data changes.

## 5. Policy conflicts

Accepted requirements that this spec amends. Every resolution is **Proposed (auto)** except where the owner decided. Not amended: 0027 S15, S28 and S29, 0028 D-4 and 0046 S4, because the coder's tests and duties and the review of a task do not change. For S14 and S15, 0046 S5 and S17 also stay: the reviewer runs the same checks from the same place, and S15 adds no check.

| policy | conflict | resolution |
|---|---|---|
| [0046](../0046-incremental-reviewer/spec.md) D9: "no test-writer agent in this intent" | S2 needs an agent that writes product tests. 0048 already narrows D9, but only with the owner's approval of each test | Decided (L1, L2): narrow D9. Loosens it only for product tests of accepted text. gabo still has no built-in QA and no production-like environment |
| [0046](../0046-incremental-reviewer/spec.md) S17: a check proposed by an agent takes effect only through a change a human merges | With S3, a row that reuses an existing script can count without a person | Decided (L2) in substance; amend S17. Loosens it only for a new close row that reuses a script already merged. New scripts, profiles and `gabo.yaml` still need a person (0046 S5, S13 stay) |
| 0048 S7: a change to `tests.md` always needs a person | S3 | Decided (L2) in substance; amend. Loosens it only for a pull request that adds rows for accepted text while the owner is absent. Editing or deleting a row, or touching the spec, still waits for a person |
| 0048 S2 | S5, S6, S10 | Amend: ids of behaviors, one agent row per visible requirement, `internal` marks and `context` rows. Loosens one thing: a `context` row names no requirement of the spec |
| 0048 S6 | S10 | Amend: both bases gain a protection. Loosens nothing |
| 0048 S8 | S6, S8 | Amend: the plan also prints the impact and the skipped commands. Loosens nothing |
| 0048 S9 | S6, S7, S11 | Amend: context rows, any declared tool, no credentials and no hint of the fault. Loosens the browser limit |
| 0048 S10: a new commit needs a new final run | S12 | Amend. Loosens it: a row the commit cannot affect keeps its result. Adds a limit |
| 0048 S12, S16 | S3, S13 | Amend: the summary and the report add tests approved without the owner, context rows, `unknown` results and versions. Loosens nothing |
| 0048 section 2: columns, who writes the scripts, screenshots kept on the machine | S2, S5, S7, S10, S13 | Amend: rows gain behavior ids, tool, services and comparison; a session that wrote code of the intent writes no product script; evidence opens from the summary. Loosens nothing |
| [TRD](../../TRD.md) D8 and [PRD](../../PRD.md) R27: the plan reviewer runs only for plan changes | D3 also gives it new product tests | Amend both, together with the TRD change that 0048 already needs for `tests.md`. It is its own plan change and waits for the owner (`plan_change.global_without_owner` is false) |
| [0040](../0040-profile-workers-human-like-review-and-measured-skills/spec.md) S27, point 2 and criterion (b): the `checks` of the outcome are run through `review.checks` | S14 reuses results and runs only the checks of the review plan | Decided (L7) in substance; amend. Every `review.checks` command still has its entry, with output and exit code. Loosens it: an entry can be `reused`, or `not run` with the reason of the plan |
| [0027](../0027-coders-follow-gentle-ai-odd-and-rdd/spec.md) S8 and S18: the report carries each `review.checks` command with its output and exit code, and the done gate reads them | A command that the plan skips has no result | Amend: the gate accepts `not run` only with the reason of the plan. Loosens it for skipped checks; the reviewer's own run stays the proof, as S18 says |
| [TRD](../../TRD.md) 9.2: the `check:` entries of the outcome, and a `Measures` section of eight lines in the wave report | S14 adds the `reused` origin, and S15 adds the slow check lines | Amend, in the same plan change as D8; it waits for the owner, and S14 and S15 need it before they are built |
| [PRD](../../PRD.md) 10.1 and R31, [TRD](../../TRD.md) D18 and D24: the list of what the gabo program does | D8 adds `gabo read`, which serves a page and writes an approval | Amend, in a plan change that waits for the owner and is needed before S16 to S19 are built. Loosens the list by one command. "Tool-specific behavior is never compiled code" stays (D9) |
| [PRD](../../PRD.md) 10.1 and [TRD](../../TRD.md) 9.3: the personal keys are alias, interaction level, tone and language | S16 adds `reading` | Amend, together with the user schema and the skills `gabo-setup` and `gabo-config-writer`. `language` stays only for the conversation. Loosens nothing |
| [PRD](../../PRD.md) 10.2 and the `gabo-pm` skill and template: a human accepts a spec, and an agent never fills section 7 | S18 lets a program write the row | Amend the wording: only a person decides; the program writes the row after the button, or after an explicit answer that the agent records. Loosens who writes, not who decides |
| Generated documents stay in English (`language` in the user schema) | S17 shows other languages | No conflict: a translation is a temporary copy, never a project file |
| [0028](../0028-deterministic-hooks-as-locks/intent.md) D-6: the owner accepts the spec, not the intent nor the plan | S18 has a button for the plan with its proof document | 0048 S3 already asks the owner to approve both. The intent has no button. Loosens nothing |

## 6. Open questions

The proposals of questions 1, 2, 3, 5 and 6 were accepted by the owner on 2026-12-31 (section 7). He accepted the proposals of questions 8 to 13 the same day, in a second answer. Question 7 is still open.

| # | question | status |
|---|---|---|
| 1 | Does 0048 go before, after or together with this intent? | accepted by the owner 2026-12-31. **Proposed (auto)**: plan them together and build 0048 first. 0048 reaches `dev` with its draft corrected, this spec amends it, and then each intent gets its own plan, where tasks of 0049 depend on tasks of 0048. Reason: this spec changes 0048 S2, S6 to S10, S12 and S16, and none of them has code yet, so they are built once. Tradeoff: 0048 waits until this spec is accepted. |
| 2 | Who starts the independent author, and on which engine? | accepted by the owner 2026-12-31. **Proposed (auto)**: the assistant starts a fresh `gabo-pm` session on the engine and model configured for that role. Reason: no new role or key. Tradeoff: an assistant that also wrote code chooses when to start it, so `gabo check` (S5) is what shows a missing test. |
| 3 | Which limit of repetitions and spend applies? | accepted by the owner 2026-12-31. **Proposed (auto)**: at most 3 final runs for each intent and 2 attempts of the author for each behavior, both written in the plan. No amount of money, because gabo does not cap spend today ([0020](../0020-spend-or-turn-cap-for-auto-mode/spec.md) S7); the report shows the cost or `unknown`. Reason: a repeated failure needs a decision, not another run. Tradeoff: the numbers are a judgment, not a measurement. |
| 4 | Do the coder's tests count as the independent test? | answered by the owner 2026-12-31 (L5): "el coder se ocupa de que los tests tengan sentido dentro del contexto de ese solo cambio. Luego Gabo se asegura de que ese intent completo tenga lógica en todo el contexto del proyecto". They are valid at level 1 and neither count nor compete at level 2 (S1). |
| 5 | How far does the approval of the third agent reach? | accepted by the owner 2026-12-31. **Proposed (auto)**: it covers rows added after the plan was approved, done by an agent or with a script already merged. A new script, and the first `tests.md`, still wait for a person. Reason: scripts run inside the reviewer, and L2 does not mention that guard; an `agent` row can prove the behavior meanwhile. Tradeoff: narrower than L2 could be read. |
| 6 | Where are screenshots kept so that they open from the summary? | accepted by the owner 2026-12-31; the plan applies it. **Proposed (auto)**: the text seen always goes in the summary; a screenshot is attached only when the repository host's adapter can do it. Reason: it adds no storage service. Tradeoff: some projects will not see the image. |
| 7 | Which product card holds this change? | Answered: #1454 Test reviewer, as intent 0048. |
| 8 | One name for the document: `tests.md` or `proof.md`? | accepted by the owner 2026-12-31 (second row of section 7). Accepted 0048 says `tests.md`, and so does this spec; L7 and [#1605](https://github.com/testeos-z/gabo-ai/issues/1605) say `proof.md`. **Proposed (auto)**: one document, named `proof.md`, with the columns and checks of 0048 as amended here. Change the name in 0048 in its own plan change, before any of it is built. Reason: it is the owner's latest name, and no code uses the other. Tradeoff: one more amendment to 0048, and #1605 has not decided yet if the document belongs in gabo. |
| 9 | Does the owner accept the details of S14 and S15 that he was not told? | accepted by the owner 2026-12-31 (second row of section 7). **Proposed (auto)**: accept them as written in S14, S15, D6 and D7. Reason: without them the two rules cannot be checked. Tradeoff: the 24 hours, the 25 % and the 20 seconds may need a change after the first wave. |
| 10 | How do the skill evals named in section 1 run? | accepted by the owner 2026-12-31 (second row of section 7); plan task T4. Today `gabo-eval-runner` validates the cases in `evals/skills/` but does not run them; it runs only the tasks in `evals/`. **Proposed (auto)**: a first task gives it a way to run one skill case. Reason: S2 to S4, S6, S8, S9, S11 and S12 are verified with them. Tradeoff: one more task before those. Note (2027-01-01): this was the state before plan tasks T4 and T42. Now `gabo-eval-runner` also runs one skill case, with `eval-run.sh case`. |
| 11 | Does the owner accept the details of S16 to S19 and D8 to D10? | accepted by the owner 2026-12-31 (second row of section 7). **Proposed (auto)**: accept them as written. Reason: L8 decides the page, the button, the list of languages, the two questions and no tie to Orca, and the rest makes them possible to build. Tradeoff: the four places and the 12 hours may need a change after the first use. |
| 12 | Who completes the design of the page? | accepted by the owner 2026-12-31 (second row of section 7); `gabo-frontend` does it before the tasks of S17 and S18 (plan task T3). **Proposed (auto)**: section 3 stays as the frame, and it adds components and accessibility. Reason: that role owns it. Tradeoff: those tasks wait for it. |
| 13 | Is an approval enough if another program of the same user could imitate it? | accepted by the owner 2026-12-31 (second row of section 7). **Proposed (auto)**: yes, with the limit written down. Reason: today's answer in the chat has the same weakness and is not tied to a version. Tradeoff: a careless agent could still record an approval; a stronger proof, such as a personal key, asks more of him each time. |

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| Dimas (owner) | 2026-12-31 | Accepted in the main session: to the assistant's question whether he accepts the spec with its proposals or wants to change something, the owner answered "si acepto". The question named three proposals: plan with 0048 and build 0048 first; at most 3 final runs and 2 author attempts; the third agent approves only tests added after the plan, and new scripts wait for him. It covers S1-S13, D1-D5 and the section 6 proposals. Not covered: the product card (question 7), and the TRD and PRD amendment, which is its own plan change (section 5). Recorded by the assistant from that explicit answer. |
| Dimas (owner) | 2026-12-31 | Extends the acceptance to S14-S19, D6-D10 and the proposals of questions 8 to 13, and approves the plan and the proof document. In the main session, with the intent, the spec, the plan and the proof document open for him in Spanish and English, the assistant said that his acceptance of the details of S14 to S19 was missing, and then that of the plan and the tests. He answered "aprobados", and then "no inicies la ola en automarico". He had been told about the new rule of S15 (the last review that passed) and the correction of proof row P32; the small corrections of rows P33, P34 and P38 were made at the same time and were told to him right after. Not covered: the product card (question 7), the start of any wave, and the merge of the PRD, TRD and 0048 changes, which he decides in their own pull requests. Recorded by the assistant from that explicit answer. |
