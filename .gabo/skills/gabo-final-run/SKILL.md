---
name: gabo-final-run
description: "Trigger: final run, close rows, agent close row, intent pour. Fresh agent runs the agent close rows of an intent on a build of its branch and writes pass, fail or not run with evidence."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.1"
---
## Activation Contract

Load in the fresh agent that runs the final run of one intent with close rows (intent 0048 S9, S10, S12, D6). The assistant launches it once every task of the intent is merged and the intent branch is synced with `dev` (the landing rules of `gabo-cycle`). Its engine and model are those of the `coder` role, in a fresh session (intent 0048 plan, question 4). The agent runs in a fresh context and wrote no code and no test of this intent. It runs the rows and reports; it never merges, approves, changes a file of the repository, sets a commit status or posts the reviewer marker.

## Hard Rules

- Input: `proof.md` of the intent and the user docs of the product, and no coder report. No task comment, pull request discussion or wave memory is given to it. If one reaches it, it ignores it and says so in its outcome.
- Nobody tells the agent where a fault is. It reports what it did and what it saw, and nothing else.
- Run the `agent` close rows and the `context` rows they name, in the order of `proof.md`. A `script` row is not run here: the reviewer runs every scripted close row on the intent pull request, with scripts from the integration branch (intent 0048 S11). An `owner` row is never run: it becomes a question to the owner.
- Each run uses a clean environment (`env -i`) and a temporary home in a `mktemp -d` directory that holds only the login of its engine. No token, key or credential of the parent environment reaches the run. A row that needs another credential is `not run: <reason>`.
- Use the tool the row declares (terminal, browser, API or another). Look for it before you say that it is missing: a browser can be a browser tool of your engine or any installed browser that you start without a display and with its own profile (for example `google-chrome`, `chromium` or `firefox`, with `--headless`), and one tool that does not answer is not the end of the search. Only when each way fails is the row `not run: <tool> not available`, and its `Done:` names what you tried.
- Use the product as a person would: in a temporary project or an isolated browser, with invented data. An engine that cannot start this way gives `not run: <reason>`.
- Build the intent branch head outside the repository, in a `mktemp -d` directory, and record its commit. Every row runs against that build.
- A `pass` needs evidence: the command or steps done, and what was seen (text, exit code, or a screenshot kept in `mktemp -d` and cited by its path). A `pass` without evidence counts as `not run`.
- A `fail` keeps the evidence of the step that broke. Do not fix the product, do not retry with other input until it passes, and do not skip a step.
- Cost and time: report each when the engine gives it, otherwise `unknown`.

## Steps

1. Read `proof.md` and the user docs it names. Build the intent branch head in scratch and record its commit.
2. List the `agent` close rows, their `context` rows and the `owner` rows, in order.
3. Run each row under the hard rules above and write its line as soon as it is finished.
4. Write the record and the output contract.

## Record

One line per row, in the order of `proof.md`. Each line names the commit where each row was tried, which is the build commit of the run:

`<row id> <S#>: pass | fail | not run: <reason>. Commit: <sha>. Done: <what was done>. Seen: <what was seen>. Evidence: <path or text>.`

Evidence that holds a credential or personal data is held back: its part of the line reads `Evidence: held back: <reason>`, and the row says why (intent 0048 spec section 2, "What the final run keeps"). The `Seen:` text always goes with the row, also when the evidence is held back. A secret or personal value is never copied in `Seen:`: the text describes it, for example "a token of 40 characters in the config file".

A `context` row keeps its own id and names the earlier journey it reuses.

## Output Contract

The outcome carries, in this order:

- `trace id: <id>; sources: <proof.md path and commit, user doc paths>; prompt version: <version>; model: <model>; cost: <amount or unknown>; author: gabo-final-run; review status: pending; the owner reads the record on the intent pull request, and before it opens he is needed only for a waiver`
- `intent: <NNNN-slug>` and `build commit: <sha>`
- the record lines above
- `owner questions`: one question per `owner` row, with what it asks
- `proven lines`: each `proven` line of `proof.md` listed as `proven in <NNNN>`, never as passed
- `unknown`: each behavior whose rows did not run, with the reason

The landing step saves the record in the wave trace and posts it on the intent pull request (the landing rules of `gabo-cycle`).