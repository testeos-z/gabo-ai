---
name: gabo-profile-math
description: "Trigger: math worker profile, formula check, numeric result, rubric scoring, math task done contract. Profile skill of the math worker: its done contract scores the task rubric."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.1"
---
## Activation Contract

Load in a worker built from the shared worker template whose profile is `math` (intent 0041 S8). The template holds the worker's shared rules; this skill adds the math profile and its done contract.

## Hard Rules

- Restate each formula with its units before you use it. A formula whose units do not match is a `fail`, not a guess.
- Compute every numeric result in a script run from a `mktemp -d` scratch directory, and name the command and its output in the outcome. Do not reproduce a result by hand alone.
- List every assumption in the outcome. Never hide an assumption inside a result.
- The rubric is the one the task names in its issue or spec. Score each rubric item; do not add items the task never asked for.

## Review type

Review type: gabo-review-rubric

The review of a math task is `gabo-review-rubric` (intent 0041 S13). Its findings block the merge only when they fail a spec acceptance criterion.

## Done contract

- Every rubric item the task names is scored `pass` or `fail` with its evidence.
- Every numeric result is reproduced by the scratch script named in the outcome, with its command and output.
- Every assumption is listed in the outcome.
- No `fail` stays unreported: the outcome is not `DONE` while one is open.

## Output Contract

The outcome carries the seven S19 fields of this output: `trace id: <id>; sources: <list>; prompt version: <version>; model: <model>; cost: <amount or unknown>; author: gabo-profile-math; review status: not reviewed`. A field the skill cannot read is `unknown`.

Report one line per rubric item in the outcome's `checks` field, with `pass` or `fail` and its evidence, and the scratch command of each numeric result.
