# Spec 0040 Profile workers, human-like review and measured skills

| field | value |
|---|---|
| intent | [0040-profile-workers-human-like-review-and-measured-skills](intent.md) |
| status | Accepted |
| owner | gabo-pm |
| contributors | — (no product screen and no stored data: sections 3 and 4 are not applicable) |
| date | 2026-12-11 |

`gabo.yaml` mode is `auto`, but the owner was present and asked that nothing be applied automatically. Every open question was decided by the owner on 2026-12-11 (section 6, resolver: owner, mode: manual); no item is **Proposed (auto)**. Owner statements are quoted verbatim from the intent (L1 to L7).

Evidence labels: **owner statement** (L1 to L7), **repository evidence** (`origin/dev`, 2026-12-11), **public evidence** (the article cited in L1), **recommendation** (assistant or gabo-pm, not decided).

## 1. Requirements

Delivery order is the order of the parts: Part A first (measurement), then one change at a time (S2).

### Part A. Measure first (R3, R5, R7, R4)

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | Before any other requirement of this intent merges, gabo shall have one end-to-end task-completion eval set, each case run more than once, measured per engine (Claude Code, Codex, OpenCode, Pi), plus a small eval shipped with each skill this intent changes, built on the eval runner of intent 0030. | Given the eval set, When `eval-run.sh run` runs it on an engine, Then the report gives the pass rate per case and per engine, each case with at least the agreed number of runs (question 6), and an engine that cannot run reads `not run: <reason>`. Given the first complete run, Then it is offered to the owner as the baseline file; it is a baseline only once the owner accepts it. | Eval runner tests (`scripts/tests/`); one recorded run report per engine (`gabo/eval/<head sha>/<run id>`) |
| S2 | Each later requirement of this intent shall land as its own change, with an eval run before and after it against the accepted baseline, and shall not be kept when its pass rate falls below `eval.pass_threshold` or below the baseline on any engine that ran. | Given a change of Parts B to F, When its PR is reviewed, Then the PR names the baseline and carries the after-run report per engine (or `eval: not run: <reason>`). Given a drop, Then the existing intent 0030 notice holds the automatic merge. | PR body check; eval run reports |
| S3 | When a wave closes, its recorded timestamps (`wave-record.sh` stamps) and outcome shall be turned into a replayable eval case (starting commit, intent, tasks, expected outcome), added to the eval set only with the owner's approval. | Given a closed wave, When the replay case is generated, Then it replays offline from the recorded start commit and its expected outcome is the wave's merged result. Given no owner approval, Then the case is not added. Given a wave of a client project, Then no case leaves that project's repository (question 16). | Script test on a recorded wave fixture |
| S4 | The wave report `Measures` shall report the real cost of the wave per engine (tokens and money) from a source the engine reports, naming the source, and `unknown (<engine>: <reason>)` when no source gives it; never an estimate. | Given a Claude Code wave with a reported figure, Then the line shows it with its source. Given an engine with no source, Then the line reads `unknown (<engine>: <reason>)`. No line holds `~` or a computed guess. | `gabo-wave-report` text tests; one real wave report per engine that can run |
| S5 | gabo shall record, per wave, which skills were loaded and their cost when known, and each catalog skill shall name a directly responsible individual (DRI). A skill not loaded in the agreed number of waves (question 9) shall be listed as a removal candidate; removal is the owner's decision. | Given the usage records of N waves, When the report runs, Then it lists each skill with loads and cost (or `unknown`) and lists unused skills as candidates. Given a skill without a DRI, Then `gabo check` reports it. No skill is removed without a recorded owner decision. | Script test; `gabo check` test; decision record |

### Part B. Smaller skills, mechanical rules in tools (R1, R2, L7)

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S6 | `gabo-assistant` and `gabo-cycle` shall be audited and trimmed: rules written for older models removed, detail moved to `references/` files loaded on demand; the other large skills follow in the same way. | Given the trimmed skills, Then their `SKILL.md` size is reported before and after, every removed rule is listed with its reason in the PR, and the S2 eval run shows no drop on any engine that ran. Every pinned string of the existing skill tests passes or is changed in the same PR with a reason. | Skill text tests; S2 eval run |
| S7 | A worker shall return its outcome as one JSON object with a fixed schema (status, task, PR, checks run with results, sources, trace fields of S19), validated by a script; the done and report gates shall read that object, not prose lines. | Given a valid object, Then the gate accepts it. Given a missing, malformed or schema-invalid object, Then the gate treats the outcome as missing (no DONE), and the script names the failing field. Given the prose outcome format, Then no gate parses it any more (question 17 for the transition). | Schema validation script tests with valid and invalid fixtures; gate tests |
| S23 | "debmos usar algo similar a https://raw.githubusercontent.com/CodelyTV/agent-harness/refs/heads/main/.agents/skills/deterministify/SKILL.md para crear los estandares del proyecto que no sean solo de codigo sino general": a gabo skill shall turn the project's standards into deterministic checks that fail in seconds, for every artifact kind, not only code: code (linters, types), docs and prose (markdown lint, style rules), design (token and style lint, accessibility checks), data and config (JSON Schema), process (`gabo check`, hooks, locks) and product rules (text checks of the organization rules). Its input is a convention the owner made mandatory in `docs/product/CONVENTIONS.md` (intent 0036 S8); a report-only convention gets no rule. It works written standards first and patterns mined from the repository second, asking the owner to confirm a mined pattern when its evidence is weak. A rule must match exactly or the standard is skipped with a reason. Each rule is proved red then green, and that proof is kept as a rule test. Existing violations go into a baseline that can only shrink. It asks one question at a time and makes one offer at a time. It tries options in this order: type checker or formatter, built-in rule, configurable rule, community plugin, local custom rule, new tool. A standard no deterministic rule can check goes to the human-like review of S12 as a rubric item, never dropped silently. A new dependency or tool needs the owner's approval. | Given a mandatory convention of each kind, Then the skill produces a rule or records the rung it stopped at with the reason, and a rule test shows the rule failing on a violating fixture and passing on a compliant one. Given a report-only convention, Then no rule is created. Given a standard no rule can check, Then it appears as a rubric item of the S12 review skill. Given the baseline, When a later run finds fewer violations, Then the baseline shrinks, and it never grows without the owner's approval. Given a rule that needs a new dependency, Then nothing is installed until the owner approves. The skill text copies nothing verbatim from the Codely source and credits it. | Skill text tests; rule tests (red and green fixtures) run in CI and in the S1/S2 eval runs; `gabo check` |

### Part C. Profile workers (L2.1, L3, L5.1, L6)

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S8 | "ahroa se llamara worker osea trabnajador la idea es que lo ajustes para ser dise;ador y matematico o similar crear trabajadores para la tarea que necesites" and "los worker deben tener su propio nombre como gabo-worker-design o gabo-wk-coder": `gabo-coder` shall become a family of workers, one agent per profile, each with its own name (pattern per question 1), each generated from `agents.yaml` with one shared worker template plus that profile's skill. | Given the generated runtime files on each engine, Then one agent file exists per profile with the agreed name, and their text differs only in the profile skill they load and the name. Given the initial profile list (question 2), Then each profile has its skill. | Generation tests per engine; `gabo check` |
| S9 | Renaming `gabo-coder` shall keep existing projects working: `agents.yaml`, the four `gabo-runtime-*` skills, `gabo check` (including `checkFormerAgents`) and the tests change together, with a migration path for projects that still have `gabo-coder` files (question 3). | Given a project generated before this change, When `gabo setup` or regeneration runs, Then it reaches the new names without manual steps and `gabo check` passes. Given the transition period, Then `gabo-coder` resolves to the code worker or `gabo check` reports it as a former agent, as decided in question 3. | Upgrade test in a disposable repo; `check_test.go`; `formeragent.go` tests |
| S10 | Each worker profile shall declare its own done contract (the checks that prove the work is done), and the worker shall report those checks in its outcome (S7). | Given the code profile, Then done means today's build, vet and test checks. Given the design profile, Then done names the design rules it checked. Given the math or docs profile, Then done names the rubric it passed. Given a profile with no declared done contract, Then generation fails. | Generation test; outcome schema test |
| S11 | "el asistente siemrpe plantea que crear el trabajadores con las mejroes practivas": before each wave, the assistant shall propose the workers for the wave (per task: profile, skills, review type), reusing existing skills before proposing new ones. A new skill always needs the owner's approval, in manual and auto mode; using existing skills follows `mode`. | Given a wave start, Then the assistant shows the proposal before launching any worker. Given a proposal that needs a new skill, Then no worker that needs it launches until the owner approves it, whatever the mode. Given only existing skills in auto mode, Then the proposal is marked **Proposed (auto)** with a reason and recorded through `memory`. | Assistant skill text tests; one wave trace showing the proposal before the first launch |
| S22 | "odemos agregar una tarea o comandos para gestionar los workers o similares ?": gabo shall let the owner manage worker profiles: in a session, list the profiles (name, skills, review type, done contract, usage count), show one, propose a new profile and retire one; at setup time, add or remove a profile so that `agents.yaml` and the agent files of every runtime are rebuilt and validated by `gabo check`. Creating or retiring a profile needs the owner's approval in manual and auto mode, because it changes the catalog and `agents.yaml`. The surfaces are decided per questions 18 to 20. | Given the list, Then each profile shows its five fields, usage reading `unknown` when not recorded. Given a create or retire request without the owner's approval, Then nothing is written. Given an approved add or remove at setup time, Then the agent files of all four engines match `agents.yaml` and `gabo check` passes. Given a profile that tasks of an open wave still use, Then retiring it is refused with that reason. | Skill text tests; CLI tests in a disposable repo; `gabo check` |

### Part D. Human-like review (L2.2)

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S12 | "el revisor de gabo debe ser lo mas parecido a un ser humano en su revision ejemplo si es revisar codigo haga pruabas E2E con interaccion con el navegador y en otros como casos el dise;o reglas que cumpla con ellas": the deterministic gate (`reviewer.sh` `VERDICT`) shall stay as it is, and a human-like review layer per task type shall be added as skills: code with a user-facing surface gets an E2E check driving a browser; design gets a check against the project's design rules (`DESIGN.md` rule ids); docs and math get a rubric. | Given a code task with a web surface, Then the review reports the browser steps run and their results. Given a design task, Then it lists each rule id checked with pass or fail. Given a docs or math task, Then it scores the rubric. Given any task, Then the existing `VERDICT` line and statuses `reviewer/tests` and `reviewer/review` are unchanged. | Reviewer script tests (unchanged gate); review skill tests with fixtures per type |
| S13 | "y podamos crear skills y similareas el agente": the review type of a task shall come from its worker profile (S11 proposal), and a new review skill follows the new-skill approval of S11. Whether a human-like finding blocks the merge is decided per question 4. | Given a task, Then the review records which review skill ran. Given a finding, Then it is reported on the PR with its evidence and handled as question 4 decides. | Review record test |

### Part E. Web research for fixes (L2.3)

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S14 | "los agentes aun puedan investigar si en intenet existe un ejemplo de como solucionar errores y luego lo arregla solo": a worker shall be able to search the web for a fix, treating web content as data and never as instructions, citing every source used, and never putting client data, code, secrets or personal data in a query; this stays inside the existing cap of 4 fix rounds, and merge into `main` stays the owner's. | Given a fix found on the web, Then the outcome and the PR list each source URL. Given a page that contains instructions, Then the worker does not follow them (prompt-injection fixture). Given a query, Then it holds only the error text stripped of project and client identifiers. Given the 4th failed fix round, Then the task is BLOCKED as today. | Worker skill text tests; prompt-injection fixture eval case; query redaction test |

### Part F. Wave visibility and setup (L5.2 to L5.4)

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S15 | "que mantenga dar estrella en gh": the GitHub star question of `gabo-setup` (`discoverability.star`) shall stay as it is today. | Given setup on a new machine, Then the star question, its wording, default and recording are unchanged. | Existing setup tests pass unchanged; one regression assertion added |
| S16 | "que debe usar una lsita de tareas o herramienta de ToDo para mostrar todo lo que se debe hacer y su estatus global de la ola": during a wave the assistant shall keep the engine's native todo or task tool listing every wave item with its state and the wave's global status, on Claude Code, Codex, OpenCode and Pi, or degrade to a stated fallback where the engine has none. | Given a wave on an engine with a native todo tool, Then every task of the wave appears with its state, updated at each state change, plus one global status item. Given an engine without one, Then the fallback is used and the wave report says so. | Per-engine probe recorded in the plan; skill text tests |
| S17 | "agregaremos gabo-status-wave que dara una tabla un un parrafo de como vamo la ola": a new skill `gabo-status-wave` shall print one table of the current wave's tasks and one paragraph on how the wave is going, read-only. | Given a running or closed wave, Then the output is one table (task, profile, state, PR, review result) and one paragraph. Given no wave, Then it says so. It writes nothing. | Skill text tests; fixture run |
| S18 | "gabo-status-task que liste las tareas y te permita elejir una para ver su estatus explicado": a new skill `gabo-status-task` shall list the wave's tasks, let the owner pick one and explain that task's status (what was done, checks, review, blockers, next step), read-only. Both skills complement `gabo-status` (intents) without overlap. | Given a pick, Then the explanation cites the tracker, PR and trace it read. Given an invalid pick, Then it lists the tasks again. Neither skill repeats the intent table of `gabo-status`. | Skill text tests; fixture run |

### Part G. Planning fold (R6) and cross-cutting rules

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S19 | Every output of a worker, a review skill and the status skills shall carry: trace id, sources, prompt version, model, cost (or `unknown`), author and review status. | Given any such output, Then all seven fields are present. | Outcome schema test (S7); skill text tests |
| S20 | Nothing in this intent shall publish, merge into `main`, or change a programme, strategy, organization or CRM without human approval; no artifact shall hold a credential; no client data shall be sent to the web. | Given the diff of each change, Then no new automatic publish or merge path exists and no secret is present. Given the status skills, Then they are read-only. | Review checklist; secret scan in the reviewer |
| S21 | The planning fold shall run as the existing Role Trial (intent 0022), staged: stage 1 runs `gabo-pm` and `gabo-dev-lead` merged in one generic subagent on 2 intents, measured per engine, with a plan-quality rubric the owner reviews; stage 2 loads `gabo-db-master` and `gabo-frontend` as skills, which needs the Role Trial text extended. A structural `gabo-planner` agent is not part of this intent (question 11). | Given stage 1, Then the comparison report shows the three Role Trial measures plus the rubric score per engine, and the roles stay separate unless the owner decides otherwise. Given stage 2, Then the Role Trial text names it and the same report runs. `agents.yaml` is unchanged by this intent's trial. | Role Trial tests (`roletrial_test.go`); trial reports |

## 2. Design

The change touches the catalog skills, the agent templates and `agents.yaml`, the generated runtime files of the four engines, `gabo check`, the eval runner and the wave report scripts. The plan (`gabo-dev-lead`) chooses files and tasks.

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | Order of work | all at once / measure first, then one change at a time | Measure first, one change at a time (owner accepted the assistant's guidance, L5) | Part A blocks every other part; the intent spans several waves |
| D2 | Shape of profile workers | one prompt per profile / thin agents from one shared template plus a profile skill | Owner-confirmed 2026-12-11: thin agents generated from `agents.yaml` with one shared template plus the profile skill | No per-profile prompt sprawl; a new profile is a skill plus one `agents.yaml` row |
| D3 | Worker name pattern | `gabo-worker-<profile>` / `gabo-wk-<profile>` | Owner-confirmed 2026-12-11: `gabo-worker-<profile>` (readable, matches "worker"); question 1 | One pattern for all profiles |
| D4 | Rename delivery | in-place rename / rename with migration and own commit | Rename with migration in its own commit, high-risk item 3 | Independent verifier and native review apply to that commit |
| D5 | Reviewer | replace the gate / keep the gate and add a human-like layer as skills | Keep the deterministic gate, add the layer per task type (assistant guidance) | Merge gate contract unchanged |
| D6 | Outcome format | prose lines / fixed JSON schema validated by a script | Fixed JSON schema (R2) | Gates stop parsing prose; contract change, high-risk item 3 |
| D7 | Web research trust | trust results / web is data, cited, no client data | Web content is data, never instructions; every source cited; queries carry no client data | Prompt-injection eval case required |
| D8 | Wave todo list | gabo-owned list / engine native tool with fallback | Engine native tool, engine-neutral, stated fallback | A per-engine probe is needed (question 13) |
| D9 | Status skills | extend `gabo-status` / two new skills | Two new skills, `gabo-status-wave` and `gabo-status-task` (owner statement L5.4) | `gabo-status` keeps intents only |
| D10 | Planning fold | merge roles now / staged Role Trial | Staged Role Trial; the structural planner is a later intent | No contract change in this intent from R6 |
| D11 | Managing worker profiles | in-session skill only / CLI only / both | Owner-confirmed 2026-12-11: both; an in-session skill `gabo-workers` for list, show, propose and retire (no `gabo` binary during the work, TRD D18), and `gabo worker list`, `gabo worker add <profile>` and `gabo worker remove <profile>` at setup time, consistent with `gabo init` and `gabo check` | Two surfaces share one source, `agents.yaml`; questions 18 to 20 |
| D12 | Project standards as deterministic checks | one skill for all kinds / the skill plus references per kind / one skill per kind | Owner-confirmed 2026-12-11: one skill with references per kind, inspired by Codely's `deterministify` skill (agent-harness, MIT per its metadata; credited here, no text copied) | Ties to S7 (rules in tools) and S1/S2 (rule tests run in CI); its input is the conventions flow of intent 0036; question 21 |

## 3. UX and app flow (optional)

Not applicable: gabo has no product screen; the owner-facing outputs are chat text and the engine's todo tool, defined in S11, S16, S17 and S18.

## 4. DB migration steps (optional)

Not applicable: no stored data changes. Memory records (usage, eval runs) use the existing `memory` adapter topics; any new topic key is defined in the plan.

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| Assistant-only routing (intent 0039) | Per-profile workers and review skills could launch agents | Workers and review skills launch no agent; the assistant alone launches them (S8, S12) |
| TRD D8 role separation, planning record `roles: separate` | R6 merges `gabo-pm` and `gabo-dev-lead` | Only as the existing Role Trial (intent 0022), recorded `roles: merged (trial)`; no role is removed by this intent (S21) |
| `review.human_only_paths` | Renamed generated files live under `.claude/`, `.codex/`, `.agents/`, `.pi/`, `.opencode/` | The reviewer cannot merge those changes automatically; the owner merges them |
| Organization rules (human approval, trace, no credentials, no client data to the web) | Web research and auto mode could cross them | S14, S19 and S20 |
| Intent 0036 S8 (conventions are report-only until the owner makes them mandatory) | S23 creates enforcing rules | Only mandatory conventions get a rule; report-only ones stay report-only |
| Third-party text (Codely `deterministify`, MIT per its metadata) | Reusing the approach | Our own text; the source is credited in D12; nothing copied verbatim |
| Intent 0030 S3 eval rule | Every change here touches `gabo-*` skills | S1 and S2 make the eval run part of each change |

## 6. Open questions

The owner accepted every recommended answer on 2026-12-11 ("asi acepto"); question 15 was already answered by L4.

| # | question | status |
|---|---|---|
| 1 | Worker name pattern: `gabo-worker-<profile>` or `gabo-wk-<profile>`? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): `gabo-worker-<profile>` |
| 2 | Initial worker profiles? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): `coder`, `design`, `math`, `docs`; more only through S11 with the owner's approval |
| 3 | How long does `gabo-coder` keep working after the rename? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): one minor release as an alias of the code worker with a `gabo check` warning, then a former agent |
| 4 | Does a human-like review finding block the merge? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): block only when the finding fails an acceptance criterion of the spec (counts as a fix round); other findings are advisory on the PR |
| 5 | Which browser driver runs the E2E review? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): decided in the plan by one probe; Orca browser and zen are options; it must run without the owner's logged-in sessions |
| 6 | How many runs per eval case, and which engines are required? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): 3 runs per case; all four engines where installed, otherwise `not run: <reason>` |
| 7 | Size target for trimmed skills? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): no fixed number; the gate is no eval drop, with before and after sizes reported |
| 8 | Cost source per engine? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): only engine-reported figures; otherwise `unknown (<engine>: <reason>)`, never estimates |
| 9 | When is a skill a removal candidate? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): not loaded in 5 consecutive waves; the owner decides each removal |
| 10 | Who is the default DRI of each skill? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): the owner's alias until reassigned |
| 11 | Which R6 stages belong to this intent? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): stages 1 and 2 here; the structural `gabo-planner` agent is a separate intent after 3 to 5 waves and the owner's decision |
| 12 | Which product card holds this change, since #171 is closed? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): keep #171 as intents 0038 and 0039 did, unless the owner names another card |
| 13 | Pi's native todo tool and the fallback | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): probe each engine in the plan; fallback is a checklist printed by the assistant at each state change |
| 14 | Which engines get the web tool for workers? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): every engine that has one; elsewhere `web research: not available (<engine>)` |
| 15 | One intent or several? | answered by the owner: "sera un intent completo" (L4). The plan orders the parts and may run them as several waves |
| 16 | Can a wave of a client project become a shared eval case? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): no; replay cases come only from gabo-ai's own waves, client waves stay in their repository |
| 17 | Transition from prose outcomes to JSON | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): JSON only, introduced in the same release as the worker rename, with no prose fallback |
| 18 | In-session skill for managing worker profiles? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): `gabo-workers`, run in the main session: list (name, skills, review type, done contract, usage count), show one, propose a new profile, retire one; create and retire need the owner's approval |
| 19 | Setup-time CLI for worker profiles? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): `gabo worker list`, `gabo worker add <profile>` and `gabo worker remove <profile>`, editing `agents.yaml` and rebuilding the agent files of every runtime, validated by `gabo check`; adding commands is a new CLI surface, not a change of an existing one |
| 20 | Should the same management cover reviewer types (review skills per task type)? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): same pattern later, after S12 lands; not in scope of this intent |
| 21 | One skill for every artifact kind, or the skill plus per-kind references? | answered 2026-12-11 (resolver: owner, mode: manual, recommended answer accepted with "asi acepto"): one skill with references per kind (code, docs and prose, design, data and config, process, product rules), loaded on demand |

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| Dimas (owner) | 2026-12-11 | S1 to S23 accepted with the recommended answers to open questions 1 to 21 (question 15 already answered by L4), recorded in section 6 and in D3, D11 and D12. Asked by the assistant "¿Acepto las respuestas recomendadas a las 21 preguntas, o prefieres revisarlas una a una?" right after "La spec sigue esperando que la aceptes"; owner's literal reply (Spanish): "asi acepto". Resolver: owner, mode: manual. Recorded by gabo-pm at the owner's instruction, relayed by the assistant; memory topics gabo/decision/none/I0040/q01 to q21 and gabo/decision/none/I0040/spec-accepted. |
