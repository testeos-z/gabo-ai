# Intent 0042 gabo outcome new prints each slot's shape with an example

| field | value |
|---|---|
| intent id | 0042-gabo-outcome-new-prints-each-slots-shape-with-an-example |
| status | Specified: spec accepted by the owner's standing instruction 2026-12-17 (spec section 7) |
| owner | gabo-pm |
| roles | merged (trial) |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) (closed, as for intents 0040 and 0041) |
| intent issue | [#1349](https://github.com/testeos-z/gabo-ai/issues/1349) |
| date | 2026-12-17 |

Planned as the Role Trial stage 1 of [0041 T31](https://github.com/testeos-z/gabo-ai/issues/1196): one generic subagent ran the `gabo-pm`, `gabo-dev-lead` and `gabo-plan-reviewer` skills, so every planning record of this intent reads `roles: merged (trial)`.

## Problem

`gabo outcome new --task <issue>` prints the outcome skeleton a coder fills. Each slot the command cannot prefill is an empty string or an empty list, so the coder cannot see what the slot expects: its type, its allowed values or the form of a good value. The coder then guesses, runs `gabo outcome validate`, reads one error and guesses again. Evidence given by the owner: coders needed 2 to 8 `gabo outcome validate` attempts per outcome because they could not see the expected shape of each slot. The count comes from the owner's statement; gabo-pm did not re-measure it (open question 1 of the spec).

The owner statements, verbatim, are the source of this intent.

| id | statement |
|---|---|
| L1 | "Me valen" (English: "They work for me.") (owner, 2026-12-17; chose intents 0042 and 0043 for the Role Trial stage 1 of 0041 T31, issue #1196) |
| L2 | "Sige en auntomarico y termina" (English: "Go on in automatic mode and finish.") (owner, 2026-12-17; spelling as written by the owner; standing instruction: the owner accepts the specs of intents 0042 and 0043 through it) |
| L3 | "gabo outcome new prints each slot's shape with an example" (the intent title as named by the owner, 2026-12-17). Evidence given with it: coders needed 2 to 8 `gabo outcome validate` attempts because they could not see the expected shape of each slot. |

## Who is affected

The coder (any engine) that returns an outcome object at the end of each task: every task of every wave, so every coder run. The assistant and the owner are affected second-hand: each failed `validate` attempt costs tokens and time inside the wave.

## Desired outcome

- A coder that runs `gabo outcome new` can see, for each slot it must fill, the slot's name, its expected shape and one example value, without reading the schema or the skill.
- A coder fills the skeleton correctly in fewer `gabo outcome validate` attempts than the 2 to 8 reported (the target number is open question 1 of the spec; it is not a gate in this intent).

## Constraints

- Scope is the CLI (Go, `apps/cli`). The coder skill text is not changed here: [0041](../0041-profile-workers-human-like-review-and-measured-skills-follow-up/intent.md) task T38 owns it.
- `gabo outcome new` is also changed by 0041 (TOON output T35, prefilled fields T37, `--task` and `--base` T39). This change must land after the output format and the prefilled set are known (spec D2).
- The schema stays the one source of the slot shapes (`apps/cli/internal/outcome/schema/worker-outcome.schema.json`); no second copy of its rules.
- Conventions of `AGENTS.md`: hexagonal layout, test-first, English artifacts, Conventional Commits.

## Open questions

| # | question | status |
|---|---|---|
| 1 | What number of `validate` attempts means the problem is solved (owner reports 2 to 8 today)? | carried to spec section 6 (owner) |
| 2 | Where does the shape guide go: stderr, stdout, or behind a flag? | carried to spec D1 (Proposed: stderr) |

## Links

| kind | reference |
|---|---|
| product card | [#171](https://github.com/testeos-z/gabo-ai/issues/171) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) |
| plan | [plan](plan.md) |
| related intent | [0041-profile-workers-human-like-review-and-measured-skills-follow-up](../0041-profile-workers-human-like-review-and-measured-skills-follow-up/intent.md) (changes the same command; tasks T35, T36, T37) |
| related intent | [0043-harden-the-coder-rules](../0043-harden-the-coder-rules/intent.md) (same Role Trial) |
