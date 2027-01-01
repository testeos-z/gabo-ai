# Intent 0049 Independent product test for each intent

| field | value |
|---|---|
| intent id | 0049-independent-product-test-for-each-intent |
| status | Specified (spec accepted by the owner 2026-12-31) |
| owner | gabo-pm |
| product card | [#1454 Test reviewer](https://github.com/testeos-z/gabo-ai/issues/1454) (as intent 0048; taken by the assistant when the owner ordered the wave, 2026-12-31, and told to him) |
| date | 2026-12-31 |

## Problem

The owner's statements, verbatim (2026-12-31), are the source of this intent. L5 is the latest and sets the scope: L1 and L2 are read under it.

| id | statement |
|---|---|
| L1 | "No, o sea, me parece ... Me parece que es mejor que se le cree una prueba, que la cree alguien que no haya escrito el código, un agente que no haya escrito el código, por el simple hecho de... No tiene sentido que si no hay una revisión para ese cambio específico, ejecutes todo, ¿sabes? Porque no es una prueba para eso, es una prueba general. No tiene sentido" (English: "No, I mean, I think ... I think it is better that a test is created for it, created by someone who did not write the code, an agent that did not write the code, for the simple fact of... It makes no sense that, if there is no review for that specific change, you run everything, you know? Because it is not a test for that, it is a general test. It makes no sense") |
| L2 | "Sí, me parece." (English: "Yes, that seems right to me."; answers the assistant's question whether, when he is absent, a third agent may approve a new test that only demonstrates an already accepted requirement, which he then sees at close; a test that changes the meaning of the requirement waits for him) |
| L3 | "Convertiremos esto en un intent . Así que prepáralo" (English: "We will turn this into an intent. So prepare it") |
| L4 | "olvida codex redacta el intent" (English: "forget Codex, write the intent"; the intent was first going to be prepared by Codex) |
| L5 | "Ah , espera, espera , hay una decisión que afecta el costo. Los programadores ya escriben pruebas de su propio código, esas pruebas cuestan como pruebas del cambio, no entiendo. O sea, sí, recuerda que el proceso de coding, sí, por lo menos aquí en Gentleman tiene su propia parte de TDD, eso no nos importa. Lo que ya hemos pegado revisa más allá del código como producto funciona. Que la lógica... el coder se ocupa de que los tests tengan sentido dentro del contexto de ese solo cambio. Luego Gabo se asegura de que ese intent completo tenga lógica en todo el contexto del proyecto" (English: "Ah, wait, wait, there is a decision that affects the cost. The programmers already write tests of their own code, those tests count as tests of the change, I don't understand. I mean, yes, remember that the coding process, yes, at least here in Gentleman, has its own TDD part, that does not matter to us. What we have already put in checks, beyond the code, that it works as a product. That the logic... the coder takes care that the tests make sense in the context of that single change. Then Gabo makes sure that the complete intent makes sense in the whole context of the project"; voice transcription: "cuestan" is read as "cuentan", count) |
| L6 | "pero me redactaste un intent hace poco" (English: "but you wrote an intent for me a short while ago"; answers the assistant's offer of a separate issue for two changes: reuse results of checks, and warn about slow checks. He wants them in this intent) |
| L7 | "prepara el Intent, luego spec y luego plan junto a  proof.md" (English: "prepare the intent, then the spec, and then the plan together with proof.md"; answers the assistant's proposal to add the two requirements here, which said that a yes also accepts that extension) |
| L8 | "en [a consumer project] esta un script que abre la lectura en html con un boton de aprobacion y multi idioma, que gabo pregunte la lista de lenguajes en precentar, y que le pregunte donde quiere leerlo. no debe estar casado a orca" (English: "in [a consumer project] there is a script that opens the reading in HTML with an approval button and several languages; gabo should ask for the list of languages to present, and ask him where he wants to read it. It must not be tied to Orca"; the name of the project was replaced, because this repository is public) |
| L9 | "no entrara tambien en este intent" (English: "no, it will also go in this intent"; answers the assistant's recommendation of a separate intent for L8. The phrase has no comma; it is read as a no to the separate intent) |

His priorities for this work, in order, as recorded by the assistant: (1) functional tests with evidence; (2) freedom of tools, stack and way of working; (3) code and journeys tried by an agent as a real user would; (4) incremental tests.

L5 separates two levels:

- **Level 1, the change.** The coder's own TDD shows that a change makes sense by itself. It belongs to the coding method and is not a problem for this intent.
- **Level 2, the intent.** gabo must make sure that the complete intent works as a product and makes sense in the whole project. This is where the problem is.

What is wrong or missing today at level 2, in product terms:

1. **A finished intent can close with a promise that nobody tried.** Every change has its tests, but a promised behavior may have none that uses the finished product. A general run passes and looks like proof.
2. **Nobody looks at the rest of the project.** An intent can work alone and break or contradict a journey that already existed.
3. **The one who builds can also decide how the promise is proven.** Nothing guarantees that the missing product test comes from someone else, and nothing says who approves it when the owner is absent.
4. **"Configured" is read as "tested".** A product test can be skipped, find nothing to run, or miss its file, and the result still looks good.
5. **What an agent tries as a user is thin.** One journey can stand for a whole document, the agent can know in advance what is broken, and tools other than a browser do not fit.
6. **The result does not say what was left unproven**, its evidence may stay on one machine or show data it should not, and each new commit repeats every journey with no limit.

The coder's tests are not a problem, but the time spent repeating checks is (L6, L7):

7. **The same checks run again on the same code.** The final report of a task runs the whole list of checks again, even when nothing changed or only documentation did. The coder waits for results that already exist.
8. **Nobody is told that a check is slow.** The reviewer writes the time of each check, but nothing points at one that takes long or gets slower from task to task.

The owner must read and approve what gabo writes, and that is hard today (L8):

9. **Reading a document is uncomfortable.** The documents are English Markdown files. A person who works in another language needs a translation, and has to find the file and read raw tables.
10. **Approving is loose.** The owner answers in the chat, and nothing ties his answer to the exact text he read. If the text changed meanwhile, nobody notices.
11. **Each person reads in a different place**, and gabo does not ask where or in which languages.

### Evidence

Source: a review of intent 0048 (its accepted spec and its draft `tests.md`) and of a proposed test flow. EGM Goldfish reviewers on Haiku made it in two read-only passes, five reviewers in each, and the assistant consolidated it into 28 points. It was not the full EGM review protocol, and it ran neither the whole suite nor a browser journey. The review was made before L5, so some of its points belong to level 1; the spec says which.

These facts were checked again for this document, at commit `0ee75be3` with gabo 0.32.2:

| fact | how it was checked |
|---|---|
| A change only in `apps/cli/internal/config` runs `go test -short ./...` and skips `go test ./...` with the reason `no matched profile needs it`. So a command that is configured may not run. | `gabo reviewer plan` on a scratch clone |
| `go test -run` with a name that matches no test exits 0 and prints `[no tests to run]`. | run on `internal/config` |
| Reading a missing case file with `jq` and piping it to `bash` exits 0. The three case files that the 0048 draft names do not exist yet. | command run; `evals/skills/` listed |
| The base check `affected-command` looks only at path prefixes, so it does not see what depends on a changed file. | the script read |
| `gabo outcome new`, run twice on a demo project with one documentation commit, ran both checks both times. `gabo reviewer plan` for the same commit selects only the documentation check. | run on a scratch project with two invented checks; `apps/cli/cmd/gabo/outcome.go:212` passes the whole `review.checks` list |
| The reviewer's comment already has a `Time` column for each check, and no limit or warning. It runs the checks on the merge result, not on the head. | `review-head.sh` read |
| In the 0048 draft, requirements S7, S11 and S13 have only `code` rows, so nobody tries them on the finished product. | the draft `tests.md` read |

A consumer project already has a small tool of its own for L8: a local page with a button and two fixed languages, which opens only through one tool. It shows that the need is real; its code is not used here. gabo has nothing like it: its user file has `language`, for the conversation, and no setting for reading ([user schema](../../../../schemas/gabo.user.schema.json)).

One task was measured in a consumer project by another session, under load, and was not repeated here. The full list ran three times (before the review, in the reviewer and in `gabo outcome new`), about 4.5 minutes each. That session counted about 18 of the task's 27 minutes as checks; the three runs explain about 13.5 of them. One check alone took 189 seconds, and it grows with each new test.

Not verified: which credentials an agent inherits on each engine, and how often an intent closed with a broken promise. No number is claimed.

## Who is affected

- The owner, at the close of each intent: he cannot tell which promises were tried on the finished product.
- People who already use the product, when a new intent changes a journey they had.
- The owner and each person who approves a document, several times in each intent.
- Coders, in every task: they wait for checks that already passed on the same code.
- Teams whose product is not a web page or a command, or whose tools gabo does not know.

## Desired outcome

- At close, the owner sees each behavior the intent promised, tried on the complete product with a test made by someone who did not write the code.
- He also sees which existing journeys the intent could affect, and what happened when they were tried.
- A general run is never shown as the proof of a promise.
- The work goes on when he is absent, and he sees at close what was approved without him.
- The result says what stayed unproven, with the reason.
- Coders work as they do today, with no new duty, and wait less.
- A slow check, or one that grows, is seen by the owner before it becomes a habit.
- Each person reads the documents in their languages and in the place they chose, and an approval belongs to the exact text that was read.
- A team can use its own tools and stack.

## Constraints

- Tests of a single change belong to the coding method (L5). This intent adds no duty, author, approval or check there; it only avoids repeated runs.
- The reviewer keeps running its own checks, whatever the coder's results say (L7 answers a proposal that says so).
- A person decides any change in the meaning of a requirement (L2).
- gabo runs the tests the user names and is not centred on being a QA ([0046](../0046-incremental-reviewer/intent.md) L4, L8).
- A pull request never changes the tests that judge it ([0046 spec](../0046-incremental-reviewer/spec.md) S5, S13).
- The model review runs nothing itself ([0046 spec](../0046-incremental-reviewer/spec.md) S18).
- Only a person approves; an agent only records an explicit answer ([PRD](../../PRD.md) 10.2).
- Documents stay in English. No reading place is tied to one tool (L8).
- No personal data, credential or real account in a test or its evidence.
- A project that already uses gabo without a test document keeps working.

## Open questions

| # | question | status |
|---|---|---|
| 1 | Does intent 0048 go before this one, after it, or are they planned together? | carried to spec (section 6, question 1) |
| 2 | Who starts the independent author, and on which engine? | carried to spec (section 6, question 2) |
| 3 | Which limit of repetitions and spend applies? | carried to spec (section 6, question 3) |
| 4 | Do the coder's tests count as the independent test? | answered by the owner 2026-12-31 (L5): they are valid for the change (level 1); they neither count nor compete at the level of the intent |
| 5 | How far does the approval of the third agent reach? | carried to spec (section 6, question 5) |
| 6 | Which product card holds this change? | answered: #1454 Test reviewer |
| 7 | One name for the proof document: `tests.md` (0048) or `proof.md` (L7)? | carried to spec (section 6, question 8) |
| 8 | Does the title need wider wording, now that it also covers repeated checks and reading? | open: the owner decides; the folder keeps its name |

## Links

| kind | reference |
|---|---|
| product card | [#1454](https://github.com/testeos-z/gabo-ai/issues/1454) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) (accepted by the owner 2026-12-31) |
| proof | [proof](proof.md) (approved by the owner 2026-12-31) |
| plan | [plan](plan.md) (approved by the owner 2026-12-31; no wave starts until he says so) |
| related issue | [#1605](https://github.com/testeos-z/gabo-ai/issues/1605) (the `proof.md` idea, under review) |
| related intent | 0048-test-document-for-each-intent (accepted 2026-12-30, not on `dev` yet, so not linked), [0046](../0046-incremental-reviewer/intent.md) (review profiles and scripts), [0027](../0027-coders-follow-gentle-ai-odd-and-rdd/intent.md) (the coder's own tests, unchanged), [0032](../0032-intent-landing-branches/intent.md) (intent branch and close), [0030](../0030-agent-evals-when-skills-change/intent.md) (agent evals), [0020](../0020-spend-or-turn-cap-for-auto-mode/intent.md) (caps) |
