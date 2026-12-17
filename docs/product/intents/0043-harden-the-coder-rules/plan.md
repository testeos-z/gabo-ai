# Plan 0043 Harden the coder rules

| field | value |
|---|---|
| intent | [0043-harden-the-coder-rules](intent.md) |
| spec | [spec](spec.md), accepted by the owner's standing instruction on 2026-12-17 (section 7; spec PR #1352) |
| status | Draft: plan written, awaiting review |
| owner | gabo-dev-lead |
| roles | merged (trial) |
| date | 2026-12-17 |

## Steps

Fixed questions: Q1 is answered here, Q2 to Q6 in Tasks, Q7 in Risks, Q8 in Open questions, Q9 in the last step. Mode is auto: the decisions the spec did not make are marked Proposed (auto) in the open questions. Tests: `go -C apps/cli test ./...`; every task is one reviewable PR of about 400 changed lines or less and goes test-first.

1. T1 (S1, D1, D2): the base-gabo rule in the coder skill, after `0041/T38` rewrites the outcome steps it extends.
2. T2 (S2, S3, D3): the CATALOG_HASH rule and the hooks rule in the same skill, after T1 (same file).
3. T3 (S4, D4): the `gabo-runtime-claude` model rule, after `0041/T15` (rename to `gabo-worker-coder`) and `0041/T54` (trim of the same skill).
4. Start condition (spec question 4): on 2026-12-17 the 0041 tasks this plan depends on are closed on the 0041 intent branch (head `b68a3839`), which is not yet in `dev`, so the tracker shows them as closed and their blocked-by edges as satisfied while `dev` lacks their code. Proposed (auto): cut the intent branch of 0043 from `dev` after the 0041 intent PR merged; a wave that starts earlier cuts it from the 0041 intent branch only if the owner says so.
5. Q9, `gabo check`: this intent adds no `gabo check` rule and changes none (non-goal of the spec); T3 only runs the existing check.
6. Cross-intent links: `0041/T38` unblocks `0043/T1`; `0041/T15` and `0041/T54` unblock `0043/T3`. Plan 0041 does not list them yet; the mirror is a plan-change proposal for plan 0041 (the same issue and PR as for 0042, scope global, waits for the owner).

## Tasks

Task ids are local to the intent. A dependency in another intent is written `<NNNN>/T<n>`. `depends_on` and `unblocks` mirror each other; `—` means none.

| id | title | spec refs | depends_on | unblocks | acceptance | size |
|---|---|---|---|---|---|---|
| T1 | Coder skill: validate the outcome with the gabo built from the task's base and keep it until DONE validates | S1, S5, D1, D2 | 0041/T38 | T2 | Test first: a new `apps/cli/internal/skills/coderbasebuild_test.go`, each assertion seen failing: `gabo-coder/SKILL.md` says the coder builds gabo from a clean export of `origin/<intent-branch>` into a `mktemp -d` directory outside the worktree and runs `gabo outcome new` and `gabo outcome validate` with that binary; names `dev`, `main` and a gabo found on PATH as sources it never uses for the outcome; says it keeps the build until the DONE outcome object validates and lists the directory in `resources`. Every pinned string of `coder_test.go`, `coderoutcome_test.go`, `coderreport_test.go` and `cyclegates_test.go` passes unchanged; the PR reports the `SKILL.md` size before and after. The copies equal the source. Edit surfaces: `apps/cli/internal/skills/gabo-coder/SKILL.md`, `plugins/codex/skills/gabo-coder/SKILL.md`, `.gabo/skills/gabo-coder/SKILL.md` (refreshed with `gabo init`, never by hand-editing `.gabo/CATALOG_HASH`), `apps/cli/internal/skills/coderbasebuild_test.go` (new). Generated copies under `review.human_only_paths` are merged by the owner. Risk: none (adds a rule to a skill; no pinned string removed). Eval: the PR names the accepted baseline (0040/T4) and carries the before and after `eval-run.sh` report per engine, or `eval: not run: <reason>` (0040/S2). | S |
| T2 | Coder skill: never edit CATALOG_HASH; never commit with hooks disabled | S2, S3, S5, D3 | T1 | — | Test first: a new `apps/cli/internal/skills/coderguards_test.go`, each assertion seen failing: `gabo-coder/SKILL.md` says a coder never edits `.gabo/CATALOG_HASH` and that only `gabo init` writes it; names `core.hooksPath=/dev/null` and `--no-verify` as forbidden, and says a failing hook is fixed at its cause or the task is reported BLOCKED. No hook, guard or `gabo check` rule is added (D3). Every pinned string of the existing coder tests passes unchanged; the PR reports the size before and after; the copies equal the source. Edit surfaces: `apps/cli/internal/skills/gabo-coder/SKILL.md`, `plugins/codex/skills/gabo-coder/SKILL.md`, `.gabo/skills/gabo-coder/SKILL.md` (refreshed with `gabo init`, never by hand-editing `.gabo/CATALOG_HASH`), `apps/cli/internal/skills/coderguards_test.go` (new). Risk: none (adds two rules to a skill; nothing enforced by code). Eval as T1. | S |
| T3 | gabo-runtime-claude model rule: gabo-worker-coder takes models.claude.coder | S4, S5, D4 | 0041/T15, 0041/T54 | — | Test first: a new `apps/cli/internal/skills/runtimeclaudemodel_test.go`, each assertion seen failing: the model rule of `gabo-runtime-claude/SKILL.md` says the code worker `gabo-worker-coder` takes `models.claude.coder`, then `models.claude.default`, never `models.claude.worker-coder`; every pinned string of the existing runtime tests passes unchanged. Check: in a disposable repo with `models.claude.coder` set, `gabo init`, build the Claude agents and run `gabo check`: it passes. If it fails because the Go role mapping lacks `worker-coder` (the map `agentRoleAliases` exists on the 0041 intent branch, not yet in `dev`; spec question 1), the coder reports BLOCKED with that finding and changes no Go (non-goal). Edit surfaces: `apps/cli/internal/skills/gabo-runtime-claude/SKILL.md`, `plugins/codex/skills/gabo-runtime-claude/SKILL.md`, `.gabo/skills/gabo-runtime-claude/SKILL.md` (refreshed with `gabo init`, never by hand-editing `.gabo/CATALOG_HASH`), `apps/cli/internal/skills/runtimeclaudemodel_test.go` (new). Generated Claude agent files under `.claude/` are merged by the owner. Risk: item 3 (the model rule is a contract the generated agent files and `gabo check` consume; a wrong key writes the wrong model). Eval as T1. | S |

## Risks to the plan

| risk | impact | mitigation |
|---|---|---|
| The coder skill is 20,561 characters on `origin/dev` and 0041 trims it; a size rule may fail when T1 or T2 add text | T1, T2 | Each PR reports the size before and after; the rules are written in the fewest words that pass the pins; if a size test exists then, the trim of 0041 lands first |
| T3 waits on the long chain `0041/T6 .. T12 -> T15` | T3 | Owner question 2 of the spec: ship against `gabo-coder` now, or wait (Proposed: wait) |
| The skill text passes its test but `gabo check` fails because the base lacks the `agentRoleAliases` map of the 0041 intent branch | T3, S4 | The start condition (step 4) puts 0041 in the base; otherwise T3 reports BLOCKED with that finding |
| S2 and S3 are text only: nothing blocks a coder that ignores them | Intent outcome | Non-goal by D3; spec question 4 asks whether a later intent should enforce them |
| The cross-intent links are not mirrored in plan 0041 until its plan change merges | Traceability reading | Plan-change proposal opened with this plan; the tracker already holds the edges |

## Open questions

1. Answered by evidence (spec question 1): the Go mapping exists on the 0041 intent branch; this intent changes text only.
2. Does S4 wait for `0041/T15` and `0041/T54` (Proposed (auto)) or ship now against `gabo-coder`? (Dimas, owner; spec question 2).
3. Base gabo from an export in `mktemp -d` (Proposed (auto)) or built in the worktree? (Dimas, owner; spec question 3).
4. Where is the intent branch of 0043 cut (start condition, Proposed (auto): from `dev` after the 0041 intent PR merged)? (Dimas, owner; spec question 4).
5. Should S2 and S3 be enforced later by a hook or a `gabo check` rule? (Dimas, owner; spec question 4).
6. Plan 0041 needs the mirror of the three cross-intent links in its `unblocks` column (Dimas, owner, in the plan-change PR).
