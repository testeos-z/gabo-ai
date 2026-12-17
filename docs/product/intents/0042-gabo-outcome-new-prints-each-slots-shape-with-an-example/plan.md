# Plan 0042 gabo outcome new prints each slot's shape with an example

| field | value |
|---|---|
| intent | [0042-gabo-outcome-new-prints-each-slots-shape-with-an-example](intent.md) |
| spec | [spec](spec.md), accepted by the owner's standing instruction on 2026-12-17 (section 7; spec PR #1351) |
| status | Draft: plan written, awaiting review |
| owner | gabo-dev-lead |
| roles | merged (trial) |
| date | 2026-12-17 |

## Steps

Fixed questions: Q1 is answered here, Q2 to Q6 in Tasks, Q7 in Risks, Q8 in Open questions, Q9 in the last step. Mode is auto: the decisions the spec did not make are marked Proposed (auto) in the open questions. Tests: `go -C apps/cli test ./...`; every task is one reviewable PR of about 400 changed lines or less and goes test-first.

1. T1 (S2, D3, D4): the guide function in `apps/cli/internal/outcome`, derived from the schema, with its drift test. It starts after `0041/T36` (schema) because the slot rules must be final (D2).
2. T2 (S1, S3, S4, D1, D2): `gabo outcome new` writes the guide to stderr, leaves stdout unchanged, and the help text and README describe it. It starts after T1 and `0041/T37` (the prefilled set that defines which slots stay empty), which also edits `apps/cli/cmd/gabo/outcome.go`.
3. Start condition (spec question 4): on 2026-12-17 the 0041 tasks this plan depends on are closed on the 0041 intent branch (head `b68a3839`), which is not yet in `dev`, so the tracker shows them as closed and their blocked-by edges as satisfied while `dev` lacks their code. Proposed (auto): cut the intent branch of 0042 from `dev` after the 0041 intent PR merged; a wave that starts earlier cuts it from the 0041 intent branch only if the owner says so.
4. Q9, `gabo check`: this intent adds no `gabo check` rule and changes none (TRD 8.5); the drift test of T1 runs under `go test`.
5. Cross-intent links: `0041/T36` unblocks `0042/T1` and `0041/T37` unblocks `0042/T2`. Plan 0041 does not list them yet; the mirror is plan-change proposal for plan 0041 (issue and PR opened with this plan, scope global, waits for the owner).

## Tasks

Task ids are local to the intent. A dependency in another intent is written `<NNNN>/T<n>`. `depends_on` and `unblocks` mirror each other; `—` means none.

| id | title | spec refs | depends_on | unblocks | acceptance | size |
|---|---|---|---|---|---|---|
| T1 | Slot shape guide derived from the outcome schema, with a drift test | S2, D3, D4 | 0041/T36 | T2 | Test first: a new `apps/cli/internal/outcome/shapeguide_test.go`, each assertion seen failing: the guide function returns, for each slot of the skeleton that `Gather` leaves empty (the set is read from the skeleton the test builds, never a list typed in the test), one entry with the slot name, its shape (type, enum values, pattern or minimum read from the embedded schema) and one example from the example table; a prefilled slot has no entry; a schema field that the skeleton leaves empty and the table does not cover fails the test naming the field; each example placed in its slot of a valid object passes `outcome.Validate`; examples print in the format the skeleton prints. Edit surfaces: `apps/cli/internal/outcome/shapeguide.go` (new), `apps/cli/internal/outcome/shapeguide_test.go` (new). The core imports no cobra. Risk: none (new pure function; no shared code changed). | S |
| T2 | `gabo outcome new` writes the guide to stderr; help and README describe it | S1, S3, S4, D1, D2 | T1, 0041/T37 | — | Test first: in `apps/cli/cmd/gabo/outcome_new_test.go`, each assertion seen failing: with the fake runner of that file, stderr lists every empty slot once with name, shape and example and no prefilled slot; stdout, the prefilled fields and the exit code are byte-identical to the output of the base (the existing assertions pass unchanged, plus one test that runs the command with the guide writer discarded and compares stdout); stdout written to a file is read by `gabo outcome validate` as before; `gabo outcome new --help` says the guide goes to stderr, what it lists, and that `2>&1` puts it in the file; the README row of `gabo outcome new` says the same. The PR also runs `gabo outcome validate` and `gabo outcome stop` against their previous behavior (shared package, no diff expected). Edit surfaces: `apps/cli/cmd/gabo/outcome.go`, `apps/cli/cmd/gabo/outcome_new_test.go`, `README.md`. Risk: item 3 (stderr is new output of an existing command; a caller that merges stderr into stdout gets the guide in its file; pinned by the stdout test and the help text). Eval: the PR names the accepted baseline (0040/T4) and carries the before and after `eval-run.sh` report per engine, or `eval: not run: <reason>` (0040/S2). | S |

## Risks to the plan

| risk | impact | mitigation |
|---|---|---|
| 0041 T35 to T37 change the same command and package while this plan waits | T1, T2 | Both tasks depend on the 0041 tasks that fix the schema and the prefilled set (D2); if the owner prefers to land first (spec question 3), T1 and T2 are rebased onto them |
| The guide on stderr is lost when a caller drops stderr | S1 value | The first guide line says where it comes from; the coder skill is changed by 0041 T38, not here (non-goal) |
| A caller merges stderr into stdout and the file stops validating | T2, S3 | Help text and README say it; the owner decides stdout, stderr or a flag (spec question 2) |
| The cross-intent links are not mirrored in plan 0041 until its plan change merges | Traceability reading | Plan-change proposal opened with this plan; the tracker already holds both edges |

## Open questions

1. What number of `validate` attempts counts as solved? Proposed (auto): at most 1 failed attempt in the eval runs of 0041 T48 (Dimas, owner; spec question 1).
2. Guide on stderr (Proposed (auto)), stdout or a flag? (Dimas, owner; spec question 2).
3. Land after `0041/T37` (Proposed (auto)) or first? (Dimas, owner; spec question 3).
4. Where is the intent branch of 0042 cut (start condition, Proposed (auto): from `dev` after the 0041 intent PR merged)? (Dimas, owner; spec question 4).
5. Plan 0041 needs the mirror of the two cross-intent links in its `unblocks` column (Dimas, owner, in the plan-change PR).
