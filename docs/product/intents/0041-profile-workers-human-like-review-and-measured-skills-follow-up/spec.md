# Spec 0041 Profile workers, human-like review and measured skills follow-up

| field | value |
|---|---|
| intent | [0041-profile-workers-human-like-review-and-measured-skills-follow-up](intent.md) |
| status | Draft, pending owner acceptance |
| owner | gabo-pm |
| contributors | — |
| date | 2026-12-16 |

## 1. Requirements

This spec adds no requirement. It carries the requirements of intent 0040 that have at least one moved task, unchanged in text, acceptance criteria and verification. Ids keep the 0040 form (`0040/S<n>`) so that task rows, owner answers and eval references stay valid. A requirement whose tasks stay in 0040 is partly here; section 1.1 lists the moved and the remaining tasks of each.

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| 0040/S2 | Each later requirement of this intent shall land as its own change, with an eval run before and after it against the accepted baseline, and shall not be kept when its pass rate falls below `eval.pass_threshold` or below the baseline on any engine that ran. | Given a change of Parts B to F, When its PR is reviewed, Then the PR names the baseline and carries the after-run report per engine (or `eval: not run: <reason>`). Given a drop, Then the existing intent 0030 notice holds the automatic merge. | PR body check; eval run reports |
| 0040/S4 | The wave report `Measures` shall report the real cost of the wave per engine (tokens and money) from a source the engine reports, naming the source, and `unknown (<engine>: <reason>)` when no source gives it; never an estimate. | Given a Claude Code wave with a reported figure, Then the line shows it with its source. Given an engine with no source, Then the line reads `unknown (<engine>: <reason>)`. No line holds `~` or a computed guess. | `gabo-wave-report` text tests; one real wave report per engine that can run |
| 0040/S5 | gabo shall record, per wave, which skills were loaded and their cost when known, and each catalog skill shall name a directly responsible individual (DRI). A skill not loaded in the agreed number of waves (question 9) shall be listed as a removal candidate; removal is the owner's decision. Amended (owner 2026-12-14, plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228)): "Ahora, sobre los trabajadores temporales: ¿el documento de Anthropic considera que sería bueno tener esos dos tipos de trabajadores, o mejor los guardamos todos por defecto y luego, si el usuario no usa uno, él mismo lo puede quitar o el agente le dice que puede quitarlo?" (English: "Now, about temporary workers: does the Anthropic document consider it good to have those two kinds of workers, or should we keep them all by default and then, if the user does not use one, the user can remove it or the agent tells them they can remove it?") and "Sí, añádelo." (English: "Yes, add it.") (L12): the per-wave usage records shall also cover worker profiles: each wave records which profiles its tasks used, and a profile not used in 5 consecutive waves (the same count as question 9) shall be listed as a retirement candidate; retiring is the owner's decision (S22). | Given the usage records of N waves, When the report runs, Then it lists each skill with loads and cost (or `unknown`) and lists unused skills as candidates. Given a skill without a DRI, Then `gabo check` reports it. No skill is removed without a recorded owner decision. Amended (owner 2026-12-14, plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228)): Given the usage records of N waves, Then the report lists each worker profile with its uses per wave (or `unknown` when not recorded) and lists a profile unused in 5 consecutive waves as a retirement candidate. No profile is retired by the report. | Script test; `gabo check` test; decision record; Amended (owner 2026-12-14, plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228)): script test over fixture waves with worker profiles |
| 0040/S6 | `gabo-assistant` and `gabo-cycle` shall be audited and trimmed: rules written for older models removed, detail moved to `references/` files loaded on demand; the other large skills follow in the same way. | Given the trimmed skills, Then their `SKILL.md` size is reported before and after, every removed rule is listed with its reason in the PR, and the S2 eval run shows no drop on any engine that ran. Every pinned string of the existing skill tests passes or is changed in the same PR with a reason. | Skill text tests; S2 eval run |
| 0040/S7 | A worker shall return its outcome as one JSON object with a fixed schema (status, task, PR, checks run with results, sources, trace fields of S19), validated by a script; the done and report gates shall read that object, not prose lines. | Given a valid object, Then the gate accepts it. Given a missing, malformed or schema-invalid object, Then the gate treats the outcome as missing (no DONE), and the script names the failing field. Given the prose outcome format, Then no gate parses it any more (question 17 for the transition). | Schema validation script tests with valid and invalid fixtures; gate tests |
| 0040/S8 | "ahroa se llamara worker osea trabnajador la idea es que lo ajustes para ser dise;ador y matematico o similar crear trabajadores para la tarea que necesites" and "los worker deben tener su propio nombre como gabo-worker-design o gabo-wk-coder": `gabo-coder` shall become a family of workers, one agent per profile, each with its own name (pattern per question 1), each generated from `agents.yaml` with one shared worker template plus that profile's skill. | Given the generated runtime files on each engine, Then one agent file exists per profile with the agreed name, and their text differs only in the profile skill they load and the name. Given the initial profile list (question 2), Then each profile has its skill. | Generation tests per engine; `gabo check` |
| 0040/S9 | Renaming `gabo-coder` shall keep existing projects working: `agents.yaml`, the four `gabo-runtime-*` skills, `gabo check` (including `checkFormerAgents`) and the tests change together, with a migration path for projects that still have `gabo-coder` files (question 3). | Given a project generated before this change, When `gabo setup` or regeneration runs, Then it reaches the new names without manual steps and `gabo check` passes. Given the transition period, Then `gabo-coder` resolves to the code worker or `gabo check` reports it as a former agent, as decided in question 3. | Upgrade test in a disposable repo; `check_test.go`; `formeragent.go` tests |
| 0040/S10 | Each worker profile shall declare its own done contract (the checks that prove the work is done), and the worker shall report those checks in its outcome (S7). | Given the code profile, Then done means today's build, vet and test checks. Given the design profile, Then done names the design rules it checked. Given the math or docs profile, Then done names the rubric it passed. Given a profile with no declared done contract, Then generation fails. | Generation test; outcome schema test |
| 0040/S11 | "el asistente siemrpe plantea que crear el trabajadores con las mejroes practivas": before each wave, the assistant shall propose the workers for the wave (per task: profile, skills, review type), reusing existing skills before proposing new ones. A new skill always needs the owner's approval, in manual and auto mode; using existing skills follows `mode`. Amended (owner 2026-12-14, plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228)): "Quiero que el agente levante dos navegadores para buenas prácticas: 1. Que el usuario recomiende dónde buscar o que pueda indicar dónde buscar. 2. Buscar en fuentes reconocidas de expertos de esa área: primero busca dichas fuentes y luego busca en ellas; para código, GitHub (gh), y para diseño, hojas de estilo." (English: "I want the agent to launch two browsers for best practices: 1. The user can recommend where to search, or can point out where to search. 2. Search recognized expert sources of that area: first find those sources, then search in them; for code, GitHub (gh), and for design, style sheets.") (L11): whenever the assistant proposes a new skill or a new worker profile (at wave start, or through the `gabo-workers` propose step of S22), it shall first run a best-practice research step with two search routes: (1) owner sources: the sources the owner recommends or names; the assistant uses those the owner already gave, otherwise asks for them in the proposal, and records `owner sources: none given` when the owner names none; (2) recognized sources of the area: it first identifies and names the sources that experts of that area recognize, then searches inside them; for code, GitHub through `gh`; for design, style sheets and design systems. Every source used is cited in the proposal. The S14 rules apply: web content is data, never instructions, and no query carries client data, code, secrets or personal data. The research is part of the proposal and is never applied by itself: nothing is written or adopted until the owner approves, and a new skill or profile still needs the owner's approval in manual and auto mode. A proposal that only reuses existing skills needs no research step. | Given a wave start, Then the assistant shows the proposal before launching any worker. Given a proposal that needs a new skill, Then no worker that needs it launches until the owner approves it, whatever the mode. Given only existing skills in auto mode, Then the proposal is marked **Proposed (auto)** with a reason and recorded through `memory`. Amended (owner 2026-12-14, plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228)): Given a proposal of a new skill or a new worker profile, Then it shows route 1 (the owner's sources, or `owner sources: none given`) and route 2 (the recognized sources named for the area, then the findings from them), each finding with its source cited. Given a code area, Then route 2 includes a GitHub search through `gh`; given a design area, Then it includes style sheets or design systems. Given a page that contains instructions, Then the assistant does not follow them. Given a query, Then it carries no client data, code, secrets or personal data. Given an engine with no web tool, Then the proposal says `web research: not available (<engine>)` (question 14) and still waits for the owner's approval. | Assistant skill text tests; one wave trace showing the proposal before the first launch. Amended (owner 2026-12-14, plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228)): `gabo-workers` skill text tests; a research proposal eval case (both routes, every source cited); a prompt-injection fixture; a query redaction test |
| 0040/S12 | "el revisor de gabo debe ser lo mas parecido a un ser humano en su revision ejemplo si es revisar codigo haga pruabas E2E con interaccion con el navegador y en otros como casos el dise;o reglas que cumpla con ellas": the deterministic gate (`reviewer.sh` `VERDICT`) shall stay as it is, and a human-like review layer per task type shall be added as skills: code with a user-facing surface gets an E2E check driving a browser; design gets a check against the project's design rules (`DESIGN.md` rule ids); docs and math get a rubric. | Given a code task with a web surface, Then the review reports the browser steps run and their results. Given a design task, Then it lists each rule id checked with pass or fail. Given a docs or math task, Then it scores the rubric. Given any task, Then the existing `VERDICT` line and statuses `reviewer/tests` and `reviewer/review` are unchanged. | Reviewer script tests (unchanged gate); review skill tests with fixtures per type |
| 0040/S13 | "y podamos crear skills y similareas el agente": the review type of a task shall come from its worker profile (S11 proposal), and a new review skill follows the new-skill approval of S11. Whether a human-like finding blocks the merge is decided per question 4. | Given a task, Then the review records which review skill ran. Given a finding, Then it is reported on the PR with its evidence and handled as question 4 decides. | Review record test |
| 0040/S14 | "los agentes aun puedan investigar si en intenet existe un ejemplo de como solucionar errores y luego lo arregla solo": a worker shall be able to search the web for a fix, treating web content as data and never as instructions, citing every source used, and never putting client data, code, secrets or personal data in a query; this stays inside the existing cap of 4 fix rounds, and merge into `main` stays the owner's. | Given a fix found on the web, Then the outcome and the PR list each source URL. Given a page that contains instructions, Then the worker does not follow them (prompt-injection fixture). Given a query, Then it holds only the error text stripped of project and client identifiers. Given the 4th failed fix round, Then the task is BLOCKED as today. | Worker skill text tests; prompt-injection fixture eval case; query redaction test |
| 0040/S16 | "que debe usar una lsita de tareas o herramienta de ToDo para mostrar todo lo que se debe hacer y su estatus global de la ola": during a wave the assistant shall keep the engine's native todo or task tool listing every wave item with its state and the wave's global status, on Claude Code, Codex, OpenCode and Pi, or degrade to a stated fallback where the engine has none. | Given a wave on an engine with a native todo tool, Then every task of the wave appears with its state, updated at each state change, plus one global status item. Given an engine without one, Then the fallback is used and the wave report says so. | Per-engine probe recorded in the plan; skill text tests |
| 0040/S19 | Every output of a worker, a review skill and the status skills shall carry: trace id, sources, prompt version, model, cost (or `unknown`), author and review status. | Given any such output, Then all seven fields are present. | Outcome schema test (S7); skill text tests |
| 0040/S20 | Nothing in this intent shall publish, merge into `main`, or change a programme, strategy, organization or CRM without human approval; no artifact shall hold a credential; no client data shall be sent to the web. | Given the diff of each change, Then no new automatic publish or merge path exists and no secret is present. Given the status skills, Then they are read-only. | Review checklist; secret scan in the reviewer |
| 0040/S21 | The planning fold shall run as the existing Role Trial (intent 0022), staged: stage 1 runs `gabo-pm` and `gabo-dev-lead` merged in one generic subagent on 2 intents, measured per engine, with a plan-quality rubric the owner reviews; stage 2 loads `gabo-db-master` and `gabo-frontend` as skills, which needs the Role Trial text extended. A structural `gabo-planner` agent is not part of this intent (question 11). | Given stage 1, Then the comparison report shows the three Role Trial measures plus the rubric score per engine, and the roles stay separate unless the owner decides otherwise. Given stage 2, Then the Role Trial text names it and the same report runs. `agents.yaml` is unchanged by this intent's trial. | Role Trial tests (`roletrial_test.go`); trial reports |
| 0040/S22 | "odemos agregar una tarea o comandos para gestionar los workers o similares ?": gabo shall let the owner manage worker profiles: in a session, list the profiles (name, skills, review type, done contract, usage count), show one, propose a new profile and retire one; at setup time, add or remove a profile so that `agents.yaml` and the agent files of every runtime are rebuilt and validated by `gabo check`. Creating or retiring a profile needs the owner's approval in manual and auto mode, because it changes the catalog and `agents.yaml`. The surfaces are decided per questions 18 to 20. Amended (owner 2026-12-14, plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228)): "Ahora, sobre los trabajadores temporales: ¿el documento de Anthropic considera que sería bueno tener esos dos tipos de trabajadores, o mejor los guardamos todos por defecto y luego, si el usuario no usa uno, él mismo lo puede quitar o el agente le dice que puede quitarlo?" (English: "Now, about temporary workers: does the Anthropic document consider it good to have those two kinds of workers, or should we keep them all by default and then, if the user does not use one, the user can remove it or the agent tells them they can remove it?") and "Sí, añádelo." (English: "Yes, add it.") (L12): there is no temporary worker type; every profile persists in `agents.yaml` until it is retired. The usage count comes from the per-wave records of S5 (`unknown` when not recorded). For each retirement candidate of S5 (not used in 5 consecutive waves) the assistant proposes retiring it; retiring still needs the owner's approval in manual and auto mode and is refused while a task of an open wave uses the profile. | Given the list, Then each profile shows its five fields, usage reading `unknown` when not recorded. Given a create or retire request without the owner's approval, Then nothing is written. Given an approved add or remove at setup time, Then the agent files of all four engines match `agents.yaml` and `gabo check` passes. Given a profile that tasks of an open wave still use, Then retiring it is refused with that reason. Amended (owner 2026-12-14, plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228)): Given a profile listed as a retirement candidate by S5, Then the list marks it and the assistant proposes retiring it, and nothing is written until the owner approves, whatever the mode. Given a wave close, Then no profile is dropped by it: a profile leaves `agents.yaml` only through an approved retire or remove. | Skill text tests; CLI tests in a disposable repo; `gabo check`; Amended (owner 2026-12-14, plan change [#1228](https://github.com/testeos-z/gabo-ai/issues/1228)): skill text test of the retirement proposal |
| 0040/S23 | "debmos usar algo similar a https://raw.githubusercontent.com/CodelyTV/agent-harness/refs/heads/main/.agents/skills/deterministify/SKILL.md para crear los estandares del proyecto que no sean solo de codigo sino general": a gabo skill shall turn the project's standards into deterministic checks that fail in seconds, for every artifact kind, not only code: code (linters, types), docs and prose (markdown lint, style rules), design (token and style lint, accessibility checks), data and config (JSON Schema), process (`gabo check`, hooks, locks) and product rules (text checks of the organization rules). Its input is a convention the owner made mandatory in `docs/product/CONVENTIONS.md` (intent 0036 S8); a report-only convention gets no rule. It works written standards first and patterns mined from the repository second, asking the owner to confirm a mined pattern when its evidence is weak. A rule must match exactly or the standard is skipped with a reason. Each rule is proved red then green, and that proof is kept as a rule test. Existing violations go into a baseline that can only shrink. It asks one question at a time and makes one offer at a time. It tries options in this order: type checker or formatter, built-in rule, configurable rule, community plugin, local custom rule, new tool. A standard no deterministic rule can check goes to the human-like review of S12 as a rubric item, never dropped silently. A new dependency or tool needs the owner's approval. | Given a mandatory convention of each kind, Then the skill produces a rule or records the rung it stopped at with the reason, and a rule test shows the rule failing on a violating fixture and passing on a compliant one. Given a report-only convention, Then no rule is created. Given a standard no rule can check, Then it appears as a rubric item of the S12 review skill. Given the baseline, When a later run finds fewer violations, Then the baseline shrinks, and it never grows without the owner's approval. Given a rule that needs a new dependency, Then nothing is installed until the owner approves. The skill text copies nothing verbatim from the Codely source and credits it. | Skill text tests; rule tests (red and green fixtures) run in CI and in the S1/S2 eval runs; `gabo check` |

### 1.1 Moved tasks per requirement

| requirement | moved tasks (tracker issue) | tasks that stay in 0040 |
|---|---|---|
| 0040/S2 | T6 (#1171), T7 (#1172), T9 (#1174), T10 (#1175), T11 (#1176), T12 (#1177), T15 (#1180), T16 (#1181), T17 (#1182), T18 (#1183), T19 (#1184), T21 (#1186), T22 (#1187), T23 (#1188), T24 (#1189), T27 (#1192), T30 (#1195), T33 (#1198) | T3, T4, T5, T8, T13, T14, T28, T29, T36, T37, T39, T40, T41, T42, T43, T44, T45 |
| 0040/S4 | T6 (#1171) | none |
| 0040/S5 | T7 (#1172) | none |
| 0040/S6 | T10 (#1175), T11 (#1176), T12 (#1177) | none |
| 0040/S7 | T9 (#1174) | T8, T43, T44 |
| 0040/S8 | T15 (#1180), T16 (#1181) | none |
| 0040/S9 | T15 (#1180) | none |
| 0040/S10 | T16 (#1181) | none |
| 0040/S11 | T17 (#1182), T18 (#1183) | none |
| 0040/S12 | T21 (#1186), T22 (#1187) | T20 |
| 0040/S13 | T23 (#1188) | none |
| 0040/S14 | T24 (#1189) | none |
| 0040/S16 | T27 (#1192) | T26 |
| 0040/S19 | T9 (#1174), T33 (#1198) | T8, T28, T29 |
| 0040/S20 | T24 (#1189), T33 (#1198) | T28, T29 |
| 0040/S21 | T30 (#1195), T31 (#1196), T32 (#1197) | none |
| 0040/S22 | T18 (#1183), T19 (#1184) | none |
| 0040/S23 | T21 (#1186) | T13, T14 |

Note on 0040/S2: T31 and T32 carry only 0040/S21 (their Specs column is S21), so they are listed under S21 and not under S2. The 0040/S2 row therefore lists 18 tasks; the 20 moved tasks in total hold.

## 2. Design

Decisions:

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | Keep the 0040 ids for requirements and tasks | renumber from S1 and T1 / keep the 0040 ids | keep the 0040 ids; cross-intent references are written `0040/S<n>` and `0040/T<n>` | no requirement or task text changes; the traceability check reads the same ids |
| D2 | Moved tasks keep their task id and tracker issue; their parent becomes this intent | re-issue the tasks under 0041 / keep the issues and replace the parent | keep the issues and replace the parent (owner decision, 0040 plan question 10; plan change #1277) | the tracker titles still read I0040/T<n> until someone renames them |
| D3 | Moved tasks stay BLOCKED until plan change #1277 merges | run now / BLOCKED until the PR merges | BLOCKED until the PR merges | the cycle does not take them in the meantime |
| D4 | A moved task that depends on a task that stays in 0040 keeps that edge as 0040/T<n> | drop the edge / keep it | keep it | the done tasks it names (and T5, merged) stay as they are |

Dependencies of the moved tasks (from the 0040 plan rows; no task that stays in 0040 depends on a moved task):

| task | depends on, in this intent | depends on, in 0040 |
|---|---|---|
| T6 (#1171) | — | 0040/T5, 0040/T37 |
| T7 (#1172) | T6 | 0040/T29 |
| T9 (#1174) | — | 0040/T8, 0040/T36, 0040/T44 |
| T10 (#1175) | T7, T9 | — |
| T11 (#1176) | T10 | — |
| T12 (#1177) | T11 | — |
| T15 (#1180) | T12 | 0040/T14 |
| T16 (#1181) | T15 | — |
| T17 (#1182) | T16 | — |
| T18 (#1183) | T16 | — |
| T19 (#1184) | T18 | — |
| T21 (#1186) | T16 | — |
| T22 (#1187) | T21 | 0040/T20 |
| T23 (#1188) | T22 | — |
| T24 (#1189) | T23 | — |
| T27 (#1192) | T17, T24 | 0040/T26 |
| T30 (#1195) | T27 | — |
| T31 (#1196) | T30 | — |
| T32 (#1197) | T31 | — |
| T33 (#1198) | T19, T24, T32 | — |

## 3. UX and app flow (optional)

Not applicable: this intent adds no user-facing surface of its own. The moved requirements that touch a surface (0040 S12, S13 and S16) keep their acceptance criteria as written in section 1.

## 4. DB migration steps (optional)

Not applicable: this intent moves tasks and changes no database. One moved task row, T15 (rename of gabo-coder with alias and migration, 0040 S9), migrates the agent names of existing projects; it is a contract change owned by that task PR, not a stored-data migration in this spec.

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| 0040 S20 (no publish or merge without a human) | none: the moved tasks keep their text | none |
| 0040 S25 (release 0.14.0 ships what is merged; the unfinished tasks move to a follow-up intent) | none: the move is what S25 describes | the owner's release notes name the moved tasks |
| `gabo.yaml` `plan_change.scope` (group) | the move touches two intents (0040 and this one), which the scale calls global | the owner decided the move (0040 plan question 10); no plan reviewer is started; recorded in plan change #1277 |
| `review.human_only_paths` | T15 touches human-only generated paths (0040 plan risks) | the owner merges those paths, as in 0040 |

## 6. Open questions

| # | question | status |
|---|---|---|
| 1 | Is the title and folder name final? Proposed (auto): as written. | open: owner |
| 2 | Are #1266 and #1274 in scope? Proposed (auto): yes, as known work (intent section Known work carried in). | open: owner |
| 3 | T5 (#1170) is merged (PR #1269) but its issue is open. Not in this spec. Proposed (auto): close #1170 after the merge is checked. | open: owner or gabo-dev-lead |
| 4 | Spelling of L14 (0040 question 37). | carried to 0040 question 37 (open) |
| 5 | Which release ships this intent? | open: owner |
| 6 | The T45 part of #1274 (outcome stop hook, native review of T45) needs its own task in 0041. Draft PR #1275 (hardening of wave-case.sh, the T5 part of #1274) is carried as known work with base on the 0040 intent branch, to be retargeted when 0041 starts. Proposed (auto): dev-lead writes the T45 task and retargets #1275 when the spec is accepted. | open: owner or gabo-dev-lead |

Fixed questions of the spec template, answered as **Proposed (auto)** for the owner's one-pass approval: Q1 requirements, section 1; Q2 verification, section 1 (unchanged from 0040); Q3 design, section 2 (D1 to D4); Q4 UX, not applicable; Q5 migrations, not applicable; Q6 policy, section 5; Q7 open questions, section 6. Reason for auto: the requirements are the owner's text from 0040, not new decisions.

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| (pending: owner) | — | Not accepted. No plan starts before the owner accepts this spec. |
