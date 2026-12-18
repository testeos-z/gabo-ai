# Intent 0040 Profile workers, human-like review and measured skills

| field | value |
|---|---|
| intent id | 0040-profile-workers-human-like-review-and-measured-skills |
| status | Specified (spec accepted by the owner 2026-12-11; S24 and S25 added and accepted by the owner 2026-12-11, plan change [#1200](https://github.com/testeos-z/gabo-ai/issues/1200); S26 added at the owner's request 2026-12-11, plan change [#1206](https://github.com/testeos-z/gabo-ai/issues/1206); S11, S5 and S22 amended at the owner's request 2026-12-14, plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228), accepted by the owner 2026-12-14) |
| owner | gabo-pm |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) (the card is closed; the owner confirms whether it still holds this change, see open question 12 of the spec) |
| intent issue | [#1164](https://github.com/testeos-z/gabo-ai/issues/1164) |
| date | 2026-12-11 |

## Problem

The owner's statements, verbatim (2026-12-11), are the source of this intent:

| id | statement |
|---|---|
| L1 | "investiga porfavor sobre un informe que publica antropic de que es mejor reducir los sub agentes busca ese paiper" (source found by the assistant: [Building agents: when to fold subagents into your main agent loop](https://claude.com/resources/articles/building-agents-when-to-fold-subagents-into-your-main-agent-loop), Diane Sarkis, 2026-10-22; public evidence, cited by the assistant, not re-read by gabo-pm) |
| L2 | "ok, tambien cambiariamos la logica de gabo coder. 1. ahroa se llamara worker osea trabnajador la idea es que lo ajustes para ser dise;ador y matematico o similar crear trabajadores para la tarea que necesites. 2. el revisor de gabo debe ser lo mas parecido a un ser humano en su revision ejemplo si es revisar codigo haga pruabas E2E con interaccion con el navegador y en otros como casos el dise;o reglas que cumpla con ellas y similar pero wegun apra que lo quieres y podamos crear skills y similareas el agente 3. los agentes aun puedan investigar si en intenet existe un ejemplo de como solucionar errores y luego lo arregla solo" |
| L3 | "el asistente siemrpe plantea que crear el trabajadores con las mejroes practivas" |
| L4 | "sera un intent completo quiero saber tambein que otras mejroas recomiendas" |
| L5 | "los tomo las 7 recomendaciones 1. los worker deben tener su propio nombre como gabo-worker-design o gabo-wk-coder 2. que mantenga dar estrella en gh 3. que debe usar una lsita de tareas o herramienta de ToDo para mostrar todo lo que se debe hacer y su estatus global de la ola 4. agregaremos gabo-status-wave que dara una tabla un un parrafo de como vamo la ola y gabo-status-task que liste las tareas y te permita elejir una para ver su estatus explicado" |
| L6 | "odemos agregar una tarea o comandos para gestionar los workers o similares ?" |
| L7 | "debmos usar algo similar a https://raw.githubusercontent.com/CodelyTV/agent-harness/refs/heads/main/.agents/skills/deterministify/SKILL.md para crear los estandares del proyecto que no sean solo de codigo sino general" |
| L8 | "pero mira tenemos cientos de ramas gabo tiene ese error continuo deja ramas y worktree sueltos debemos asegurar de que gabo-ai deje limpias las rmas y worktree" (added 2026-12-11 by plan change [#1200](https://github.com/testeos-z/gabo-ai/issues/1200)) |
| L9 | "1. limpialo aqui en este repo.\n2. en este intent agregaremos un aprche para arreglar este error y que gabo no siga dejando ramas y worktree basua.\n3. y subiermos la version a 0.14.0" (line breaks of the original written as `\n`; added 2026-12-11 by plan change [#1200](https://github.com/testeos-z/gabo-ai/issues/1200)) |
| L10 | "tenemos otro cambios las preguntas se precentaran asi en lista tabla y con recomendaciones" ("asi" refers to the assistant's message right before it: every open item at once as a numbered table with the columns "#", "Duda" and "Mi recomendación", then one closing question asking whether to apply the recommendations; added 2026-12-11 by plan change [#1206](https://github.com/testeos-z/gabo-ai/issues/1206)) |
| L11 | "Sí, ábrelo. Quiero que el agente levante dos navegadores para buenas prácticas: 1. Que el usuario recomiende dónde buscar o que pueda indicar dónde buscar. 2. Buscar en fuentes reconocidas de expertos de esa área: primero busca dichas fuentes y luego busca en ellas; para código, GitHub (gh), y para diseño, hojas de estilo." (English: "Yes, open it. I want the agent to launch two browsers for best practices: 1. The user can recommend where to search, or can point out where to search. 2. Search recognized expert sources of that area: first find those sources, then search in them; for code, GitHub (gh), and for design, style sheets.") ("Sí, ábrelo" answers the assistant's offer to open this plan change; "two browsers" means two search routes; the request came after the assistant reported that S11 quotes "con las mejores practicas" but no acceptance criterion asks for best-practice research; added 2026-12-14 by plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228)) |
| L12 | "Ahora, sobre los trabajadores temporales: ¿el documento de Anthropic considera que sería bueno tener esos dos tipos de trabajadores, o mejor los guardamos todos por defecto y luego, si el usuario no usa uno, él mismo lo puede quitar o el agente le dice que puede quitarlo?" (English: "Now, about temporary workers: does the Anthropic document consider it good to have those two kinds of workers, or should we keep them all by default and then, if the user does not use one, the user can remove it or the agent tells them they can remove it?") and, to the assistant's question "¿añado a este mismo PR la regla de los workers, «se guardan todos y el agente propone retirar los que no se usan en 5 olas»?", "Sí, añádelo." (English: "Yes, add it.") (the assistant had reported that the two Anthropic articles do not discuss temporary versus persistent specialists, but advise starting simple, keeping the specialist's steps in skills, checking how often a skill is used and deleting dead weight; added 2026-12-14 by plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228)) |
| L13 | "Corrige los errores ortográficos en mis palabras en español y ponlo tambien en inglés" (English: "Correct the spelling mistakes in my Spanish words and also put it in English"). Spelling corrected and English translation added at the owner's request (2026-12-14): L11 and L12, and every place plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228) repeats them (spec S5, S11, S22 and question 35, issue #1228, PR #1229), show the corrected Spanish followed by the English translation; L1 to L10 and the older quotes stay verbatim. Added 2026-12-14 by plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228) |
| L14 | "pero si esa es una estructura fija que debe tener el documeto no seria mejor dejarlo en un script de la skill que minimo cree la estructura base ? con espacios vacios y un script para validarlo ?" (English: "But if that is a fixed structure the document must have, wouldn't it be better to leave it in a script of the skill that at least creates the base structure, with empty slots, and a script to validate it?"); "si este maco de trabajo esta obligao a usar modelos grandes perderemos el punto del mismo" (English: "If this workflow is forced to use large models, we will lose the point of it"); "aun manejaremos la nomenglatura de spec, plan y task ?" (English: "Will we still keep the naming of spec, plan and task?"; answered: yes, unchanged); "ok, aplica estas mejroas" (English: "ok, apply these improvements"; approval of the scope of S27, given after the assistant proposed it). Quoted as the owner wrote them on 2026-12-14; spelling is open question 37 in spec.md. Added 2026-12-14 by plan change [#1245](https://github.com/testeos-z/gabo-ai/issues/1245) |

What is wrong or missing today, in product terms:

1. **One worker shape only.** `gabo-coder` can only write and check code; a task that needs design, mathematics or documentation work gets a coder whose done contract is code checks.
2. **Review is mechanical only.** The reviewer runs build, vet and test and returns a `VERDICT`; nothing checks the change the way a person would (using the app in a browser, checking a design against its rules, reading a document against a rubric).
3. **Workers cannot look outside.** A coder stuck on an error cannot search the web for a known fix.
4. **The owner cannot see a wave at a glance.** There is no live list of the wave's items with their state, no one-paragraph wave summary and no way to pick one task and get its status explained. `gabo-status` covers intents only.
5. **Changes to agents are not measurable.** There is no end-to-end task-completion eval measured per engine, skills grew large (`gabo-assistant` 41,506 characters, `gabo-cycle` 47,775 characters on `origin/dev` 2026-12-11), done and report gates parse prose lines, nobody knows which of the 35 catalog skills are used or what they cost, and the wave `Measures` tokens line usually reads `unknown`.
6. **Standards are not enforced.** Project standards (code, docs, design, data, process, product rules) live as text; few become checks that fail fast, and only for code.
7. **Planning runs as separate subagents** although the cited article (L1) argues for folding subagents into the main loop when that is cheaper and no worse; gabo has a Role Trial (intent 0022) but has not run it.
8. **Gabo leaves branches and worktrees behind.** Flows that create a branch or a worktree do not remove it after the merge unless a session is resumed for it; the owner found dozens of merged branches and a stale worktree in this repository (L8; evidence in spec S24).
9. **Questions reach the owner one at a time.** The assistant asks one question per message in the UX 1.5 shape and asks the next only after the answer, so a wave or a spec with many open points costs the owner many round-trips, and the recommended answer is not shown next to each question (L10; evidence in spec S26).

## Who is affected

- The owner, at every wave: cannot staff a non-code task, cannot see wave progress without asking, and cannot tell whether an agent change made things better or worse.
- The assistant, at every wave: launches one worker shape for every task.
- Teams adopting gabo for design or analysis work: today they get a code-only worker.

## Desired outcome

- Before each wave, the owner sees which workers the assistant proposes (profile, skills, review type) and approves any new skill.
- Each task is done by a worker named for its profile, with a done contract that fits the profile.
- Review includes a human-like check suited to the task type, on top of the deterministic gate.
- A worker can find a fix on the web, citing its sources, without sending project or client data out.
- The owner sees the wave as a todo list, as a table with one paragraph, and can pick one task to get its status explained.
- Every change above is measured against an eval baseline per engine before it is kept, and each wave reports a real cost or a stated `unknown`.
- The owner can list, inspect, add and retire worker profiles, with approval for any change to the catalog.
- The project's mandatory standards, of every artifact kind, fail in seconds as deterministic checks; what no rule can check reaches the human-like review.
- The GitHub star question of setup stays as it is today.
- After a gabo flow's PR merges, its branch and worktree are gone; at session start the owner sees any merged or stray branch and worktree gabo found, and nothing unmerged or not owned by gabo is deleted.
- Open questions reach the owner together, as one numbered table with a recommended answer per row and one closing question; nothing is applied before the owner answers (L10).
- This intent ships as release 0.14.0 (L9).

## Constraints

- Measurement first: the eval set lands before any other change, and the changes land one at a time so each is measurable (assistant guidance accepted by the owner, L5).
- A change to a hook or a `gabo-*` skill triggers the agent eval rule of intent 0030 S3.
- Assistant-only routing: the assistant is the only launcher of gabo subagents (intent 0039).
- Renaming `gabo-coder` is a contract change consumed by `agents.yaml`, the four `gabo-runtime-*` skills, `gabo check` (`checkFormerAgents`) and tests (high-risk item 3).
- Generated runtime folders (`.claude/`, `.codex/`, `.agents/`, `.pi/`, `.opencode/`) are in `review.human_only_paths`: the owner merges those changes.
- Organization rules: nothing auto-publishes or changes strategy, programme, organization or CRM without human approval; every agent output carries trace fields (trace id, sources, prompt version, model, cost, author, review status); no credentials in any artifact; no client data sent to the web.
- Main merge, tags and secrets stay with the owner. Plan changes follow the Plan-Change Flow (TRD D7).
- Never write or accept section 7 of a spec on the owner's behalf.

## Open questions

| # | question | status |
|---|---|---|
| 1 | Worker naming: `gabo-worker-<profile>` or `gabo-wk-<profile>` (L5 gives both)? | answered by the owner 2026-12-11 (spec question 1) |
| 2 | Which planning-fold stages (R6) belong to this intent? | answered by the owner 2026-12-11 (spec question 11) |
| 3 | Which product card holds this change, since #171 is closed? | answered by the owner 2026-12-11 (spec question 12) |
| 4 | Every other open point | answered by the owner 2026-12-11 (spec section 6) |
| 5 | Open points of S24 and S25 (added by plan change #1200) | answered by the owner 2026-12-11 (spec section 6, questions 22 to 29) |
| 6 | Open points of S26 (added by plan change #1206) | answered by the owner 2026-12-11 (spec section 6, questions 30 to 34) |
| 7 | Temporary or persistent workers (spec question 35) | answered by the owner 2026-12-14 (spec question 35, L12): no temporary type; profiles persist until retired; unused in 5 consecutive waves, the assistant proposes retiring |

## Links

| kind | reference |
|---|---|
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) |
| plan | [plan](plan.md) (not written; `gabo-dev-lead` after the owner accepts the spec) |
| related intent | 0022-measure-roles (Role Trial), 0030 (agent evals), 0037 (discoverability star), 0039 (assistant-only verifier routing), 0033 (coder worktree cleanup after merge), 0038 (release 0.10.0 policy, `.gabo/VERSION`) |