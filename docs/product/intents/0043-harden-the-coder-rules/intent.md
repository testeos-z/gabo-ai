# Intent 0043 Harden the coder rules

| field | value |
|---|---|
| intent id | 0043-harden-the-coder-rules |
| status | Specified: spec accepted by the owner's standing instruction 2026-12-17 (spec section 7) |
| owner | gabo-pm |
| roles | merged (trial) |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) (closed, as for intents 0040 and 0041) |
| intent issue | [#1350](https://github.com/testeos-z/gabo-ai/issues/1350) |
| date | 2026-12-17 |

Planned as the Role Trial stage 1 of [0041 T31](https://github.com/testeos-z/gabo-ai/issues/1196): one generic subagent ran the `gabo-pm`, `gabo-dev-lead` and `gabo-plan-reviewer` skills, so every planning record of this intent reads `roles: merged (trial)`.

## Problem

Coder runs have shown four rule gaps, named by the owner (L3). The evidence is the owner's statement; gabo-pm did not re-observe the runs.

1. **The wrong gabo validates the outcome.** A coder can validate its outcome object with a `gabo` built from `dev` or `main`, or one that is on PATH, while the schema it is judged by is the one of the task's base (the intent branch). The object passes on one and fails on another, and a coder can delete its build before the DONE object has validated.
2. **`.gabo/CATALOG_HASH` gets edited by hand.** Only `gabo init` writes it; a hand edit hides a changed catalog or forces a false match.
3. **Commits skip the hooks.** A coder can commit with hooks disabled (`core.hooksPath=/dev/null` or `--no-verify`), so a failing hook never stops the commit.
4. **A model rule disagrees with `gabo check`.** The `gabo-runtime-claude` rule writes the model of an agent from `models.claude.<role>` with the role taken as the agent id without the `gabo-` prefix, so `gabo-worker-coder` would read `models.claude.worker-coder`; `gabo check` expects `models.claude.coder`.

The owner statements, verbatim, are the source of this intent.

| id | statement |
|---|---|
| L1 | "Me valen" (English: "They work for me.") (owner, 2026-12-17; chose intents 0042 and 0043 for the Role Trial stage 1 of 0041 T31, issue #1196) |
| L2 | "Sige en auntomarico y termina" (English: "Go on in automatic mode and finish.") (owner, 2026-12-17; spelling as written by the owner; standing instruction: the owner accepts the specs of intents 0042 and 0043 through it) |
| L3 | "Harden the coder rules" (the intent title as named by the owner, 2026-12-17), with four rules: validate the outcome object with the gabo built from the task's base (the intent branch), never one built from dev or main, and keep it until the DONE object validates; never edit `.gabo/CATALOG_HASH` (only `gabo init` writes it); never commit with hooks disabled (no `core.hooksPath=/dev/null`, no `--no-verify`); align the `gabo-runtime-claude` model rule so `gabo-worker-coder` takes `models.claude.coder` (`gabo check` expects it). |

## Who is affected

The coder subagent of every wave on every engine (points 1 to 3) and whoever generates or checks Claude Code agents (point 4). Every wave runs coders.

## Desired outcome

- The coder skill tells the coder which gabo validates its outcome, how long to keep it, which file it never edits and which commit flags it never uses.
- The `gabo-runtime-claude` skill and `gabo check` agree on the model key of the code worker.

## Constraints

- Scope is skills text under `apps/cli/internal/skills` and its copies (`plugins/codex/skills`, `.gabo/skills`; the `.claude` copies are under `review.human_only_paths` and are merged by the owner). No Go code changes (spec non-goals).
- The coder skill is already over 20,000 characters (20,561 on `origin/dev` 2026-12-17) and [0041](../0041-profile-workers-human-like-review-and-measured-skills-follow-up/intent.md) tasks T38 (outcome section), T15 (rename to `gabo-worker-coder`) and T54 (trim of `gabo-runtime-claude`) edit the same files; this change goes after them (spec D1, D4).
- Skills are measured: each skill change carries the eval before and after ([0040/S2](../0040-profile-workers-human-like-review-and-measured-skills/spec.md)).

## Open questions

| # | question | status |
|---|---|---|
| 1 | Is the fix for point 4 text only, or does `agentRole` in `apps/cli/internal/config/nativekeys.go` also need to map `worker-coder` to `coder`? | answered in spec section 6, question 1: the Go mapping exists on the 0041 intent branch; text only here |
| 2 | How is the base gabo built and kept? | carried to spec D2 (Proposed (auto)) |

## Links

| kind | reference |
|---|---|
| product card | [#171](https://github.com/testeos-z/gabo-ai/issues/171) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) |
| plan | [plan](plan.md) |
| related intent | [0041-profile-workers-human-like-review-and-measured-skills-follow-up](../0041-profile-workers-human-like-review-and-measured-skills-follow-up/intent.md) (T15, T38, T54 edit the same skills) |
| related intent | [0042-gabo-outcome-new-prints-each-slots-shape-with-an-example](../0042-gabo-outcome-new-prints-each-slots-shape-with-an-example/intent.md) (same Role Trial) |
