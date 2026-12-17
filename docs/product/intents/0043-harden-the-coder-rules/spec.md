# Spec 0043 Harden the coder rules

| field | value |
|---|---|
| intent | [0043-harden-the-coder-rules](intent.md) |
| status | Accepted 2026-12-17 by the owner's standing instruction (section 7) |
| owner | gabo-pm |
| roles | merged (trial) |
| contributors | — |
| date | 2026-12-17 |

Fixed questions (auto mode, **Proposed (auto)** answers, accepted in one pass through the owner's standing instruction L2): Q1 and Q2 are answered in section 1, Q3 in section 2, Q4 and Q5 in sections 3 and 4 (not applicable), Q6 in section 5, Q7 in section 6, Q8 in section 7.

## 1. Requirements

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | The coder skill shall tell the coder to run `gabo outcome new` and `gabo outcome validate` with a gabo built from the task's base (the intent branch), never one built from `dev` or `main` or found on PATH, and to keep that build until the DONE outcome object validates. | Given `gabo-coder/SKILL.md`, Then it names the base build, the commit it is built from (`origin/<intent-branch>`), the three sources it rejects (`dev`, `main`, PATH) and the keep-until-DONE-validates rule. | Skill text test in `apps/cli/internal/skills` (new file), each assertion seen failing first |
| S2 | The coder skill shall forbid editing `.gabo/CATALOG_HASH`, and say that only `gabo init` writes it. | Given `gabo-coder/SKILL.md`, Then it says a coder never edits `.gabo/CATALOG_HASH` and that only `gabo init` writes it. | Skill text test |
| S3 | The coder skill shall forbid committing with hooks disabled: no `core.hooksPath=/dev/null` and no `--no-verify`. | Given `gabo-coder/SKILL.md`, Then it names both forms, says a failing hook is fixed at its cause or reported BLOCKED, and never bypassed. | Skill text test |
| S4 | The `gabo-runtime-claude` model rule shall make the code worker `gabo-worker-coder` take the model of `models.claude.coder`. | Given `gabo-runtime-claude/SKILL.md`, Then its model rule maps `gabo-worker-coder` to `models.claude.coder` (then `models.claude.default`) and `gabo check` passes on a project generated from it. | Skill text test; `gabo check` in a disposable repo with `models.claude.coder` set |
| S5 | Each change of S1 to S4 shall leave every existing pinned string, every copy and every skill size rule as it found them. | Given the PR, Then `go -C apps/cli test ./...` passes, the `plugins/codex` and `.gabo/skills` copies equal the source, and the PR names the skill size before and after; the eval rule of 0040/S2 holds (before and after report per engine, or `eval: not run: <reason>`). | Existing skill tests; copy diff; PR body check |

Non-goals: no Go code (`agentRole`, `gabo check`, `gabo init` do not change, open question 1); no new hook, guard or lock that enforces S2 or S3 (they are rules in the skill, not new checks); no change to the eval runner or its PATH rule (0041 T40); no change to the reviewer; no rename of `gabo-coder` (0041 T15 owns it).

## 2. Design

All four rules are text in catalog skills: `apps/cli/internal/skills/gabo-coder/SKILL.md` (S1 to S3) and `apps/cli/internal/skills/gabo-runtime-claude/SKILL.md` (S4), with their copies. Tests are skill text tests in `apps/cli/internal/skills`, the pattern of `coderoutcome_test.go`.

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | When the coder rules change relative to 0041 | (a) now, on `gabo-coder`; (b) after `0041/T38` (outcome section) | (b) for S1 to S3. **Proposed (auto):** T38 rewrites the outcome steps that S1 extends; two PRs on one section conflict | Plan 0043 T1 depends on `0041/T38`; T2 follows T1 (same file) |
| D2 | How the base gabo is built and kept | (a) build in the task worktree; (b) build from a clean export of `origin/<intent-branch>` in a `mktemp -d` directory, outside the worktree; (c) use the gabo of the cycle | (b). **Proposed (auto):** the worktree holds the coder's own edits, which are not the base; (b) needs no extra worktree to remove | The coder keeps the directory until the DONE object validates, then reports it as scratch in its `resources` line so the cycle removes it |
| D3 | Form of S2 and S3 | (a) rules in the skill only; (b) a new check or hook | (a). The owner asked for coder rules; a hook is a new enforcement and a high-risk item | If a coder ignores the rule nothing blocks it; `gabo check` is unchanged |
| D4 | When S4 lands | (a) now, against `gabo-coder`; (b) after `0041/T15` (rename) and `0041/T54` (trim of the same skill) | (b). **Proposed (auto):** `gabo-worker-coder` exists only after T15 (closed on the 0041 intent branch, head `b68a3839`, 2026-12-17; not yet in `dev`), the owner's words name it, and T54 (open, #1345) rewrites the same file | Plan 0043 T3 depends on `0041/T15` and `0041/T54`; open question 2 |

## 3. UX and app flow (optional)

Not applicable: no user-facing surface; the change is agent instruction text.

## 4. DB migration steps (optional)

Not applicable: the change alters no stored data.

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| `review.human_only_paths` (`.claude/`, `.codex/`, `.agents/`, `.pi/`, `.opencode/`) | The generated copies of the changed skills live there | Same rule as 0040 T15: the PR changes the source and the allowed copies; the generated files under the human-only paths are merged by the owner |
| 0041 plan: T15, T38, T54 edit the same skills | Parallel edits of one file | D1, D4: dependencies on those tasks; a mirror of the cross-intent links in plan 0041 is a plan change (issue and PR opened with this plan) |
| TRD D8 role separation | This planning ran with merged roles | Only as the existing Role Trial (intent 0022, 0040/S21), recorded `roles: merged (trial)`; no role is removed |
| Spec acceptance is human only | The spec is accepted by the owner's standing instruction | Section 7 records the instruction verbatim; the owner confirms in the review of this PR |

## 6. Open questions

| # | question | status |
|---|---|---|
| 1 | Does `agentRole` (`apps/cli/internal/config/nativekeys.go`) map `worker-coder` to the role `coder`? | answered by evidence: on the 0041 intent branch (head `b68a3839`) `agentRoleAliases` maps `gabo-worker-coder` and `gabo-coder` to `coder`; `dev` has no such map yet. The `gabo-runtime-claude` text there still says the role is the agent id without the `gabo-` prefix, which is the disagreement S4 fixes. The Go mapping reaches `dev` with the 0041 intent PR; this intent changes no Go |
| 2 | Does S4 wait for `0041/T15` and `0041/T54` (D4 proposal) or ship now against `gabo-coder`? | open: owner |
| 3 | Is the base gabo built from an export in `mktemp -d` (D2 proposal), or built in the worktree? | open: owner |
| 4 | Where is the intent branch of 0043 cut: from `dev` after the 0041 intent PR merged (Proposed (auto)), or from the 0041 intent branch now? | open: owner |
| 5 | Should S2 and S3 also be enforced by a hook or a `gabo check` rule, as a later intent (D3)? | open: owner |

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| Dimas (owner), by standing instruction | 2026-12-17 | The owner accepts this spec through his standing instruction "Sige en auntomarico y termina" (L2), after choosing this intent with "Me valen" (L1). Recorded by the planning subagent (roles: merged (trial)) at the owner's instruction, not typed by the owner; the owner confirms or corrects it in the review of the spec PR. Questions 1 to 4 stay open and carry their Proposed (auto) answers. |
