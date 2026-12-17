---
name: gabo-review-design
description: "Trigger: design review, DESIGN.md rules, review of a UI or UX change, rule id pass or fail. Human-like review layer of the design task type: lists each DESIGN.md rule id that applies with pass or fail and its evidence."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.1"
---
## Activation Contract

Load in the review of a design task (intent 0041 S12, plan T21), after the deterministic gate has run. This skill adds a human-like review of the design rules; it never replaces the gate. Review skills launch no agent: the reviewer reads the change and the rules itself. The `VERDICT` line and the statuses `reviewer/tests` and `reviewer/review` stay with `gabo-reviewer`; this skill never sets or changes them.

## Hard Rules

- Read `DESIGN.md` of the repository before any check. Its rule ids are the only rules you check; never invent a rule id. When the file is missing, the review reads `not run: no DESIGN.md`.
- Put the rule ids that apply on one line, `Rule ids that apply: <ids>`: each rule id the task names and each rule id that applies to a changed screen or component. None is left out.
- Give each rule id one line: `- <rule id>: pass. Evidence: <path:line>` or `- <rule id>: fail. Evidence: <path:line and what breaks the rule>`. A screenshot is kept in a `mktemp -d` directory and cited by its path.
- Never mark a rule `pass` without evidence.
- Report each `fail` as a finding on the PR with its evidence. A finding blocks the merge only when it fails an acceptance criterion of the spec: it then counts as a fix round. Any other finding is advisory on the PR (intent 0041 question 4).
- Scratch files go in `mktemp -d`, never in the repository.

## Output Contract

The outcome carries the seven S19 fields of this output: `trace id: <id>; sources: <list>; prompt version: <version>; model: <model>; cost: <amount or unknown>; author: gabo-review-design; review status: pending, a finding is advisory until the gate or the owner reads it`. A field the skill cannot read is `unknown`.

The `Rule ids that apply:` line, then one line per rule id, with `pass` or `fail` and its evidence. Name this skill as the review type that ran.
