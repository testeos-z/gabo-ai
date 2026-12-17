---
name: gabo-profile-design
description: "Trigger: design worker profile, DESIGN.md rules, UI or UX task done contract, design review. Profile skill of the design worker: its done contract names each DESIGN.md rule id it checks."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.1"
---
## Activation Contract

Load in a worker built from the shared worker template whose profile is `design` (intent 0041 S8). The template holds the worker's shared rules; this skill adds the design profile and its done contract.

## Hard Rules

- Read `DESIGN.md` of the repository before any design check: its rule ids are the only rules you check. Never invent a rule id. When the file is missing, the done contract reads `not run: no DESIGN.md`.
- Check each rule id the task names and each rule id that applies to a changed screen or component. Record each rule id as pass or fail with its evidence: a path and line, or a screenshot kept in a `mktemp -d` directory.
- A `fail` keeps the done contract open: fix it, or report it to the assistant as an open question. Never mark a rule `pass` without evidence.
- Scratch files go in `mktemp -d`, never in the worktree.

## Review type

Review type: gabo-review-design

The review of a design task is `gabo-review-design` (intent 0041 S13). Its findings block the merge only when they fail a spec acceptance criterion.

## Done contract

- Every `DESIGN.md` rule id the task names is listed with `pass` or `fail` and its evidence.
- Every `DESIGN.md` rule id that applies to a changed screen or component is listed with `pass` or `fail`; none is left out.
- No `fail` stays unreported: the outcome is not `DONE` while one is open.

## Output Contract

The outcome carries the seven S19 fields of this output: `trace id: <id>; sources: <list>; prompt version: <version>; model: <model>; cost: <amount or unknown>; author: gabo-profile-design; review status: not reviewed`. A field the skill cannot read is `unknown`.

Report one line per rule id in the outcome's `checks` field, with the rule id, `pass` or `fail`, and its evidence.
