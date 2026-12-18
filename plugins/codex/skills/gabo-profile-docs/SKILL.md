---
name: gabo-profile-docs
description: "Trigger: docs worker profile, documentation task, docs rubric, link check, docs done contract. Profile skill of the docs worker: its done contract scores the docs rubric and runs the repository link check."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.1"
---
## Activation Contract

Load in a worker built from the shared worker template whose profile is `docs` (intent 0041 S8). The template holds the worker's shared rules; this skill adds the docs profile and its done contract.

## Hard Rules

- Every claim in a changed document cites its source: a path, a line, a spec id or a link. A claim without a source is a `fail` of the rubric.
- The rubric is the one the task names in its issue or spec. Score each rubric item; do not add items the task never asked for.
- Run the repository check (`gabo check`) on the changed documents from the worktree and keep its command and exit code in the outcome.
- Never copy client data, credentials or personal data into a document.
- Scratch files go in `mktemp -d`, never in the worktree.

## Review type

Review type: gabo-review-rubric

The review of a docs task is `gabo-review-rubric` (intent 0041 S13). Its findings block the merge only when they fail a spec acceptance criterion.

## Done contract

- Every rubric item the task names is scored `pass` or `fail` with its evidence.
- `gabo check` exits 0 on the changed documents; its command and exit code are in the outcome.
- Every link in the changed documents resolves, and the outcome names the check that proves it.
- No `fail` stays unreported: the outcome is not `DONE` while one is open.

## Output Contract

The outcome carries the seven S19 fields of this output: `trace id: <id>; sources: <list>; prompt version: <version>; model: <model>; cost: <amount or unknown>; author: gabo-profile-docs; review status: not reviewed`. A field the skill cannot read is `unknown`.

Report one line per rubric item in the outcome's `checks` field, with `pass` or `fail`, and the `gabo check` command with its exit code.
