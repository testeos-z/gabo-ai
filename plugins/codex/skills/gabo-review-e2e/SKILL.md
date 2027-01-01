---
name: gabo-review-e2e
description: "Trigger: E2E review, browser review, web surface, drive the browser, browser step pass or fail. Human-like E2E review of a code task with a web surface: each browser step pass or fail with evidence."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.1"
---
## Activation Contract

Load in the review of a code task that changes a user-facing web surface (intent 0041 S12, plan T22), after the deterministic gate has run. This skill adds a human-like E2E review; it never replaces the gate. Review skills launch no agent: the reviewer drives the browser itself. The `VERDICT` line and the statuses `reviewer/tests` and `reviewer/review` stay with `gabo-reviewer`; this skill never sets or changes them.

## Hard Rules

- Per intent 0048 D6, the person-like check of a finished intent runs once at close, in the final run (`gabo-final-run`), where a browser can really run. This skill keeps its steps for the web surface of a code task.
- Driver (chosen by the T20 probe, plan change #1212): the Orca browser in an isolated profile for interactive steps (click, type, read the page). Chrome headless with a fresh empty profile for read-only DOM checks, and only when Orca is not running.
- Run with no owner logged-in sessions: use only a profile this review creates (a fresh profile in a `mktemp -d` directory). Never use the owner's profile, cookies, credentials or real accounts. Test data is local and synthetic: a local page or a localhost server with demo content.
- Never install a browser or a package. When a driver needs an install, stop and report it as an open question.
- Name every browser step the change touches on one line, `Browser steps: E1, E2, ...`; none is left out.
- Give each step one line: `- <step id>: pass. Evidence: <what was observed>` or `- <step id>: fail. Evidence: <what was observed and how it breaks the expected result>`.
- Never mark a step `pass` without observed evidence (page text, DOM read or snapshot). A screenshot is kept in a `mktemp -d` directory and cited by its path.
- Report each `fail` as a finding on the PR with its evidence. A finding blocks the merge only when it fails an acceptance criterion of the spec: it then counts as a fix round. Any other finding is advisory on the PR (intent 0041 question 4).
- A code task with no web surface is skipped with a stated reason and runs no browser step.
- Scratch files go in `mktemp -d`, never in the repository.

## Steps

1. Identify the web surface the diff changes (route, page, component) and the user steps on it.
2. Serve the reviewed tree locally, or open its local page, with synthetic data only.
3. Run each interactive step in the Orca browser, isolated profile.
4. Run each read-only DOM check in Chrome headless with a fresh empty profile, only when Orca is not running.
5. Report with the Output Contract.

## Output Contract

The outcome carries the seven S19 fields of this output: `trace id: <id>; sources: <list>; prompt version: <version>; model: <model>; cost: <amount or unknown>; author: gabo-review-e2e; review status: pending, a finding is advisory until the gate or the owner reads it`. A field the skill cannot read is `unknown`.

Name this skill as the review type that ran. Then, in order:

- `Driver: <Orca browser | Chrome headless> in an isolated profile`, with the reason when the second driver ran.
- `Browser steps: <ids>`, then one result line per id.

Or, for a task with no web surface, one line: `E2E: skipped: no web surface. Reason: <reason>`.
