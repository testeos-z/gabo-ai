# Spec 0045 gabo asks for capabilities and never names a product

| field | value |
|---|---|
| intent | [0045-gabo-asks-for-capabilities-and-never-names-a-product](intent.md) |
| status | Accepted 2026-12-17 by the owner ("aprobado", section 7) |
| owner | gabo-pm |
| contributors | — |
| date | 2026-12-17 |

Fixed questions (mode auto, **Proposed (auto)** answers for the owner's one-pass approval): Q1 and Q2 are answered in section 1, Q3 in section 2, Q4 and Q5 in sections 3 and 4 (not applicable), Q6 in section 5, Q7 in section 6, Q8 in section 7.

Scope: what leaves the company and what `gabo init`, `gabo check` and the agents print or write (refusal text, detection, guardrails text, README and compatibility wording, skills text). The methodology adapter and historical documents are not decided here (section 6).

## 1. Requirements

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | When Pi has no package that provides subagents, `gabo init` (hook mode and the `engine integration:` report) and the `gabo-runtime-pi` Prerequisite shall refuse by naming the capability gabo needs, what it is for and how to check it, without naming a product, a vendor, a URL or an install command of a third-party product. | Given a Pi with no subagent package, When `gabo init` runs, Then the refusal text asks for "a package that gives Pi subagents" and states that gabo builds nothing without it, names no product or vendor, and still ends with `Then ask me to rebuild.` (or its successor chosen in the spec's text test). The quoted block of the skill equals `SubagentRefusal`. | Go unit test on `SubagentRefusal` and the report; skill text test that the skill block equals the constant (existing equality test, updated) |
| S2 | The refusal and the init report shall also ask for a memory capability, worded as a capability (a tool or server that provides `mem_search`, `mem_save`, `mem_update`, `mem_get_observation`), as a recommendation: a report line, never a refusal (section 6 question 5). | Given a Pi with subagents but no memory tools, When `gabo init` runs, Then the report names the memory capability and the four tool names, names no product, and it is a report line and gabo still builds (no refusal). | Go unit test on the init report; skill text test |
| S3 | Any package that gives Pi subagents shall be accepted, without naming a product as the recommendation: when `pi list` shows a package gabo does not recognize, `gabo init` shall not refuse but print that it cannot confirm subagents and ask the user to confirm them (section 6 question 3); it refuses only when `pi list` exits 0 and shows no package besides the gabo one. | Given `gabo-runtime-pi` Prerequisite step 3, Then it accepts any package once the agent confirms from its docs that it discovers project agents in `<cwd>/.pi/agents/` and which tool names it registers, its text names no product as an example, and a Go test covers the three `pi list` cases (recognized package, unrecognized package, none). | Skill text test (absence of product names, presence of the confirmation rule) |
| S4 | Detection shall keep accepting the package it recognizes today, by the same rules, without naming it in any printed text. | Given `pi list` output with `npm:<package>` (any `@<version>`) or a `git:` source whose last path segment is that package, or an exit-0 `pi list` with its launcher on PATH, When `gabo init` runs, Then the result is identical to `origin/dev` 2026-12-17 (no refusal, same writes, same report lines except the removed product wording). Every other `PiListNamesPackage` case keeps its result. | Existing `pi_test.go` and `engines_test.go` cases pass unchanged in outcome; differential check against a copy of the base commit (stdout, stderr, exit code, written files) |
| S5 | The `gabo init` autonomous-mode text and the `gabo check` line for the guardrails file shall describe the effect (the Pi subagent package asks before `git push`, so coders stop at push in an unattended wave) without naming the product. | Given `mode: auto` with `pi`, When `gabo init` and `gabo check` run, Then their lines name the file path, `autonomousMode` and the effect, no product name; the file bytes written are unchanged. | Go unit tests and golden files in `apps/cli/internal/slices/initcmd/testdata/guardrails-*.golden` updated; byte comparison of the written file against base |
| S6 | README, `docs/compatibility.md`, `docs/setup-prompt.md` and `packages/pi/README.md` shall state the Pi requirement as capabilities (subagents, memory) and shall not name, link or recommend a third-party product, framework or install command. | Given those files, Then the Pi row, the compatibility table, the "Pi needs a subagent package" paragraphs and the setup-prompt paragraphs say "a package that provides subagents" and "a memory tool or server" and contain no product name, vendor or URL of a third-party stack. | Text test over the four files (forbidden-term check with the allowlist of S9) |
| S7 | The skills `gabo-runtime-pi`, `gabo-setup`, `gabo-assistant`, `gabo-reviewer-notes`, `gabo-runtime-opencode` and `gabo-contract-methodology` shall be capability-neutral in their user-facing text, in the source (`apps/cli/internal/skills`) and the copies (`plugins/codex/skills`, `.gabo/skills`). | Given those skills, Then no user-facing sentence names or recommends a product; the copies equal the source; the skill size rules and every pinned string other than the changed ones hold. The `.claude` copies are human-only paths and are merged by the owner. | Skill text tests in `apps/cli/internal/skills`; copy diff; the eval rule of 0040/S2 (before and after per engine, or `eval: not run: <reason>`) |
| S8 | The change shall not break any user of the recognized package (breaking-change guard). | Given a project that works on `origin/dev` with that package on Pi, When the change is applied and `gabo init` then `gabo check` run, Then both exit as before and `.pi/settings.json` and the guardrails file are byte-equal to the base result. | Differential check (copy of the base commit in a `mktemp -d` directory) on a disposable repo; `go -C apps/cli test ./...` |
| S9 | A regression test shall fail when a product name returns to a user-facing surface. | Given the surfaces of S1, S2, S5, S6 and S7, When a case-insensitive search for the forbidden terms runs, Then it finds none outside an explicit allowlist of identifiers that only exist because a third party defines them (section 6 question 4: paths, variables, launcher and package matching in code and tests may remain; no explanatory or recommending sentence; historical documents are excluded, question 2). The allowlist is one file, each entry with its reason. | Go test over the embedded skills, the constants and the four documents, excluding the historical documents; seen failing first |
| S10 | The text that leaves the company shall be flagged for management review. | Given the PR, Then its body says README and `docs/compatibility.md` need management review before release and the PR is not requested for review before the owner can merge. | PR body check |

Non-goals: no change to the methodology adapter skill, `gabo.yaml`, `.claude`, `.github`, `AGENTS.md` or `CLAUDE.md` (human-only paths; section 6 question 1); no rewrite of historical intents, release notes, `docs/product/archive`, `evals` or the probes (section 6 question 2); gabo installs no package and never claims compliance with any regulation; ÁGORA/product rules of the company are untouched.

## 2. Design

The change is wording plus one new check; behavior stays the same except for what is recognized and printed.

- **Refusal text.** `SubagentRefusal` becomes a capability request. The `gabo-runtime-pi` Prerequisite step 4 quoted block stays equal to the constant (the existing test keeps both in sync).
- **Detection.** `PiListNamesPackage`, `namesGentlePi` and `GentleShellOnPath` keep the recognized package rules (S4). The names stay in code and tests because matching a package name is not a mention; printed text never carries them. Whether other packages are recognized by init is section 6 question 3.
- **Guardrails.** Constants `guardWrote` and `guardCheckLine` change wording only. The path and the written bytes stay (S5).
- **Documents and skills.** Text edits plus the S9 test. Source skills under `apps/cli/internal/skills`; copies regenerated the way the repository does today.

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | What the text asks for | A: capabilities only (subagents, memory) / B: capabilities plus "for example" a product list | A, accepted with the spec: the owner said the idea is not to promote; an example list is promotion by another name | Users get no install command from gabo; the agent explains the capability and installs only after the user accepts, as today |
| D2 | Where product names may remain | A: nowhere / B: only identifiers that a third party defines (path, variable, launcher, package match) | B, listed in one allowlist file with a reason each (owner accepted, section 6 question 4) | The S9 test is exact and each exception is visible |
| D3 | Compatibility | A: drop the recognized package / B: keep it recognized without naming it | B, accepted with the spec | Existing users keep working (S4, S8) |
| D4 | Memory | A: required (refusal) / B: recommended (report line) | B, owner accepted ("aprobado", 2026-12-17, section 6 question 5); gabo builds on Pi without memory tools today (`gabo-runtime-pi` capability table, "neither: bash only, report it") | No new refusal for existing users |

## 3. UX and app flow (optional)

Not applicable: no screen or flow changes; only the wording of existing CLI lines, documents and skills changes (wording rules of `DESIGN.md` section 10 apply to the new lines: what happened, why, what to do next).

## 4. DB migration steps (optional)

Not applicable: no stored data changes; the guardrails file bytes are unchanged (S5, S8).

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| Human-only paths (`review.human_only_paths`: `.github`, `AGENTS.md`, `CLAUDE.md`, `gabo.yaml`, engine directories) | The methodology adapter and its `.claude` copy name the product | Left untouched; section 6 question 1 |
| Organization rule: outgoing text needs management review | README and `docs/compatibility.md` change | S10: the PR flags it |
| Intent 0016 and 0023 pinned strings | Their pinned refusal and guardrails text change | The tests that pin them are updated in the same change; the owner accepts this spec first |
| Intent 0027 (coders follow the product's ODD and RDD) | Its title and goal name the product | Not edited (historical); section 6 question 1 |

## 6. Open questions

Each question was put to the owner in Spanish with the recommendation of gabo-pm. On 2026-12-17 the owner replied "aprobado" (relayed by the coordinator), accepting the spec and the recommendation on all five.

| # | question | status |
|---|---|---|
| 1 | Metodología (`methodology` en `gabo.yaml`, skill `gabo-methodology-gentle-ai`, intención 0027, RDD/ODD): ¿se queda como adaptador nombrado, se renombra a un adaptador genérico, o sale de «lo que gabo dice hacia fuera»? Recomendación: mantener el adaptador como una opción de configuración interna y nombrada (es un archivo de la persona, no un texto que gabo imprima ni recomiende), pero que ningún texto de init, README o compatibilidad lo promueva; renombrarlo ahora rompería `gabo.yaml` de quien ya lo usa. Solo tú puedes tocar `gabo.yaml` y `.claude`. | answered: owner accepted the recommendation ("aprobado", 2026-12-17); folded into S9 and Non-goals |
| 2 | Documentos históricos (43 archivos bajo `docs/product/intents`, notas de release, `docs/product/archive`, `evals`, `odd/tasks`, sondas): ¿se reescriben o quedan como registro? Recomendación: dejarlos como registro histórico (reescribirlos falsifica la historia y no salen de la empresa como texto de producto), y excluirlos del test S9; revisar solo lo que se publica (README, compatibilidad, setup-prompt, paquete Pi, notas de release futuras). | answered: owner accepted the recommendation ("aprobado", 2026-12-17); folded into S9 |
| 3 | Detección: hoy `gabo init` solo reconoce un paquete de subagentes. ¿Cómo reconoce uno que no conoce? Opciones: (a) lista interna de paquetes conocidos; (b) si `pi list` muestra algún paquete distinto del de gabo, no rechazar sino imprimir «no puedo confirmar que tengas subagentes; confírmalo» y dejar que el agente lo compruebe con la regla de `.pi/agents`; (c) una clave nueva en `gabo.yaml` donde el usuario declara su paquete. Recomendación: (b); es la única que acepta «cualquier paquete que dé subagentes» sin que gabo nombre ninguno; se sigue rechazando solo si no hay ningún paquete, y `gabo check` sigue fallando si el agente construido carece de herramientas. (c) añadiría una clave a `gabo.yaml` y sería otra intención. | answered: owner accepted the recommendation ("aprobado", 2026-12-17); folded into S3 |
| 4 | Identificadores que existen porque un tercero los define (la ruta `.pi/gentle-ai/runtime-guardrails.json`, las variables `GENTLE_PI_*`, el lanzador en el PATH, el nombre del paquete que reconoce la detección, la tabla «versiones probadas» de `docs/compatibility.md`): ¿cuentan como «mencionar»? Recomendación: sí pueden quedar donde son funcionales (rutas, variables, coincidencia de paquete, código y tests), en una lista de excepciones con motivo, pero no en frases que expliquen o recomienden, y la tabla de versiones probadas pasa a decir «paquete de subagentes probado: versión» sin enlace ni promoción si dirección lo aprueba. | answered: owner accepted the recommendation ("aprobado", 2026-12-17); folded into S6 and S9 |
| 5 | Memoria: ¿es requisito (gabo rechaza sin ella) o recomendación (una línea en el informe)? Hoy gabo construye en Pi sin herramientas de memoria y lo informa. Recomendación: recomendación, no rechazo; cambiarlo a requisito rompería a quien hoy trabaja sin memoria y no lo pediste así. | answered: owner accepted the recommendation ("aprobado", 2026-12-17); folded into S2 and D4 |

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| owner | 2026-12-17 | "aprobado" (the owner's reply to the coordinator's relay, which offered to merge #1397 and answer the five questions with "acepto las recomendaciones"); accepts the spec and the recommendation on questions 1 to 5 |
