# Intent 0039 Probe findings and Codex verifier routing

| field | value |
|---|---|
| intent id | 0039-probe-findings-and-codex-verifier-routing |
| status | Done on 2026-12-07. Intent issue [#1136](https://github.com/testeos-z/gabo-ai/issues/1136) is closed as completed; all 9 task issues (#1137-#1145) are closed: T1 and T8 without a PR, T2-T7 and T9 through PRs #1151-#1157, merged into dev by intent PR #1158. Issues #976 and #920 are closed. T9 (disposable Codex wave for S5-S8) did not run (`wave: not run`, see t9-wave-evidence.md); the owner accepted that gap on 2026-12-07, so S5-S8 rest on the text tests of T5, T6 and T7. |
| owner | gabo-pm |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) (the card is closed; the owner confirms whether it still holds this change) |
| intent issue | [#1136](https://github.com/testeos-z/gabo-ai/issues/1136) |
| date | 2026-12-06 |

## Problem

Two open issues are the only ones left and both describe a gap between what gabo says and what an engine does. They are packaged as one intent because the owner asked to close them together. They are independent of each other (see "Open questions").

1. **Per-engine role models drifted from the probes ([#976](https://github.com/testeos-z/gabo-ai/issues/976)).** The accepted spec of intent 0035 was written before the engine probes ran. The wave probes (Claude Code 2.1.336, codex-cli 0.173.0, OpenCode 2.4.4, gentle-pi 5.1.0) contradict one statement and refine three. The contradiction: Pi was specified as having no per-agent model key, and the Pi probe found one in the `.pi/agents/` frontmatter that the owner's Pi profile outranks. The refinements concern the OpenCode model value (provider qualified, effort as a variant suffix, a bare name silently drops the agent), the Claude per-launch parameter (aliases only, unknown effort values accepted silently) and the Codex per-launch channel (it exists). #976 holds the proposed amended wording for S4, S5, S6, D5, D7 and tasks T9 to T17. It is a plan change over an accepted spec: the accepted 0035 text is not edited by this intent, and the owner must still accept the amended wording.
2. **Codex reviewer output path and verifier launches ([#920](https://github.com/testeos-z/gabo-ai/issues/920)).** With Gabo 0.6.0 and Codex CLI 0.172.0, `codex exec --output-last-message` fails with `ENOTDIR` when the log directory is reached through a symlinked home path; the physical path works. The installed reviewer was patched locally, never upstream. Separately, the generated `.codex/agents/gabo-coder.toml` tells the coder to launch the fresh-context verifier before opening the PR, which contradicts assistant-only routing and can leave child threads outside the assistant's tracking.

## Who is affected

- The owner and anyone who sets per-engine role models on Pi, OpenCode or Claude Code: each time they set a value that the accepted spec treats wrongly (a Pi value reported as not applicable although a key exists, an OpenCode bare name that silently drops the agent, a Claude full model ID that cannot be passed at launch).
- The team that builds the 0035 tasks T9 to T17: they would rediscover the probe facts instead of reading them in the plan.
- An owner running a Codex wave from a symlinked home layout: every reviewer run, which fails to write its verdict.
- The assistant running a Codex wave: every time the coder launches a verifier outside the assistant's tracking.

## Desired outcome

- The owner has decided each amendment proposed in #976, and the accepted record of 0035 matches what the probes observed, without the accepted text having been edited before that decision.
- No 0035 task is built on a statement the probes contradict.
- On a Codex install reached through a symlinked home path, the reviewer writes its verdict, and the source (not only an installed copy) carries the fix.
- A generated Codex coder does not launch any agent; the assistant alone launches the read-only verifier as a direct child and relays its result, and a missing, failed or stale verifier result cannot unblock PR creation.

## Constraints

- Plan changes touch only `docs/product` and tasks and go in their own branch, issue and PR (TRD D7, `gabo-plan-reviewer` Plan-Change Flow). #976 is that proposal for 0035; this intent does not restate or replace its wording.
- The accepted spec of 0035 is not edited here. Its amendment waits for the owner's acceptance of #976. `plan_change.scope` is `group` and the owner is present, so the proposal is debated with the owner and the plan reviewer is not started.
- The bug fix in #920 is limited to Codex setup generation and reviewer execution. Claude and Pi paths, unrelated settings and the separate reviewer and merge gate stay unchanged (#920 scope).
- Assistant-only routing: the assistant is the only launcher of gabo subagents (#920 context, #474 original flat subagent model).
- Owner rule: user values never change committed files (0035 D3); the Pi proposal in #976 keeps it.
- A change to a hook or a `gabo-*` skill triggers the agent eval rule of intent 0030 S3: a run on the owner's machine before acceptance, or `eval: not run: <reason>`.
- Never write or accept section 7 of a spec on the owner's behalf.

## Open questions

| # | question | status |
|---|---|---|
| 1 | Does the owner accept, amend or reject each proposed wording in #976 (Pi write conditional on gentle-pi, OpenCode provider and variant form, Claude alias limit, Codex channel)? | open, owner decision on #976 |
| 2 | Where does the accepted 0035 amendment live once the owner accepts #976: in the 0035 folder only, or also as a requirement in this intent's spec? | open, carried to spec |
| 3 | Are the two parts one deliverable or two? #976 changes documents and plan tasks; #920 changes code, a template and a regression test and ends in a disposable Codex wave. | open, carried to spec (one intent is the owner's instruction; the spec may split the work into independent tasks) |
| 4 | Is the disposable Codex wave of #920 required before acceptance, or is an explicit runtime limitation recorded instead? | open, carried to spec |
| 5 | Which surfaces carry the verifier routing rule: the source template, the coder, the assistant and the wave instructions (#920 names all four)? | open, carried to spec |
| 6 | Which product card holds this change, since #171 is closed? | open, owner to confirm |

## Links

| kind | reference |
|---|---|
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) |
| plan | [plan](plan.md) |
| plan change | [#976 Plan change 0035](https://github.com/testeos-z/gabo-ai/issues/976) |
| bug | [#920 Fix Codex reviewer output path and keep verifier launches in the assistant](https://github.com/testeos-z/gabo-ai/issues/920) |
| related intent | 0035-per-engine-role-models, 0034-per-user-config-layers, 0030-agent-evals-when-skills-change, 0033-coder-worktree-cleanup-after-merge |
