---
name: gabo-review-rubric
description: "Trigger: docs review, math review, rubric scoring, review of a documentation or numeric task. Human-like review layer of the docs and math task types: scores each rubric item with pass or fail and its evidence."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.1"
---
## Activation Contract

Load in the review of a docs or math task (intent 0041 S12, plan T21), after the deterministic gate has run. This skill adds a human-like rubric review; it never replaces the gate. Review skills launch no agent: the reviewer scores the rubric itself. The `VERDICT` line and the statuses `reviewer/tests` and `reviewer/review` stay with `gabo-reviewer`; this skill never sets or changes them.

## Hard Rules

- The rubric is the one the task names in its issue or spec, plus the rubric items that `gabo-standards` hands over: a standard that gabo-standards cannot check with a deterministic rule is a rubric item here, never dropped (its step 8). Name the items on one line, `Rubric items: R1, R2, ...`, numbered in order. Do not add items the task never asked for.
- Give each item one line: `- R<n>: pass. Evidence: <path:line>` or `- R<n>: fail. Evidence: <path:line and what breaks the item>`.
- Never mark an item `pass` without evidence.
- Docs: a claim in a changed document without a source is a `fail` of its item. Math: restate each formula with its units, and reproduce each numeric result by a script run from a `mktemp -d` directory, naming its command.
- Report each `fail` as a finding on the PR with its evidence. A finding blocks the merge only when it fails an acceptance criterion of the spec: it then counts as a fix round. Any other finding is advisory on the PR (intent 0041 question 4).
- Scratch files go in `mktemp -d`, never in the repository.

## Output Contract

The outcome carries the seven S19 fields of this output: `trace id: <id>; sources: <list>; prompt version: <version>; model: <model>; cost: <amount or unknown>; author: gabo-review-rubric; review status: pending, a finding is advisory until the gate or the owner reads it`. A field the skill cannot read is `unknown`.

The `Rubric items:` line, then one line per item, with `pass` or `fail` and its evidence. Name this skill as the review type that ran.
