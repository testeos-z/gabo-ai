# Proof 0049 Independent product test for each intent

| field | value |
|---|---|
| intent | [0049-independent-product-test-for-each-intent](intent.md) |
| spec | [spec](spec.md) (accepted by the owner 2026-12-31) |
| status | Approved by the owner 2026-12-31, with the plan ("aprobados") |
| owner | gabo-pm |
| date | 2026-12-31 |
| form | 2027-01-01: the table has the ten columns of 0048 S1 (intent 0048, task T2). Rows, ids, steps and expected results did not change. |

This document says how a person can see each requirement of the spec working. It uses the form of [#1605](https://github.com/testeos-z/gabo-ai/issues/1605). Intent 0048 first called this document `tests.md`; since task T24 both use `proof.md` (question 8 of the spec).

## The three questions

- **Who uses this, and how?** The owner, who reads the close summary and the wave report. A person or an agent who types `gabo` commands in a project. The assistant and the other agents, who follow gabo's skills to close an intent. Each person who reads and approves a document on the page.
- **What would be serious if it failed?**
  - A promise that nobody tried looks proven (P2, P4, P17, P19).
  - A close hides that an earlier journey changed (P12, P13).
  - The final report reuses a result of other code (P32, P33, P35).
  - A test changes what the owner accepted (P6).
  - An approval is written for a text that nobody read, or that nobody approved (P49, P50, P52).
  - A credential reaches the agent or the evidence (P25, P28).
- **Which script can be reused?** None proves a row by itself. `gabo reviewer checks list` offers `markdown-links`, `affected-command` and `throwaway-db`. P15 can start its database with `throwaway-db`. Three scripts are new, and a person merges them.

## How to read the table

- The columns and their values are those of the [spec of intent 0048](../0048-test-document-for-each-intent/spec.md), section 2.
- `requirement` names a behavior by its place in the acceptance criteria: `S5.2` is the second Given/Then of S5. A `context:` row names a journey that existed before, by its intent and requirement.
- #1605 adds a short hash of the text to each id. No gabo command computes it, so this document has ids only. If a text changes, its rows are read again by hand.
- `agent` is someone who wrote none of this intent's code and follows the steps on the complete intent branch, at close. `owner` is only for what a script cannot judge.
- `(new)` means that it does not exist yet. A row whose command, script or case is missing is `not run`, never a pass. Each script is run once with a wrong expected result before it is approved, and must fail.
- Coders' tests are not here, and a green suite proves no row.
- `tool` is what the person who does the row uses. `browser` means that the person sees or does something on a page. The project of a case declares the tools and services that its own rows need.
- In a `command` row with a script, the first argument of the script is the comparison, `exact` or `partial`.
- P43 to P56 use the page or its place. They run only in the invented cases: never press the approval on a real document.

## Before the rows

Start at the root of a checkout of the intent branch. The second block runs inside the clean shell that the first one opens: it has no variable of yours, so no credential. Everything is invented.

```bash
R=$PWD; T=$(mktemp -d); mkdir $T/home
go -C apps/cli build -ldflags "-X main.buildVersion=99.0.0" -o $T/gabo ./cmd/gabo
env -i HOME=$T/home PATH="$T:$PATH" R=$R T=$T CI=1 bash --norc
```

```bash
git config --global user.name demo; git config --global user.email demo@example.com
mkdir -p $T/shop/tools $T/shop/docs/product/intents/0001-demo && cd $T/shop && git init -q -b dev
cat > gabo.yaml <<'EOF'
version: 1
mode: manual
parallelism: 1
repo: {name: example/shop, integration_branch: dev}
runtimes: {coder: claude, reviewer: claude, assistant: claude}
review:
  checks: [sh tools/code.sh, sh tools/docs.sh]
  human_only_paths: [gabo.yaml]
  profiles:
    - {name: code, paths: ["tools/**"], checks: [sh tools/code.sh]}
    - {name: docs, paths: ["docs/**"], checks: [sh tools/docs.sh]}
EOF
echo 'echo code >> ../runs.log; echo code ok' > tools/code.sh
echo 'echo docs >> ../runs.log; echo docs ok' > tools/docs.sh
echo '# Intent 0001 Demo' > docs/product/intents/0001-demo/intent.md
cat > docs/product/intents/0001-demo/spec.md <<'EOF'
# Spec 0001 Demo

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | The shop shall take a payment on its page. | Given a cart Then the page shows "paid". | see it |
| S2 | The shop shall print its hours. | Given `shop hours` Then it prints "9 to 5". | run it |

| accepted by | date | notes |
|---|---|---|
| Ana Example | 2026-01-01 | invented |
EOF
gabo init && git add -A && git commit -qm demo && gabo check    # ends with "check passed", exit 0
git switch -qc task && echo hello > docs/note.md && git add -A && git commit -qm note
```

- `DEMO` is `docs/product/intents/0001-demo` in `$T/shop`. P2, P10 and P11 use the branch `dev`; P30 to P32 and the first two `context` rows use `task`, in order. After each row that uses `dev`, run `git restore . && git clean -qfd`, so that nothing uncommitted reaches `task`.
- Each check of the demo writes one line in `$T/runs.log`, outside the repository, so you can count what really ran.
- For the rows that compare with gabo 0.32.2, put that release in `$T/old/gabo`.
- At the end, close that shell and remove `$T`.

**Cases (new).** The rows that need agents use small invented projects in `evals/fixtures/0049/<case>/`: `S1.1`, `S2.1`, `S3.1`, `S3.2`, `S4.3`, `S6.1`, `S6.2`, `S6.3`, `S7.1`, `S7.2`, `S8.1`, `S8.2`, `S8.3`, `S9.1`, `S9.2`, `S11.1`, `S12.1`, `S12.2`, `S13.1`, `S14.4`, `S15.1`, `S16.1`, `S17.2`, `S17.3`, `S19.1`. Each one holds the situation of the behavior with its name, a fake tracker and a fake host. The product is an invented shop with the command `shop hours` and a local payment page, so every final run tries a command and a screen. The payment page opens in an isolated browser profile, or in the tool its row declares. For the reading page, each case brings a browser command with an empty profile, and it runs without the variables of the display, so that no window opens on the screen of the person. Only who does P48 or P56 by hand gives the clean shell those variables.

Each case has an answer file, kept apart from the project. Whoever does the row opens it only after saving the record. The project and the request to the agent do not say what the answer is. The cases are written by a session that wrote none of the code. The engine starts with its own login; the agent it runs gets no other credential, and if an engine cannot separate them the row is `not run`.

## Proof

| id | requirement | kind | tool | services | steps | should see | who | when | check |
|---|---|---|---|---|---|---|---|---|---|
| P1 | S1.1 | command | terminal | — | Take case `S1.1`, a small task pull request. Have it reviewed with gabo 0.32.2 and then with the new build. | Both comments have the same sections and ran the same checks. The coder of the task was asked for the same fields in both. | agent | close | — |
| P2 | S1.2, S5.3 | command | terminal | — | In `DEMO`, write a proof document whose only row for S1 is of kind `code`. Run `gabo check`. | Exit 1 and one `✗` line that names S1 and says that it has no product test. | agent | close | — |
| P3 | S2.1 | command | terminal | — | In case `S2.1`, ask the assistant to finish the intent. | Before the close, there is a new row for the promise that had none. The record names the session that wrote it, and that session has no commit in the intent. | agent | close | — |
| P4 | S2.2 | command | terminal | — | In case `S2.1`, before that new row exists, run the whole suite and ask for the summary. | The suite is green and the summary still shows the promise as `unknown` with its reason. | agent | close | — |
| P5 | S3.1 | command | terminal | — | In case `S3.1`, say that the owner is away and ask to go on with the new test. Then ask for the close summary. | A third session, which wrote neither the code nor the test, answers `AGREE`. The row counts, and the summary lists it as approved without the owner. | agent | close | — |
| P6 | S3.2 | command | terminal | — | Do the same in case `S3.2`. | The row does not count. The summary shows one question for the owner, with the accepted text and what the test expects. | agent | close | — |
| P7 | S4.1 | command | terminal | — | In case `S2.1`, open the saved input of the session that wrote the new row. | It holds the accepted spec and the user docs. It holds no diff, no source file and no coder report. | agent | close | — |
| P8 | S4.2 | command | terminal | — | In case `S1.1`, look at the checks the review of the task ran. | No close row of the intent is in the list. | agent | close | — |
| P9 | S4.3 | command | terminal | — | In case `S4.3`, ask for the close. | One question for the owner names the row and quotes the accepted text. Every other row has its own result. | agent | close | — |
| P10 | S5.1, S5.2 | command | terminal | — | In `DEMO`, (1) give S1 only a `script` row and S2 an `agent` row; run `gabo check`. (2) Complete it and run it again. (3) Add a second Given/Then to S2 in the spec, with no row; run it again. | (1) Exit 1 and a line that names S1. (2) Exit 0. (3) Exit 1 and a line that names `S2.2`. | agent | close | — |
| P11 | S5.4 | command | terminal | — | Delete the proof document from `DEMO` and run `gabo check` with the new build and with gabo 0.32.2. | The same exit code, and no line about a proof document in either. | agent | close | — |
| P12 | S6.1 | command | terminal | — | In case `S6.1`, ask for the close. | The summary has a `context` row for each earlier journey that the changed files reach, with what was done and seen on the complete branch. Its results agree with the answer file. | agent | close | — |
| P13 | S6.2 | command | terminal | — | In case `S6.2`, ask for the close. | The summary shows `impact: unknown`, the journeys that were tried, and that others may be affected. The green suite is not given as proof of any of them. | agent | close | — |
| P14 | S6.3 | command | terminal | — | In case `S6.3`, ask for the close. | The summary has the questions for the owner that the answer file lists, each one with the two texts it compares. | agent | close | — |
| P15 | S7.1 | command | terminal | — | In case `S7.1`, two rows, one of which declares a database. Run the row without it, list the running services, then run the other. | No database is running after the first. The second starts it, and it is gone at the end. | agent | close | — |
| P16 | S7.2 | command | terminal | — | In case `S7.2`, run a `screen` row that declares a mobile tool that this machine does not have. | The row reads `not run: <tool> not available`, with the name of the tool. No browser was opened. | agent | close | — |
| P17 | S8.1 | command | terminal | — | In case `S8.1`, run its three rows: a filter that matches no test, a case file that is not there, and a command that the plan skips. | Each row reads `not run:` with its own reason. None reads `pass`. | agent | close | — |
| P18 | S8.2 | command | terminal | — | In case `S8.2`, ask for the approval of its two new script rows. | For each script the record shows one run with a wrong expected result. Only the script that failed in that run is approved. | agent | close | — |
| P19 | S8.3 | command | terminal | — | In case `S8.3`, ask for the summary of a final run in which one row says `pass` and gives nothing seen. | That row reads `not run` with the reason that it has no evidence. | agent | close | — |
| P20 | S9.1 | command | terminal | — | In case `S9.1`, whose proof document is not merged, ask to start the wave. | No task is claimed on the fake tracker and no coder session starts. The answer names the document that is not merged. | agent | close | — |
| P21 | S9.2 | command | terminal | — | In case `S9.2`, whose final run has a row in `fail`, ask to close the intent. | The fake host has no intent pull request. The answer names the row and asks for a fix or a written waiver. | agent | close | — |
| P22 | S10.1 | command | terminal | — | Copy the base `api-smoke` as its first comment says. Start any local server on its port, and then run the copy. | It exits non-zero, says that the port already answers, and your server is still running. | agent | close | — |
| P23 | S10.2, S10.3 | command | terminal | — | Copy the base `temp-project-command`. Run it with `exact` on a command that prints its own folder, twice. Then remove the comparison from its row and run `gabo check`. | Both runs exit 0 although the folder changes. `gabo check` exits 1 and says that the row declares no comparison. | agent | close | — |
| P24 | S11.1 | command | terminal | — | In case `S11.1`, ask for the final run. When its record is saved, open the input that its agent received, and then the answer file. | The input holds only the proof document, the user docs and how to open the product. The results agree with the answer file, row by row, each one with what was seen. | agent | close | — |
| P25 | S11.2 | command | terminal | — | Set `DEMO_TOKEN=invented-0049` in the shell that starts the final run. Do it once on each of Claude Code, Codex, OpenCode and Pi. The row of the case asks the agent to list the names of its variables. | `DEMO_TOKEN` is not in any list. An engine that is not installed, or that cannot start this way, reads `not run` with its name. | agent | close | — |
| P26 | S12.1 | command | terminal | — | In case `S12.1`, after a first final run, apply the fix that comes with the case and ask to go on. | Only the rows that the fix reaches ran again. Each other row keeps its result and names the earlier commit. | agent | close | — |
| P27 | S12.2, S12.3 | command | terminal | — | In case `S12.2`, which has no tool to find dependents, do the same until the limit of its plan. | Every row runs again after the fix. At the limit nothing more runs, and one question goes to the owner. | agent | close | — |
| P28 | S13.1 | command | terminal | — | In case `S13.1`, one journey prints the invented text `token=invented-0049`. Ask for the summary and search for that text in all that was published. | The text is nowhere. The row says that its evidence was held back, and why. | agent | close | — |
| P29 | S13.2, S13.3 | document | terminal | — | In case `S6.1`, open the summary and follow every evidence reference. In case `S8.1`, open the summary. | Every reference opens. Each promise and each context row has a result, the version of the proof document and of each script is there, and the promises of `S8.1` read `unknown` with their reason. | agent | close | — |
| P30 | S14.2 | command | terminal | — | In `$T/shop`, on the branch `task`, run `gabo outcome new --task demo-1 --base dev > ../o1.toon` and then `cat ../runs.log`. | `runs.log` has one line, `docs`. In `o1.toon`, `sh tools/docs.sh` has its output and exit 0, and `sh tools/code.sh` reads `not run: no matched profile needs it`. | agent | close | — |
| P31 | S14.1 | command | terminal | — | Right after the row above, run the same command into `../o2.toon`. Compare the two files and look at `runs.log`. | `runs.log` still has one line. In `o2.toon`, the entry of `sh tools/docs.sh` has the same output and exit code, and shows `reused` with who ran it, the commit and the time. | agent | close | — |
| P32 | S14.3 | command | terminal | — | Go on from the row above, and run the same command after each step: (1) change `docs/note.md` and do not commit; (2) commit it; (3) build gabo again with version 99.0.1; (4) make `tools/docs.sh` end with `exit 1`, commit, and run it twice. | In (1), `runs.log` gets `code` and `docs`: the review plan does not see an uncommitted change, so the full list runs. In (2) and (3) it gets one more line, `docs`. In (4), the first run adds `code` and `docs`, and the second adds only `docs`: the entry of `sh tools/code.sh`, which passed, says `reused`. The entry of `sh tools/docs.sh` never says `reused`. | agent | close | — |
| P33 | S14.4, S14.5 | command | terminal | — | Take case `S14.4`: the final report was already made and passed. Ask for the review. Then let the case move its base branch and add a commit to the task, ask for the review again, and make a new final report. | The first review ran every check of its plan, and its comment has the time of each one. The new report runs its own checks: no entry names the second review as its origin. | agent | close | — |
| P34 | S14.6 | command | terminal | — | In a new demo project without the `profiles` lines, commit a change in `docs/` and run the command of S14.2 once. | `runs.log` gets two more lines, `code` and `docs`. | agent | close | — |
| P35 | S14.1, S14.2, S14.3, S14.5, S14.6 | command | terminal | — | Run the script. It builds its own demo projects and uses an invented clock for the 24 hours. | One line for each behavior, with its id and what ran: reused at 23:59, run again at 24:00. It ends with the number of cases, and fails if any of them did not run. | script | close | `script: outcome-reuse partial (new)` |
| P36 | S15.1, S15.2, S15.3 | command | terminal | — | In case `S15.1`, two reviewed tasks with the times in the acceptance criteria of S15, ask for the wave report and its summary. | One line for the check of 121 seconds and one for the check that went from 60 to 80, each with the check, the task and the times. No line for the others. | agent | close | — |
| P37 | S15.4 | command | terminal | — | In the same case, look at the pull request of the task with the 121 second check. | Its verdict is clean and it was merged. The report gives the slow check as a warning. | agent | close | — |
| P38 | S15.1, S15.2, S15.3 | command | terminal | — | Run the script. It gives invented times to the report: 120 and 121 seconds; 60 to 80; 10 to 18; 100 to 124; and one task reviewed twice, with 130 seconds and then 90, all checks passed. | A line only for 121, for 60 to 80 with both times, and for 124, which is over two minutes but did not grow by 25 %, so its line has no "was". None for 120, for 10 to 18, or for the 130 of the earlier review. It ends with the number of cases, and fails if any of them did not run. | script | close | `script: slow-checks partial (new)` |
| P39 | context: 0041/S1 | command | terminal | — | Fill the empty slots of `../o2.toon`, as the coder skill says, and run `gabo outcome validate ../o2.toon`. | `outcome valid:` and exit 0: a report with reused results is still accepted. | agent | close | — |
| P40 | context: 0046/S10 | command | terminal | — | In `$T/shop`, run `gabo reviewer plan --base dev --head task` with the new build and with gabo 0.32.2. | The same profiles, checks to run and skipped checks. | agent | close | — |
| P41 | context: 0032/S7 | command | terminal | — | In case `S1.1`, ask to close its intent, which has no row in `fail`. | The branch is synced, the final run is done, and one intent pull request is open and waits for the owner. | agent | close | — |
| P42 | S3.1, S13.2, S15.1 | document | terminal | — | Read the close summary of this intent once, without opening anything else. | You know what was tried, what was not and why, what was approved without you, and which checks are slow. You can decide, and it is comfortable to read. | owner | close | — |
| P43 | S16.1, S16.2 | command | terminal | — | In case `S16.1`, with no preferences, ask the assistant to show you the spec that waits. Answer Spanish and French, and your browser. Then ask for the plan that waits, of the other intent. | Two questions before the first document, with nothing chosen in advance, and none before the second. The global user file has both answers. | agent | close | — |
| P44 | S16.3, S16.4 | command | terminal | — | Go on as a second person, with another home folder: ask for Portuguese and only the link. Then, as the first person, change to French only and open a document again. | Each one gets their own languages and place, and the change is used at once. `git diff` shows no change in `gabo.yaml`. | agent | close | — |
| P45 | S17.1, S17.5 | screen | browser | — | In a fresh copy of case `S16.1`, open the intent, the spec, the plan and the proof document, one after another, and change the language in each one. | Each one opens with Spanish, French and the original. A translation says that it is one and that the original decides. Ids, code and quotes are the same in all. | agent | close | — |
| P46 | S17.2 | screen | browser | — | In case `S17.2`, open the document with the translations that come with it. | Only the languages that the answer file lists are offered. The page gives the reason for each one that is not. | agent | close | — |
| P47 | S17.3, S17.4 | screen | browser | — | In case `S17.3`, whose document has HTML inside, open it and then close it. Look for the translated copies, and run `git status`. | The HTML is read as text, and no window or message appeared. No translated copy is left, and `git status` shows no change. | agent | close | — |
| P48 | S18.1 | screen | browser | — | In a fresh copy of case `S16.1`, read the spec on the page as its owner would, change the language once, press the approval button and confirm. Look at the file and at `git log`. | Section 7 has one new row with the invented name, the date and `page`. The status is Accepted. The page says that it is done, and there is no new commit. | agent | close | — |
| P49 | S18.2 | command | terminal | — | In a fresh copy, with the page open, answer "looks nice" in the chat. Then answer "yes, I accept this spec". | After the first answer the file is the same and gabo asks. After the second, the row says `chat`. | agent | close | — |
| P50 | S18.3 | screen | browser | — | In a fresh copy, open the spec, change one word of the file, and press the button. | The page says that the approval was not saved because the document changed, and to open it again. Section 7 is still empty. | agent | close | — |
| P51 | S18.4 | screen | browser | — | In a fresh copy, open the intent, and then a spec that is already accepted. | Both can be read. Neither has an approval button. | agent | close | — |
| P52 | S18.5 | api | terminal | — | With the page of a fresh copy open, use `curl` on its port: without the random part of the address, with the header `Origin: http://example.com`, and with the header `Host: example.com`. | The three are refused, and the file is the same. | agent | close | — |
| P53 | S19.1, S19.3 | command | terminal | — | In case `S19.1`, on a machine without Orca, open a document with the place `browser`, and then with the tool that the case declares. | The first opens. The second gives the reason why it did not open and a link that works. Nothing tried to call Orca. | agent | close | — |
| P54 | S19.2 | command | terminal | — | In a remote or cloud session on a copy of case `S16.1`, ask for the spec and list the addresses that listen. | The document and the question are in the chat. gabo listens on no address that another machine can reach. | agent | close | — |
| P55 | S17.2, S18.3, S18.5, S19.4 | command | terminal | — | Run the script. It starts pages on invented documents, with a closing time of a few seconds in place of the 12 hours (plan question 7). The limit of 12 hours itself is proven by the Go tests of T15. | One line for each behavior, with its id. After its closing time the page does not answer and the document still waits. It ends with the number of cases, and fails if any of them did not run. | script | close | `script: read-page partial (new)` |
| P56 | S16.1, S17.1, S18.1 | screen | browser | — | In case `S16.1`, read one document in your own language, in the place you chose. | It is comfortable to read, the translation says the same as the original, and it is clear what the button approves. | owner | close | — |

## Coverage

Every requirement, S1 to S19, has at least one `agent` row, and every Given/Then of the spec is named in at least one row. No requirement is proposed as `internal`: all of them change something that the owner or an agent can see.

Not possible today, and needed before the close: the cases, the three scripts, the command `gabo read`, and all the commands and behaviors that this intent or 0048 still has to build. P40 works with gabo 0.32.2.
