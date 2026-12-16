# Intent 0041 Profile workers, human-like review and measured skills follow-up

| field | value |
|---|---|
| intent id | 0041-profile-workers-human-like-review-and-measured-skills-follow-up |
| status | Draft: spec accepted by the owner 2026-12-16, no plan yet |
| owner | gabo-pm |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) (closed, as for intent 0040) |
| intent issue | [#1276](https://github.com/testeos-z/gabo-ai/issues/1276) |
| plan change | [#1277](https://github.com/testeos-z/gabo-ai/issues/1277), moves the unfinished tasks of 0040 here |
| date | 2026-12-16 |

## Problem

Intent [0040](../0040-profile-workers-human-like-review-and-measured-skills/intent.md) (#1164) asked for profile workers, human-like review and measured skills. Its release 0.14.0 (0040 task T35) ships only what is merged when T36 is done (0040 spec S25). Twenty of its tasks are still open and will not ship in that release. On 2026-12-12 the owner decided (0040 plan, question 10, reply "si") that each unfinished task moves to a follow-up intent, so the work is tracked and released on its own and the release notes name what was left.

The owner statements, verbatim, are the source of this intent. They are copied unchanged from intent 0040 (L1 to L14). Spelling of L11 to L14 is open question 37 of 0040.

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
| L15 | "prefiero ver lo siguiente.\n\n\n1. que sea en formato toon token oriente object notation, para disminuir el gato de tokens.\n\n2. lo probaremos en esata misma session en un sub agente para revisar el posible error . no aislemos esa prueba correla en esta session directo" (English: "I prefer to see the following. 1. That it be in TOON format (Token-Oriented Object Notation), to reduce the token cost. 2. We will test it in this same session with a sub-agent to look for the possible error. Do not isolate that test; run it here in this session directly.") (line breaks of the original written as `\n`; owner, 2026-12-16; spec 0041/S1, S10) |
| L16 | "me gustaria unificarlo en toon" (English: "I would like to unify it in TOON.") (owner, 2026-12-16; spec 0041/S1) |
| L17 | "1. el schema debe ser mas flexibe debe pedir nuemro de campos minimos no maximos, si el campo no esta se acepta igual.\n\n2. quiero que hagmaos un E2E de esto revisa la skill, el script para crear los informes y todo del agente que lo crea y como lo revisamos quiero saber quien lo crea donde existe la discrepancia" (English: "1. The schema must be more flexible: it must require a minimum number of fields, not a maximum; if a field is missing, it is accepted anyway. 2. I want an E2E of this: review the skill, the script that creates the reports and everything of the agent that creates it, and how we review it. I want to know who creates it and where the discrepancy is.") (line breaks of the original written as `\n`; owner, 2026-12-16; spec 0041/S2, S9) |
| L18 | "si arreglalo lo quiero listo para lanzar la nueva version" (English: "yes, fix it; I want it ready to launch the new version.") ("si arreglalo" answers the assistant's recommendations of 2026-12-16 for the outcome object: TOON only, flexible schema, named optional fields, prefilled fields, allowed values, stop check on every engine, eval runner PATH and task id, and the `--base` default; owner, 2026-12-16; spec 0041/S3 to S8, S11) |
| L19 | "ok, seguimos con ese intnet" (English: "ok, we continue with that intent"). Reply to the assistant's question "¿Aceptas la spec 0041 con las cuatro recomendaciones que te di?" (English: "Do you accept spec 0041 with the four recommendations I gave you?"). It accepts spec 0041 with the recommended answers to questions 7 to 10 (spec section 6 and 7); owner, 2026-12-16. |
| L20 | "si las acepto con un cambio la version sera 0.16.0 recuedna que suvimos de version 2 en 2 con versionado formato S.F.F  STABLE.FEAT.FIX" (English: "yes, I accept them with one change: the version will be 0.16.0; remember that we bump the version by 2, with the version format S.F.F, STABLE.FEAT.FIX"). Reply to the assistant's question "¿Acepto las cinco recomendaciones?" (English: "Do I accept the five recommendations?") on the five recommendations of 2026-12-16: the test data of T34 (spec 0041/S1 amended, not the first 15 fixtures), the release (this intent ships in 0.16.0; 0.14.0 is published as it is), the title (spec question 1), the scope of #1266 and #1274 (spec question 2), and the plan changes of T9 and T15 (accepted; gabo-dev-lead writes them into plan.md). Owner, 2026-12-16; resolver: owner, mode: manual. |

What is wrong or missing today, in product terms (copied from 0040, the parts the moved tasks address):

1. **One worker shape only.** `gabo-coder` can only write and check code; a task that needs design, mathematics or documentation work gets a coder whose done contract is code checks.
2. **Review is mechanical only.** The reviewer runs build, vet and test and returns a `VERDICT`; nothing checks the change the way a person would (using the app in a browser, checking a design against its rules, reading a document against a rubric).
3. **Workers cannot look outside.** A coder stuck on an error cannot search the web for a known fix.
4. **The owner cannot see a wave at a glance.** There is no live list of the wave's items with their state, no one-paragraph wave summary and no way to pick one task and get its status explained. `gabo-status` covers intents only.
5. **Changes to agents are not measurable.** There is no end-to-end task-completion eval measured per engine, skills grew large (`gabo-assistant` 41,506 characters, `gabo-cycle` 47,775 characters on `origin/dev` 2026-12-11), done and report gates parse prose lines, nobody knows which of the 35 catalog skills are used or what they cost, and the wave `Measures` tokens line usually reads `unknown`.
6. **Standards are not enforced.** Project standards (code, docs, design, data, process, product rules) live as text; few become checks that fail fast, and only for code.
7. **Planning runs as separate subagents** although the cited article (L1) argues for folding subagents into the main loop when that is cheaper and no worse; gabo has a Role Trial (intent 0022) but has not run it.
8. **Gabo leaves branches and worktrees behind.** Flows that create a branch or a worktree do not remove it after the merge unless a session is resumed for it; the owner found dozens of merged branches and a stale worktree in this repository (L8; evidence in spec S24).
9. **Questions reach the owner one at a time.** The assistant asks one question per message in the UX 1.5 shape and asks the next only after the answer, so a wave or a spec with many open points costs the owner many round-trips, and the recommended answer is not shown next to each question (L10; evidence in spec S26).

### Outcome object (added 2026-12-16, owner statements L15 to L18)

- Workers return their outcome as one JSON object, which costs more tokens than needed. Measured in the session of 2026-12-16 on 15 real outcomes: TOON used 17 to 19 percent fewer tokens than pretty JSON in that run, and the round trip was lossless. gabo-pm did not re-measure it; the figure is re-measured in the PR (spec 0041/S1).
- The schema rejects every field it does not name and requires 20 fields, while the coder skill asks for fields the schema has no slot for: open questions, leftovers, unverified and resources.
- The stop check that validates the object runs only on Claude Code. The eval runner gives the coder whatever `gabo` is on PATH; the owner's run of 2026-12-16 scored the isolated round 0 of 5 because that `gabo` (0.10.0) has no `outcome` command.
- Nobody can see at once who creates the object and where the skill, the script, the schema and the checks disagree (L17, point 2).

## Who is affected

The owner, who approves scope and releases, and every gabo user whose waves run the workers, review, status and planning skills that the moved tasks change. How often this happens is not measured: the per-wave records that would show it are task T7 of 0040, which is moved here.

## Desired outcome

- Every moved requirement (spec section 1, the 0040 requirements with at least one moved task) meets its acceptance criteria as written, and each change lands in its own PR with the before and after eval run per engine that 0040 S2 requires.
- The 20 moved tasks are tracked under this intent; the owner decides which release ships them.
- The release notes of 0.14.0 name these tasks as left for this intent (0040 S25).
- The worker outcome object is TOON, flexible, checked at every engine's coder stop and mapped end to end; it is ready to launch in the next release, and the release decision stays the owner's (spec 0041/S1 to S11).

## Constraints

- 0040 S2: one change per PR, each with an eval run before and after against the accepted baseline (0040 task T4).
- Human-only paths (for example `gabo.yaml`, `AGENTS.md`, `CLAUDE.md`, `.claude/`, `.github/`) are merged by the owner (0040 plan, step 2a and `review.human_only_paths`).
- 0040 S20: nothing in this intent publishes, merges into `main`, or changes a programme, strategy, organization or CRM without human approval.
- The owner decisions recorded in 0040 stay in force; in particular T9 and the T15 rename ship in the same release (0040 plan, question 17).

## Known work carried in

| issue | title | state | status |
|---|---|---|---|
| [#1266](https://github.com/testeos-z/gabo-ai/issues/1266) | I0040 follow-up: harden session-sweep.sh failure paths (native review of T42) | open | carried as known work (open question 2) |
| [#1274](https://github.com/testeos-z/gabo-ai/issues/1274) | I0040 follow-up: harden outcome stop hook and wave-case.sh (native review of T45, T5) | open | carried as known work (open question 2) |
| [#1275](https://github.com/testeos-z/gabo-ai/issues/1275) | Draft PR: hardening of wave-case.sh from #1274, the T5 part; base is the 0040 intent branch, to be retargeted when 0041 starts | draft PR | carried as known work (coordinator, 2026-12-16); retarget to the 0041 branch when it starts |
| #1274 (T45 part) | The T45 part of #1274 (outcome stop hook) has no task yet | open | no task and no owner yet; proposed owner gabo-dev-lead, needs its own task in 0041 (open question 6 of spec) |

## Open questions

| # | question | status |
|---|---|---|
| 1 | Is the title and folder name final? Proposed (auto): as written; the name is a proposal and can change until the spec is accepted. | answered 2026-12-16: as written (L20; spec question 1). |
| 2 | Are #1266 and #1274 part of this intent? Proposed (auto): yes, as known work, because both come from native reviews of 0040 tasks. | answered 2026-12-16: yes, in scope (L20; spec question 2). |
| 3 | T5 (#1170): PR #1269 merged on 2026-12-16 into the 0040 intent branch, but its tracker issue is still open. It is not part of this intent. Proposed (auto): the owner or gabo-dev-lead closes #1170 after checking the merge. | open: owner or gabo-dev-lead |
| 4 | Spelling of the owner L14 statements (0040 question 37). | carried to 0040 question 37 (open) |
| 5 | Which release ships this intent? | answered 2026-12-16: release 0.16.0 (L20; spec question 5). |
| 6 | The T45 part of #1274 (outcome stop hook) needs its own task in this intent (spec question 6). | open: owner or gabo-dev-lead |
| 7 | Which fields form the required minimum of the outcome object (spec question 7)? | answered 2026-12-16: accepted (spec question 7) |
| 8 | Status for a task with no pull request, such as an eval case (spec question 8). | answered 2026-12-16: accepted (spec question 8) |
| 9 | Approve the new Go dependency for TOON (spec question 9). | answered 2026-12-16: approved, pinned at v1.0.1 (spec question 9) |
| 10 | Spelling of L15 to L18, kept verbatim (spec question 10). | answered 2026-12-16: kept as written (spec question 10) |

## Links

| kind | reference |
|---|---|
| product card | [#171](https://github.com/testeos-z/gabo-ai/issues/171) |
| intent issue | [#1276](https://github.com/testeos-z/gabo-ai/issues/1276) |
| plan change | [#1277](https://github.com/testeos-z/gabo-ai/issues/1277) |
| previous intent | [0040](../0040-profile-workers-human-like-review-and-measured-skills/intent.md) (#1164) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) |
| plan | none yet: written by gabo-dev-lead after the spec is accepted |
