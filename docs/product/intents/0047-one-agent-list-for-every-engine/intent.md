# Intent 0047 One agent list for every engine

| field | value |
|---|---|
| intent id | 0047-one-agent-list-for-every-engine |
| status | Planned: [spec](spec.md) accepted by the owner 2026-12-21; [plan](plan.md) approved by the owner 2026-12-21. Plan change [#1524](https://github.com/testeos-z/gabo-ai/issues/1524) proposed 2026-12-22; the owner answered its questions 16-22 on 2026-12-22, and it takes effect when its PR merges |
| owner | gabo-pm |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) (closed, as for intents 0035, 0044 and 0045; owner L4) |
| intent issue | [#1466](https://github.com/testeos-z/gabo-ai/issues/1466) (tasks #1467-#1489); source issue [#1465](https://github.com/testeos-z/gabo-ai/issues/1465) |
| date | 2026-12-21 |

## Problem

The owner's statements, verbatim (2026-12-21), are the source of this intent:

| id | statement |
|---|---|
| L1 | "investiga si los 4 aceptan symlinks para tener un solo lugar para los agentes de gabo." (English: "investigate whether the 4 accept symlinks, to have one single place for the gabo agents.") |
| L2 | "debemos poder definir modelos por defecto y bajo demanda." (English: "we must be able to define models by default and on demand.") |
| L3 | "para migrar a este nuevo formato unificaremos todos los prompt de agentes en uno solo igual sus skills y demas la idea es una sola receta que se ajusta a el motor" (English: "to migrate to this new format we will unify all agent prompts into one, likewise their skills and the rest; the idea is one single recipe that adapts to the engine.") |
| L4 | "tomare las recomendaciones" (English: "I will take the recommendations"; accepts the recommended answer of every row of the open-question table below; mode manual, 2026-12-21) |
| L5 | "si aplicalas" (English: "yes, apply them"; accepts the recommended answers of spec questions 12-15: `gabo reviewer head`; pre-lock files replaced only with `--replace-prelock` plus a backup; Claude tier models are aliases only; engine file body is a pointer guarded by the conformance canary, inline only for an engine whose probe fails; mode manual, 2026-12-21) |
| L6 | "perfecto lo agregaremos a este mismo intent" (English: "perfect, we will add it to this same intent"; places the two requests below in this intent; it does not accept their requirements; mode manual, 2026-12-22, relayed by the session that runs the 0047 wave) |

The requests behind L6 (owner, 2026-12-22; recorded in English translation in [#1524](https://github.com/testeos-z/gabo-ai/issues/1524)):

- "I need a way to make gabo regenerate its whole stack: agents, reviewers, profiles and other configuration."
- "Each engine only configures itself. We need to know the status of each agent deterministically, with a gabo-status-setting or similar, and make sure with a script that all of them were configured."

What is wrong or missing today, in product terms (evidence in [#1465](https://github.com/testeos-z/gabo-ai/issues/1465) and in this repository):

1. **Several lists of agents.** The team is defined once in `.gabo/skills/gabo-agent-templates/agents.yaml` and its templates, but each runtime builds its own copy: `.claude/agents/*.md`, `.opencode/agents/*.md`, `.codex/agents/*.toml` and `.pi/agents/*.md`. Each directory can fall out of step with `agents.yaml` (an alias row, a profile added after the last build).
2. **Model drift.** The model is copied into every engine file. In a real wave (gabo 0.22.2, OpenCode 2.5.0) the owner changed the reviewer model and it took effect at once, but 13 agent files kept the old `models.opencode.default`, so every coder launch needed a manual override; one forgotten override runs a coder on a model the owner had ruled out. This repository has a further copy: `.pi/subagents.json` `model_profiles` pins models for six gabo agents and outranks the agent frontmatter.
3. **No clear default and on-demand model.** There is no single, engine-neutral way to say "this agent runs on the session's model unless I ask for another one at launch" (L2).
4. **A config change needs a rebuild in several human-only places.** Editing `gabo.yaml` changes nothing until the agents are rebuilt, and both `gabo.yaml` and the engine agent directories are human-only paths, so one owner decision means edits in several places.
5. **One recipe, several dialects.** Agent prompts, skill lists, tool permissions, the reviewer entry point and version stamps are each expressed per engine, so the same agent behaves slightly differently per engine and every catalog change is a four-way edit (L3).

Added by plan change #1524 (2026-12-22, proposed):

6. **An update does not finish the job.** `gabo update` changes only the binary. `gabo init` refreshes the catalog and the settings, then asks an agent to rebuild the agents. Each engine's agent builds only its own files, so a project can stay half updated.
7. **No view of the whole.** `gabo check` lists failures one by one. Nothing shows, per engine, what is present, what is missing and whether the engine loads it.
8. **New configuration goes unnoticed.** A feature that needs configuration, such as `review.profiles`, is not announced to projects that lack it.

## Who is affected

- The owner: every model or catalog decision is repeated per engine and per human-only path, at each config change.
- Teams mixing engines in one project (intent 0013): the same agent drifts between engines.
- Coders and directiva agents of each wave: a stale copy launches them on the wrong model or with an outdated prompt.

## Desired outcome

- One place to add, retire or change a gabo agent: one recipe per agent (prompt, skills, capabilities, model policy) that every engine reads (L1, L3).
- By default every agent runs on the main session's model; a role or a single launch can ask for another model, and that choice lives in one place (L2).
- A model or catalog change takes effect on every engine with no rebuild, or with one deterministic rebuild that leaves no copied value to drift.
- Each engine file carries only what that engine requires and nothing that can disagree with the recipe.
- `gabo check` reports any engine agent file without a recipe row, any row without its engine file, and any copied value that differs from its source.
- Existing projects migrate without losing files the owner edited.
- Proposed (plan change #1524): one command regenerates everything gabo owns on every engine in use, whoever launches it, and keeps the user's edits.
- Proposed (plan change #1524): one read-only command shows the state of every engine, with the same result from any engine or terminal, and fails when a piece is missing.
- Proposed (plan change #1524): `gabo update` ends with the current project complete or says what is missing, and no release ships without a passing upgrade test on the four engines.

## Constraints

- Research findings (assistant, 2026-12-21, scratch probe outside the repository), the facts the spec starts from:
  - Symlinked agent files load in all four engines: Claude Code 2.1.353 and OpenCode 2.5.0 verified live; Pi (gentle-pi 5.4.0) by source (`lib/agents-config.ts` follows links; discovers `<cwd>/.agents/*.md`, `.pi/agents`, `.pi/subagents`, non-recursive); Codex 0.174 by source only (`codex-rs/agent-roles/src/discovery.rs`, recursive, `.toml` only), not live because Codex loads project agents only in a trusted project.
  - One shared file for all engines is not viable: Codex needs TOML; OpenCode passes unknown frontmatter keys into the provider request (TRD, intent 0035 probes), so Claude keys such as `tools:` or `skills:` would leak; Pi reports unknown keys as notices.
  - Inherit the session model: Claude `model: inherit`; OpenCode, Codex and Pi omit `model` (Pi falls back to `default_model` or the session).
  - Per-launch model: Claude Agent tool `model` parameter (aliases only); Codex `spawn_agent` `model` and `reasoning_effort`, and `codex exec -m`; OpenCode `opencode run --model` (inside the Task tool unverified); Pi none (only `model_profiles` in `subagents.json` or frontmatter).
- Builds on intents 0034 (configuration layers and key classes), 0035 (per-engine role models) and 0044 (agents and configuration for the four engines); it may supersede parts of them, which the spec names.
- gabo writes no engine key it does not need, never edits the user's global engine config and never edits a subagent package's own files (intent 0026 D4, intent 0035).
- Agent files are committed and shared; a per-user choice must not change a committed file (intent 0035).
- `gabo.yaml` and the engine agent directories stay human-only paths (intent 0024 S5); links into them are subject to the same rule as copies.
- Reviewer and merge-gate configuration stay identical for everyone (TRD D13).
- Each changed engine contract is a separate reviewable commit with tests; test-first for behavior changes; generated artifacts in English.
- Out of scope, to be its own issue: the gabo shell guard did not block `ln -s` into human-only paths (`.claude/agents/...`) while it blocked `cp`, and it false-flags relative paths when the workdir is outside the repository.

## Open questions

| # | question | status |
|---|---|---|
Every row was answered by the owner on 2026-12-21 (L4, the recommended answer of each row; decisions recorded in memory under `gabo/decision/i0047/q1` to `q11`).

| # | question | status |
|---|---|---|
| 1 | Which product card holds this change? | answered (L4): [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171), as 0035, 0044 and 0045 |
| 2 | Shape of the single recipe | answered (L4): `agents.yaml` plus one canonical prompt per agent under `.gabo`, rendered into thin, deterministic per-engine files (minimal frontmatter, one-line body pointing to the canonical prompt); symlinks only where formats match (bodies, skills). Carried to spec S1-S4, D1-D3 |
| 3 | Default and on-demand models | answered (L4): logical tiers (`session`, `fast`, `standard`, `deep`) in `gabo.yaml` mapped per engine, default `session` (inherit), on-demand through each engine's per-launch channel. Carried to spec S5-S8, D4-D5 |
| 4 | Pi has no per-launch model channel | answered (L4): `.pi/subagents.json` `model_profiles` is generated from the recipe and `gabo check` flags drift. Carried to spec S9, D6 |
| 5 | Abstract capability vocabulary | answered (L4): in scope; mapped per engine to tools and permissions. Carried to spec S10, D7 |
| 6 | One engine-neutral review entry point | answered (L4): in scope as a prompt-level reference, implemented after intent 0046 lands. Carried to spec S11, D8 |
| 7 | One version and hash lock | answered (L4): in scope, `.gabo/agents.lock` replaces the four stamp formats. Carried to spec S12, D9 |
| 8 | `AGENTS.md` as the single instructions source | answered (L4): in scope where the engine reads it; otherwise a link. Carried to spec S13 |
| 9 | Per-engine conformance probe | answered (L4): in scope, including the Codex trusted-project live check. Carried to spec S14 |
| 10 | Migration of the built copies | answered (L4): hash against the lock; replace untouched copies, report edited ones and leave them. Carried to spec S15-S16, D10 |
| 11 | Unifying the prompts (L3) | answered (L4): inventory the per-engine differences in the spec (spec section 0.2), merge them in this intent's plan. Carried to spec S17 |
| 12 | Name of the review command (raised in the spec) | answered (L5): `gabo reviewer head`. Spec S11, D8 |
| 13 | Pre-lock files (raised in the spec) | answered (L5): replaced only with `--replace-prelock` plus a backup. Spec S15, D10 |
| 14 | Claude tier values (raised in the spec) | answered (L5): aliases only. Spec S8, D13 |
| 15 | Pointer or inline engine file body (raised in the spec) | answered (L5): pointer guarded by the S14 canary; inline only for an engine whose probe fails. Spec S3, S14, D12 |
| 16-22 | Raised by plan change #1524: edited files, agent sessions, rollback boundary, first upgrade from 0.22.2, live upgrade test, release split, identity line of an inline agent file | answered by the owner 2026-12-22: each recommended answer accepted (spec section 6) |
| 23 | Raised by the plan change tasks of 2026-12-23: does a known project whose folder is gone stay in the list (S30) or leave it (D21)? | answered by the owner 2026-12-24: it stays, shown as `gone`; see [spec](spec.md) section 6 |

## Links

| kind | reference |
|---|---|
| source issue | [#1465 One agent list for every engine: engine agent files reference it instead of copying it](https://github.com/testeos-z/gabo-ai/issues/1465) |
| plan change | [#1524](https://github.com/testeos-z/gabo-ai/issues/1524) (proposed 2026-12-22); related [#1514](https://github.com/testeos-z/gabo-ai/issues/1514) point 4 |
| PRD | [PRD](../../PRD.md) |
| TRD | [TRD](../../TRD.md) |
| spec | [spec](spec.md) (accepted by the owner 2026-12-21) |
| plan | [plan](plan.md) (approved by the owner 2026-12-21) |
| related intent | [0034 Per-user configuration layers](../0034-per-user-configuration-layers/intent.md), [0035 Per-engine role models](../0035-per-engine-role-models/intent.md), [0044 Update gabo agents and configuration for the four engines](../0044-update-gabo-agents-and-configuration-for-the-four-engines/intent.md), [0046 Incremental reviewer](../0046-incremental-reviewer/intent.md), [0013 Several engines in parallel in one project](../0013-several-engines-in-parallel-in-one-project/intent.md) |
