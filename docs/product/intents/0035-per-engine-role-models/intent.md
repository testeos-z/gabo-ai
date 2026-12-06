# Intent 0035 Per-engine role models

| field | value |
|---|---|
| intent id | 0035-per-engine-role-models |
| status | Specified |
| owner | gabo-pm |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) |
| date | 2026-12-03 |

## Problem

Owner request, verbatim: "en la lista de preguntas y configuraciones tenemos forma de configurar los modelos fijos de los agentes de gabo, deberia ser por herramienta, ejemplo en Pi crear un perfil. o en claude definirlo en el .claude/setting.json y asi por cada agente opencode y codex igual que para coder usen un modelo ligero y asi sigan segun que suscripcion paguen que modelos tiene disponible y que herramienta usa". The owner confirmed the direction: per-engine, per-role models that each runtime applies when it builds the agents, validated against limits.

Today no gabo runtime applies a model to any agent. Intent 0034 adds `models.<role>`, `effort.<role>` and `provider.<role>` for three roles, but the values are only recorded: the Claude, Codex, OpenCode and Pi runtimes write no model into the agents they build, and a Pi coder takes whatever model the owner's Pi has. There is no key for the directiva agents (pm, dev-lead, db-master, frontend, plan-reviewer). One free-text model per role cannot serve a team that mixes engines, because a Claude model name is not valid for Codex and the reverse. A developer cannot say "use a light model for the coder" and have each tool honor it, and the team cannot bound which models a user may pick.

## Who is affected

- Each developer using gabo, at setup and whenever their subscription or engine changes: the available models differ per subscription and per tool.
- The team owner, who wants a cost-aware default (for example a light coder model) and a bound on what users choose.
- Wave and PR readers, who need to know which model actually ran a task.

## Desired outcome

- A developer or the team sets the model (and effort where the engine supports it) per engine and per agent role, and the engine's own agent actually runs on it.
- A model name is only ever applied to the engine it belongs to.
- Unset means the engine's own default; nothing is invented.
- The team can list the models a user may choose per engine, and gabo reports a value outside the list.
- Where gabo cannot apply a value on an engine, it says so instead of silently ignoring it.
- The ledger and the PR show the model that was really applied.

## Constraints

- Follows the layers and key classes of intent 0034 (team `gabo.yaml` < global user file < `gabo.local.yaml`; class A team-locked, class B user-overridable); this change extends them.
- Reviewer and merge-gate configuration stay identical for everyone (TRD D13).
- gabo writes no engine key it does not need, never edits the user's global engine config, and never edits a subagent package's own files (runtime skills; intent 0026 D4).
- Agent files are committed and shared; a per-user choice must not change a committed file.
- No secrets in any layer (R21); `gabo.yaml` is a human-only path (intent 0024 S5).
- Plan changes touch only `docs/product` and tasks (D7); this intent writes no code.

## Open questions

| # | question | status |
|---|---|---|
| 1 | Which product card holds this intent? | answered (2026-12-03): #171 Runtime integrations, as 0034 (engines, models, providers) |
| 2 | Which key shape serves several engines? | carried to spec (S1, D1) |
| 3 | How does a per-user model reach an agent file that is committed? | carried to spec (S4, S5, D3) |
| 4 | What does gabo do on Pi, which has no documented per-agent model key? | carried to spec (S6, D5) |
| 5 | How are allowed models bounded? | carried to spec (S7) |

## Links

| kind | reference |
|---|---|
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) |
| PRD | [PRD](../../PRD.md) |
| TRD | [TRD](../../TRD.md) |
| spec | [spec](spec.md) |
| plan | [plan](plan.md) |
| related intent | [0034 Per-user configuration layers](../0034-per-user-configuration-layers/intent.md) |
| related intent | [0026 Pi probe follow-ups](../0026-pi-probe-follow-ups/intent.md) |
