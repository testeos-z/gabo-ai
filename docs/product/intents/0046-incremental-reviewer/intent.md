# Intent 0046 Incremental reviewer

| field | value |
|---|---|
| intent id | 0046-incremental-reviewer |
| status | Specified (spec accepted by the owner 2026-12-21) |
| owner | gabo-pm |
| product card | [#1454 Test reviewer](https://github.com/testeos-z/gabo-ai/issues/1454) (new card, the owner's choice 2026-12-21) |
| intent issue | [#1453](https://github.com/testeos-z/gabo-ai/issues/1453); source issue [#1452](https://github.com/testeos-z/gabo-ai/issues/1452) |
| date | 2026-12-21 |

## Problem

The owner's statements, verbatim (2026-12-21), are the source of this intent:

| id | statement |
|---|---|
| L1 | "tenemos un nuevo issue con una posible mejorar  de un revisor incremental \n\n1. revisalo\n\n2. prepara un intent.\n\n3. copmo yo lo veo es que el cli de tools para ajustar el revisor de manera comoda y permita que el agente en ese comento de de script custom o similares que el revisor invoqu tambien.\n\ndame una propuesta" (line breaks of the original written as `\n`; English: "we have a new issue with a possible improvement, an incremental reviewer. 1. review it. 2. prepare an intent. 3. as I see it, the CLI should have tools to adjust the reviewer comfortably, and let the agent at that moment add custom scripts or similar that the reviewer also invokes. give me a proposal") |
| L2 | "si" (English: "yes"; answers the assistant's numbered table of six open points with a recommendation each, and its closing question whether to apply the recommendations and write this intent) |
| L3 | "perfecto ademas de esto no sera siemrep el mismo scritp de test puede ser una de base que se use de partida" (English: "perfect; besides this, it will not always be the same test script; it can be a base one used as a starting point"; "perfecto" accepts the spec's section 6 recommendations, 2026-12-21) |
| L4 | "debemos hacer incapie que el tester de gabo tiene como opjetivo ser el test que el usuario le indiqeu" (English: "we must emphasize that gabo's tester aims to be the test the user tells it"; 2026-12-21) |
| L5 | "una nueva que se llame test revisoor" (English: "a new one called test reviewer"; answers which product card holds this change; 2026-12-21) |
| L6 | "si llamame dimas y prepara el plan" (English: "yes, call me Dimas and prepare the plan"; "si" approves the recommended base scripts of spec question 16; 2026-12-21) |
| L7 | "el intent actual intenta crear el revisor prograsivo, la idea era que gabo funcione como un QA final para eso necesitar 3 cosas asi lo veo. 1. crear o gestionar un entorno de test identico o lo mas parecido a produccicon. 2. crear script por cada test y que los test sen determinista lo mas posible. 3. crear un agente redactor de test peude estar en el mismo script de revision. asi podra crear entornos de prueba y crear script de trabajo por tipo de prueba,ejemplo se precento un caso donde solo debia revisar archivos .md de un nuevo intent, spec y plan. era una revision simple y trrato de levantar un contendor de postgresql para ejeuctar test contra db, levanto un servidor para probar la api y tambien check de tipos y logica. cosa que es sobrwe diemcnionada el test debe ser coerente." (English: the current intent builds the progressive reviewer; the idea was that gabo works as a final QA, which needs 3 things: 1. create or manage a test environment identical or as close as possible to production; 2. a script per test, as deterministic as possible; 3. a test-writer agent, possibly inside the review script. Example: a case where it only had to review the .md files of a new intent, spec and plan, a simple review, and it tried to start a PostgreSQL container to run tests against a DB, started a server to test the API and ran type and logic checks, which is over-dimensioned: the test must be coherent; 2026-12-21) |
| L8 | "en teoria podria crear un Perfil QA y decirle a gabo como trabjar verdad, mejor no lo centremos en ser un QA esto para mantenert su flexibilidad" (English: "in theory I could create a QA profile and tell gabo how to work, right; better not to centre it on being a QA, to keep its flexibility"; 2026-12-21; decision: gabo is not centred on being a QA, a QA is a review profile and, if wanted, a worker profile the user configures; spec D9) |
| L9 | "si a;adelo y dime si quendadn dudas con sus recomendaciones" (English: "yes, add it and tell me if any doubts remain with its recommendations"; approves the assistant's proposal to add S18, the model review runs nothing outside the review plan; 2026-12-21) |
| L10 | "si" (English: "yes"; answers the assistant's closing question "¿Aplico las recomendaciones de 17 y 18, o cambias alguna?"; accepts the recommended answers of spec questions 17 and 18; 2026-12-21) |
| L11 | "si a;adelo" (English: "yes, add it"; answers the assistant's question "¿añadimos la parte en Go de S13 como T11 (A) o la dejamos como seguimiento (B)?", choosing A: plan task T11 covers the Go side of S13, `gabo check` and `gabo init` treating `.gabo/review/` as human-only; 2026-12-21) |

The assistant's recommendations the owner accepted with L2:

1. The review plan is computed in Go by `gabo review plan`; the reviewer scripts only consume it.
2. Custom checks the agent adds take effect only after a human merges them (`.gabo/review/` joins `review.human_only_paths`).
3. A profile that needs the whole fallback list says `full: true`, not `checks: full`.
4. A docs-only PR still waits for the GitHub merge result.
5. Keeping pinned container images in the cache prune is a separate issue, not this intent.
6. This intent is written locally first; the intent issue is opened once the owner confirms (confirmed 2026-12-21: [#1453](https://github.com/testeos-z/gabo-ai/issues/1453)).

What is wrong or missing today, in product terms:

1. **Every PR pays the full check list.** The reviewer runs every `review.checks` entry whatever the PR touches. In a consumer Bun + Turbo monorepo, six PRs that changed only Markdown under `docs/` each started a throwaway Postgres container and ran the whole test suite and six smoke suites, and took between 6 and 23 minutes (evidence in [#1452](https://github.com/testeos-z/gabo-ai/issues/1452)).
2. **A slow queue costs merges.** Each merge moves the integration branch, so later PRs had no GitHub merge result yet, carried `reviewer/review: ERROR` and needed a human merge (#1452).
3. **The model review uses one lens.** A docs PR, a design PR and a migration PR get the same review instructions, although the catalog has `gabo-review-rubric`, `gabo-review-design` and `gabo-review-e2e`.
4. **No comfortable way to tune the reviewer.** Changing what the reviewer runs means editing `gabo.yaml` by hand with no preview of what a given PR would run.
5. **No home for project checks.** A project that wants its own check (links, immutable migrations) has no convention for the script, nor a rule for when the reviewer may trust it.

## Who is affected

- Teams adopting gabo with expensive suites (monorepos, database-backed tests): every PR waits for checks a change cannot fail.
- The owner: slow review queues turn automatic merges into human merges.
- The reviewer and the agents of a wave: they cannot see or adjust which checks a PR needs.

## Desired outcome

- The reviewer's tester runs the tests the user tells it, and only those: every check, profile and check script comes from the user's own configuration; gabo supplies the mechanism and base scripts as starting points, never its own choice of what to test (L4).
- For each PR head the reviewer builds a review plan from the changed paths against the merge base: matched profiles, checks run, checks skipped with the reason, and the review lenses. The plan appears in every verdict comment; no check is skipped silently.
- A PR that touches only documentation runs only its profile's checks and the model review, in minutes rather than tens of minutes.
- The plan fails closed: a changed path that matches no profile, or a profile with `full: true`, adds the whole `review.checks` list.
- The owner and the agents tune the reviewer through `gabo review` subcommands (preview a plan, list, inspect, add, edit and remove profiles, explain which profile covers a path), and `gabo check` validates `review.profiles` offline.
- A project keeps its own check scripts under `.gabo/review/checks/` and references them from a profile; an agent may propose a new script during a wave, and it counts only after a human merges it.
- A project without `review.profiles` behaves exactly as today.

## Constraints

- The policy (`gabo.yaml`, `REVIEW.md`, `AGENTS.md`, `docs/product/`) and every script a check invokes are read from the integration branch at the merge-base commit, never from the PR head, so a PR cannot widen its own profile, skip its own checks or rewrite a check script to pass.
- A PR that edits `review.profiles` or `.gabo/review/` is judged by the integration-branch policy, gets the full fallback list and needs a human merge (`review.human_only_paths`).
- The model review always runs; only its lens changes. It runs, starts and installs nothing outside the review plan (spec S18); gabo is not centred on being a QA (L8).
- Checks keep running as argv in a credential-free copy of the merged tree, with no shell.
- Skipping checks weakens a guard (high-risk item 2), and `review.profiles` is a configuration format the reviewer scripts consume (high-risk item 3): each such change is a separate reviewable commit with tests.
- gabo maps paths to profiles only; computing affected packages is left to each profile's commands.
- Test-first for behavior changes; generated artifacts in English.
- Main merge, tags and secrets stay with the owner. Never write or accept section 7 of a spec on the owner's behalf.

## Open questions

| # | question | status |
|---|---|---|
| 1 | Which product card holds this change? | answered by the owner 2026-12-21 (L5): a new card, [#1454 Test reviewer](https://github.com/testeos-z/gabo-ai/issues/1454) |
| 2 | Glob syntax and `exclude` semantics (per profile or global), and how renamed and deleted paths match profiles | open, for the spec |
| 3 | Where the reviewer scripts live today and how they adopt `gabo review plan --json` (the hand-installed user-level `gabo-reviewer` skill and its catalog copies were not read for this intent) | open, for the spec |
| 4 | The set of rubric ids and the review skill each one selects | open, for the spec |

## Links

| kind | reference |
|---|---|
| source issue | [#1452 Incremental reviewer: review plan built from the PR diff (review.profiles)](https://github.com/testeos-z/gabo-ai/issues/1452) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) (accepted by the owner 2026-12-21) |
| plan | [plan](plan.md) (approved by the owner 2026-12-21; tasks #1455-#1464) |
| related intent | 0028 (deterministic hooks as locks), 0040 (human-like review), 0025 (wave record and reviewer follow-ups) |
