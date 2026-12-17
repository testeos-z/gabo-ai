# Intent 0044 Update gabo agents and configuration for the four engines

| field | value |
|---|---|
| intent id | 0044-update-gabo-agents-and-configuration-for-the-four-engines |
| status | Specified: spec accepted by the owner 2026-12-17 (spec section 7) |
| owner | gabo-pm |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) (closed, as for intents 0040 and 0041) |
| intent issue | [#1373](https://github.com/testeos-z/gabo-ai/issues/1373) |
| date | 2026-12-17 |

## Problem

The owner wants gabo ready for release 0.16.0 on the four engines it supports: Claude Code, Codex, OpenCode and Pi. Owner statements, verbatim (Spanish), the source of this intent:

| id | statement |
|---|---|
| L1 | "1. debemos configurar gabo para los 4" (English: "1. we must configure gabo for the four") (owner, 2026-12-17) |
| L2 | "2. debemos saber que gabo en version 0.16 esta listo para que cada agente se configure bien." (English: "2. we must know that gabo in version 0.16 is ready for each agent to be configured well.") (owner, 2026-12-17) |
| L3 | "ya esos agentes estan intalados y confitriados falta actualziar sus agentes y confioguraciones de gabo" (English: "those agents are already installed and configured; what is missing is updating their gabo agents and configurations") (owner, 2026-12-17; spelling as written) |

Observed state on 2026-12-17 (repository checked by gabo-pm on `origin/dev` at `f49ba57d`; machine facts relayed by the assistant, not re-observed by gabo-pm):

- The engines are installed and logged in at user level on the owner's machine (Claude Code, Codex 0.174.0, OpenCode 2.5.0, Pi 1.9.1). Nothing here installs or logs in to an engine.
- `gabo.yaml` names only Claude: `runtimes.assistant: claude` (`gabo.yaml:17`), every slot adapter is under `.claude/skills` (`gabo.yaml:20-28`) and `models` holds only `claude` keys (`gabo.yaml:84-92`).
- `.claude/agents` holds 11 agent files stamped `gabo-version: 0.10.0` (`.claude/agents/gabo-pm.md:12`), and `.gabo/VERSION` reads `0.10.0`.
- The repository holds no project-level gabo agents for Codex, OpenCode or Pi (no `.codex/agents`, `.opencode/agents` or `.pi/agents` on `origin/dev`).
- The only engine with an eval proof is Claude Code (4 of 5 tasks at the threshold, 14 of 15 runs, 2026-12-16, [0041/S10](../0041-profile-workers-human-like-review-and-measured-skills-follow-up/spec.md)). Codex, OpenCode and Pi evals and their stop checks were never run ([0041 plan T42](../0041-profile-workers-human-like-review-and-measured-skills-follow-up/plan.md), recorded "not run").

## Who is affected

The owner, who has to say in the 0.16.0 notes what works on each engine, and every team member who starts a wave on Codex, OpenCode or Pi. Once per release.

## Desired outcome

- The gabo configuration and the gabo agents of the four engines are current for 0.16.0 and pass `gabo check`.
- For each engine the project can say what was observed (built, checked, probed, evaluated) and what was not, so the release notes never claim more than was run.

## Constraints

- `gabo.yaml` and `.claude/`, `.codex/`, `.agents/`, `.pi/`, `.opencode/` are `review.human_only_paths` (`gabo.yaml:53`): an agent proposes, the owner merges.
- An engine session (probe, eval) uses the owner's login and subscription; it needs the owner's explicit authorization each time (spec S4).
- Versioning is S.F.F with steps of 2 and 0.16.0 is the owner's decision (0041 spec, section 6 question 5); the release, its version and its notes are the owner's.
- [0041/S11](../0041-profile-workers-human-like-review-and-measured-skills-follow-up/spec.md): no version number changes in the 0041 PRs.

## Open questions

| # | question | status |
|---|---|---|
| 1 to 4 | see spec section 6 | answered in spec section 6 (owner, 2026-12-17) |

## Links

| kind | reference |
|---|---|
| product card | [#171](https://github.com/testeos-z/gabo-ai/issues/171) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) |
| plan | [plan](plan.md) |
| related intent | [0013 several engines in one project](../0013-several-engines-in-parallel-in-one-project/intent.md) (Done), [0035-per-engine-role-models](../0035-per-engine-role-models/intent.md) (Done), [0041-profile-workers-human-like-review-and-measured-skills-follow-up](../0041-profile-workers-human-like-review-and-measured-skills-follow-up/intent.md) (ships in 0.16.0) |
