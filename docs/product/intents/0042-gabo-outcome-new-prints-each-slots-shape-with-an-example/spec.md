# Spec 0042 gabo outcome new prints each slot's shape with an example

| field | value |
|---|---|
| intent | [0042-gabo-outcome-new-prints-each-slots-shape-with-an-example](intent.md) |
| status | Accepted 2026-12-17 by the owner's standing instruction (section 7) |
| owner | gabo-pm |
| roles | merged (trial) |
| contributors | — |
| date | 2026-12-17 |

Fixed questions (auto mode, **Proposed (auto)** answers, accepted in one pass through the owner's standing instruction L2): Q1 and Q2 are answered in section 1, Q3 in section 2, Q4 and Q5 in sections 3 and 4 (not applicable), Q6 in section 5, Q7 in section 6, Q8 in section 7.

## 1. Requirements

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | When a coder runs `gabo outcome new --task <issue>`, the command shall print, for each slot it leaves empty, the slot's name, its expected shape (type, allowed values, pattern or minimum where the schema has one) and one example value. | Given a project and a task issue, When `gabo outcome new --task <issue>` runs, Then the guide lists every empty slot of the skeleton once, each with name, shape and example; a slot the command prefills is not listed. | Command test in `apps/cli/cmd/gabo` (fake runner, as `outcome_new_test.go`) |
| S2 | The shape and the example of each slot shall come from the outcome schema and one example table, and every example shall pass `gabo outcome validate` when placed in its slot. | Given the embedded schema, When a test places each example in its slot of a valid object, Then the object validates; When a schema field the skeleton leaves empty has no guide entry, Then a test fails naming the field. | Unit test in `apps/cli/internal/outcome` (drift test) |
| S3 | The shape guide shall not change what the command writes to stdout. | Given the same project and task, When `gabo outcome new` runs before and after this change, Then stdout, the prefilled fields and the exit code are byte-identical; the existing `outcome_new_test.go` assertions pass unchanged; `> file` still gives a file that `gabo outcome validate` reads. | Command test comparing stdout with the guide on and off; existing tests unchanged |
| S4 | The help text and the docs of `gabo outcome new` shall describe the guide. | Given `gabo outcome new --help`, Then it says where the guide goes and what it lists; the README row of `gabo outcome new` and `docs/feature-matrix.md` match. | Help-text test; docs read in the PR |

Success is measured after release, not gated here: the number of `gabo outcome validate` attempts per outcome read from the wave and eval records, against the 2 to 8 the owner reported (section 6, question 1). Eval rule of [0040/S2](../0040-profile-workers-human-like-review-and-measured-skills/spec.md): each task PR names the accepted baseline and carries the before and after eval report per engine, or `eval: not run: <reason>`.

## 2. Design

`gabo outcome new` (`apps/cli/cmd/gabo/outcome.go`, `newOutcomeNewCommand`) calls `outcome.Gather` (`apps/cli/internal/outcome/skeleton.go`) and writes the skeleton. The guide is a pure function in `apps/cli/internal/outcome` that takes the embedded schema and the example table and returns the text; the command writes it. The core never imports cobra; the command is the driving adapter.

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | Where the guide is written | (a) stderr; (b) stdout, before or after the skeleton; (c) behind a new flag such as `--shape`; (d) as extra keys inside the skeleton | (a) stderr. **Proposed (auto):** the coder skill redirects stdout to a file (`> <dir>/outcome.json`, after 0041 a TOON file), so anything extra on stdout breaks the file (S3); stderr shows in the coder's tool output. Open question 2 for the owner | A caller that merges stderr into stdout (`2>&1`) gets the guide in the file: the guide says so in its first line; no new flag |
| D2 | Order against 0041 | (a) land first, on the JSON skeleton; (b) land after 0041 T36 (schema) and T37 (prefilled set) | (b). **Proposed (auto):** the set of empty slots is defined by T37 and the slot rules by T36; T35 (TOON) fixes the example format. Landing first would rewrite the guide three times | Plan 0042 depends on `0041/T36` and `0041/T37`; the tracker mirrors it with blocked-by links. On 2026-12-17 both tasks are closed on the 0041 intent branch (head `b68a3839`) but that branch is not yet in `dev`; the plan states the start condition (open question 4) |
| D3 | Source of shape and example | (a) hand-written text per slot; (b) derived from the schema plus a small example table checked by a test | (b). One source: the schema; the table only holds examples, and S2's drift test fails when they diverge | A new schema field needs one table row; the test names it |
| D4 | Example format | JSON or TOON | the format the skeleton prints at that time (after 0041 T35: TOON) | No second renderer |

## 3. UX and app flow (optional)

Not applicable: the change has no screen. The CLI output wording follows [`DESIGN.md`](../../DESIGN.md) section 10 where it applies: each guide line says what the slot is, what it accepts and one example.

## 4. DB migration steps (optional)

Not applicable: the change alters no stored data.

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| 0041 plan, tasks T35 to T37 change the same command | Both edit `outcome.go` and `skeleton.go` | D2: this plan depends on `0041/T36` and `0041/T37`; a mirror of the cross-intent links in plan 0041 is a plan change (issue and PR opened with this plan) |
| TRD D8 role separation | This planning ran with merged roles | Only as the existing Role Trial (intent 0022, 0040/S21), recorded `roles: merged (trial)`; no role is removed |
| Spec acceptance is human only | The spec is accepted by the owner's standing instruction, not by a section 7 entry typed by the owner | Section 7 records the instruction verbatim; the owner confirms in the review of this PR |

## 6. Open questions

| # | question | status |
|---|---|---|
| 1 | What number of `validate` attempts per outcome counts as solved (today the owner reports 2 to 8)? Proposed: at most 1 failed attempt in the eval runs of 0041 T48. | open: owner; carried to plan open question 1 |
| 2 | Guide on stderr (D1 proposal), on stdout or behind a flag? | open: owner |
| 3 | Order against 0041: land after `0041/T37` (D2 proposal) or first? | open: owner |
| 4 | Where is the intent branch of 0042 cut: from `dev` after the 0041 intent PR merged (Proposed (auto): the 0041 tasks are then in the base), or from the 0041 intent branch now? | open: owner |

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| Dimas (owner), by standing instruction | 2026-12-17 | The owner accepts this spec through his standing instruction "Sige en auntomarico y termina" (L2), after choosing this intent with "Me valen" (L1). Recorded by the planning subagent (roles: merged (trial)) at the owner's instruction, not typed by the owner; the owner confirms or corrects it in the review of the spec PR. Questions 1 to 3 stay open and carry their Proposed (auto) answers. |
