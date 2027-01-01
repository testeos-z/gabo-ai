# Intent 0048 Test document for each intent

| field | value |
|---|---|
| intent id | 0048-test-document-for-each-intent |
| status | Specified (spec accepted by the owner 2026-12-30) |
| owner | gabo-pm |
| product card | [#1454 Test reviewer](https://github.com/testeos-z/gabo-ai/issues/1454) (shared with intent 0049) |
| date | 2026-12-30 |

## Problem

The owner's statements, verbatim (2026-12-30), are the source of this intent:

| id | statement |
|---|---|
| L1 | "Yo quiero tener ese revisor bien porque sé que es una de las piedras más importantes, una de las partes más importantes de Gabo. ¿Qué está revisando? No tenemos configurado nada y ¿cuál es el objetivo final del revisor de Gabo" (English: "I want to get that reviewer right because I know it is one of the most important stones, one of the most important parts of Gabo. What is it reviewing? We have nothing configured, and what is the final goal of Gabo's reviewer?") |
| L2 | "ajusten a lo que estamos construyendo. Entonces lo que yo quisiera, sinceramente, es que cada ronda hagamos este análisis nuevamente y construyamos un perfil nuevo si hace falta o reutilicemos un script preexistente. ¿Eso es posible? O dime si no es necesario, porque yo veo que tú determinaste esto o creaste una organización, pero yo quisiera que estos tipos de test se evaluaran en cada uno, porque si yo hago otro intent que construya otra cosa, ese tendría que probarlo como si fuera un ser humano. Ahí es donde entra el conflicto. ¿Cómo lo determinas" (English: "adjust to what we are building. So what I would like, honestly, is that each round we do this analysis again and build a new profile if needed, or reuse an existing script. Is that possible? Or tell me if it is not needed, because I see that you decided this or created an organization, but I would like these kinds of test to be evaluated in each one, because if I make another intent that builds something else, it would have to be tested as if by a human being. That is where the conflict comes in. How do you decide it?") |
| L3 | "Dime qué sería mejor, crear un documento separado de qué se debe probar para certificar que el spec funciona o que el spec lo tenga adentro" (English: "Tell me what would be better: a separate document of what must be tested to certify that the spec works, or the spec having it inside") |
| L4 | "Espera, ¿pero ese va a ser un intent nuevo para esa mejora" (English: "Wait, but is that going to be a new intent for that improvement?") |
| L5 | "Mira, yo quiero que este intent es muy importante y yo creo que esa mejora de Gabo sería extraordinaria. Implementa la mejora de Gabo, por favor" (English: "Look, I want, this intent is very important and I think that improvement of Gabo would be extraordinary. Implement the improvement of Gabo, please"; accepts the direction the assistant had proposed, not the spec) |
| L6 | "Ok, ok. Sí, inicia ese intent, por favor" (English: "Ok, ok. Yes, start that intent, please"; answers the eleven-step flow below; it is the agreed direction, not the acceptance of the spec) |

The flow the owner heard before L6:

- **Before code.** 1. The owner accepts the spec. 2. An agent writes the test document; a requirement that cannot be tested goes back to the spec. 3. The plan is written, and the owner approves tests and plan together. 4. Missing scripts are prepared and existing ones are reused.
- **Each pull request.** 5. The reviewer picks the checks from what changed and the document. 6. Fixed checks run first; when one fails, the pull request goes back without a model read. 7. Then the model reads: from the second round with its earlier findings and only the new changes, with a complete read before the merge. 8. A clean pull request merges into the intent branch.
- **Intent close.** 9. An agent uses the real product from start to end, following the document, and leaves evidence. 10. The owner gets a short summary with each requirement and its test, and judges what a script cannot: is it clear, is it comfortable. 11. With his approval it goes to the integration branch.
- A small intent, for example documentation only, has a test document of a few lines and no final run. The memory of earlier rounds (step 7) may be its own intent.

What is wrong or missing today, in product terms. The evidence is one wave of 12 pull requests in a consumer Bun and Turborepo monorepo:

1. **Nobody writes down how a spec is demonstrated.** Each requirement has a short verification cell, but no steps a person would do and no link to the check that proves it.
2. **The reviewer did not fit the project.** No review profile was configured and the checks were only install and test. A type check that nobody had listed found 10 type errors in code already merged after clean reviews.
3. **Nobody uses the finished product before the intent closes.** Product QA always read "not applicable: no product behavior change", because the paths that make it applicable are gabo's own folders.
4. **A requirement with no limit never ends.** In one task about finding secrets, each of 6 review rounds found another missed form. Three tasks reached the 4-round cap.
5. **Re-reads cost as much as reads.** 12 of the 25 code reads were re-reads after a fix, about half of about 28 USD at list price and about 40 minutes of model time. Each one started from the whole diff, without its earlier findings.

## Who is affected

- The owner, in every intent: he cannot see how each requirement was proven.
- Teams that use gabo on something other than gabo itself: the reviewer does not know their product.
- Coders and the reviewer: they spend rounds on requirements that have no limit.

## Desired outcome

- For every new intent the owner can read, in one short document, how each requirement is demonstrated, and approve it with the plan before any code.
- A requirement that cannot be tested is found before the plan.
- The checks of each pull request come from that document and from what changed.
- Before a finished intent reaches the integration branch, somebody has used the real product as a person would, with evidence, and the owner has seen the result.
- A small documentation intent stays light.

## Constraints

- gabo runs the tests the user names and is not centred on being a QA (intent [0046](../0046-incremental-reviewer/intent.md) L4, L8). An agent proposes tests; they count only once the owner approves them.
- A pull request never changes the tests that judge it (0046 S5, S13).
- The model review runs nothing itself (0046 S18).
- A project that already uses gabo keeps working without this document.
- No personal data, credential or real account in a test or its evidence.

## Open questions

| # | question | status |
|---|---|---|
| 1 | A separate document or a section of the spec? (L3) | carried to spec (D1) |
| 2 | Is the reviewer's memory of earlier rounds part of this intent? | carried to spec (section 6, question 10) |
| 3 | Does the owner's approval at close replace the automatic merge of the intent pull request? | carried to spec (section 6, question 8) |

## Links

| kind | reference |
|---|---|
| product card | [#1454](https://github.com/testeos-z/gabo-ai/issues/1454) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) (accepted by the owner 2026-12-30) |
| proof document | [proof](proof.md) (draft) |
| plan | none yet; intent [0049](../0049-independent-product-test-for-each-intent/spec.md) amends the spec first (its task T24) |
| related intent | [0046](../0046-incremental-reviewer/intent.md) (review profiles and scripts), [0027](../0027-coders-follow-gentle-ai-odd-and-rdd/intent.md) (done contract, product QA), [0032](../0032-intent-landing-branches/intent.md) (intent branch and pour), [0040](../0040-profile-workers-human-like-review-and-measured-skills/intent.md) and [0041](../0041-profile-workers-human-like-review-and-measured-skills-follow-up/intent.md) (human-like review), [0047](../0047-one-agent-list-for-every-engine/intent.md) (profile proposal at setup), [0030](../0030-agent-evals-when-skills-change/intent.md) (agent evals) |
