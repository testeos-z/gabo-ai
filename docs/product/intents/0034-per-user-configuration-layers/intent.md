# Intent 0034 Per-user configuration layers

| field | value |
|---|---|
| intent id | 0034-per-user-configuration-layers |
| status | Specified |
| owner | gabo-pm |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) |
| intent issue | [#921](https://github.com/testeos-z/gabo-ai/issues/921) |
| date | 2026-12-02 |

## Problem

Owner request, verbatim: "quiero plantear una mejora a gabo que cada usuario pueda tener sus propias configuraciones de gabo para trabajar, si su suscriccion tiene otro modelos o es de menos alcance, o si usa una distinta, tiene cosas que son unificadas como la memoria pero otras son customizable locales, como modelos, proveedores ysimilares. quiero que plantees que es glboal del equipo y que es del usuario concreto." Follow-up: "si lo quiero, ademas que a las configuraciones personales el global podra una por defecto si el local no la configurao".

Today gabo has two config layers, the user file and the project file `gabo.yaml`, and the project always wins. Only four keys (`alias`, `language`, `tone`, `interaction_level`) are personal. Everything else, such as which engine runs the coder or how many coders run in parallel, is decided once for the whole team. Teammates whose subscription covers other models, has less reach or uses another provider cannot adapt gabo to themselves without editing the shared file, and there is no key at all for model, provider or effort. There is also no written rule for which settings must stay identical for everyone (the merge gate, memory) and which may differ per person.

## Who is affected

- Each developer using gabo, every session: their subscription, engines and limits differ from the owner's.
- The team owner, who needs the merge gate, review rules and shared memory to stay identical for everyone.
- The wave ledger and PR readers, who cannot tell which engine, model and provider produced a task.

## Desired outcome

- Every config key is declared as team-locked, team-default user-overridable, or personal, and the rule is checkable.
- A developer sets their own models, providers, effort and similar without touching the shared `gabo.yaml` and without committing anything.
- A personal setting falls back to the developer's global default when the project-local one is unset, and then to the team default.
- The team can bound what a user may choose, and gabo reports a value beyond the limit.
- Memory, the merge gate and the review rules stay identical for every user.
- The ledger and the PR show which engine, model and provider produced each task.

## Constraints

- No secret values in any layer; credential variable names only (R21).
- The reviewer and merge gate configuration is identical for everyone (TRD D13 and the reviewer rules).
- Config layering and key classes follow the existing loader behavior and D11/D22; this change extends them.
- Plan changes touch only `docs/product` and tasks (D7); this intent writes no code.

## Open questions

| # | question | status |
|---|---|---|
| 1 | Which product card holds issue #921? | answered (2026-12-02, owner delegated the choice): #171 Runtime integrations, the card for engines, models and providers; #492 is closed |
| 2 | Which keys are team-locked, team-default user-overridable and personal? | carried to spec (S1-S3) |
| 3 | What file holds a developer's per-project settings, and what is the precedence? | carried to spec (S4, S5) |
| 4 | How does the team bound what a user may choose? | carried to spec (S7) |
| 5 | How are engine, model and provider traced per task? | carried to spec (S10) |

## Links

| kind | reference |
|---|---|
| intent issue | [#921](https://github.com/testeos-z/gabo-ai/issues/921) |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) |
| PRD | [PRD](../../PRD.md) |
| TRD | [TRD](../../TRD.md) |
| spec | [spec](spec.md) |
| plan | [plan](plan.md) (not written: spec awaits acceptance) |
| related intent | [0008 Stricter gabo check](../0008-stricter-gabo-check/intent.md) |
