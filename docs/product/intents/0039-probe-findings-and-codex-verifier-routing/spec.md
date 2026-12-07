# Spec 0039 Probe findings and Codex verifier routing

| field | value |
|---|---|
| intent | [0039-probe-findings-and-codex-verifier-routing](intent.md) |
| status | Draft |
| owner | gabo-pm |
| contributors | — (no screen and no stored data: sections 3 and 4 are not applicable) |
| date | 2026-12-06 |

Mode is `auto`. Every decision and every answered open question carries **Proposed (auto)** with a one-line reason, unless it restates an owner statement. Nothing here is accepted: section 7 is the owner's. The owner can overturn any **Proposed (auto)** item by replying on [#1136](https://github.com/testeos-z/gabo-ai/issues/1136).

## 0. Findings that change the intent's premise

Verified against `origin/dev` and the issues on 2026-12-06:

1. **#976 is already decided and applied.** The owner decided it on #976 on 2026-12-04 (comment: Pi stays report-only, option B; OpenCode, Claude and Codex adjustments as recommended). `origin/dev` already carries the result: spec 0035 section 7 second row and amendment A1 (commits 1f44ead, 6db1aa0), plan 0035 and TRD D32 (55d402b), tasks T13 to T17 citing A1 (4960422). The #976 body still shows the earlier proposal, in which Pi is written when gentle-pi is installed; the owner rejected that part. So the "amended wording stays a proposal" premise of the brief no longer holds, and this spec does not re-propose the Pi write. Nothing in the accepted 0035 text is edited here.
2. **The verifier rule is shared, not Codex-only.** The sentence "You launch no agent except the fresh-context verifier below" lives in the source template `apps/cli/internal/skills/gabo-agent-templates/agents/gabo-coder.md` (lines 8 and 11) and in `apps/cli/internal/skills/gabo-coder/SKILL.md` (line 77, intent 0027 S28), and a test pins it (`apps/cli/internal/skills/coderverifier_test.go`). Claude and Pi generate from the same template. #920 says Claude and Pi stay unchanged; D5 resolves that tension.
3. The reviewer `--output-last-message "$codex_last"` is at `apps/cli/internal/skills/gabo-reviewer/scripts/review-head.sh:885`; its offline stubs are in `scripts/tests/stubs.sh`.

## 1. Requirements

Part A reconciles #976. Part B fixes #920. The parts are independent: no requirement of one depends on the other.

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | When this intent's PR is reviewed, the diff shall contain no change under `docs/product/intents/0035-per-engine-role-models/`, and #976 shall be closed pointing at 0035 spec amendment A1 and the owner's 2026-12-04 decision, saying that the Pi write proposed in its body was not adopted. | Given the PR diff, Then no path under the 0035 folder appears. Given #976 after closure, Then its last comment links A1 and the owner comment, and the state is closed. | Diff check of the PR; tracker read-back |
| S2 | The plan of this intent shall carry one check that the probe facts of #976 reached the 0035 tasks, and every gap found shall leave as a separate plan-change proposal for 0035 (own branch, issue and PR, TRD D7), never as an edit inside this intent's PR. Known candidate gap: 0035 T16 names Pi and the no-channel fallback as values recorded as `default`, but not the Claude full-model-ID fallback or the OpenCode subagent-mode fallback that A1.2 and A1.4 also leave unapplied; the proposal wording is "unset and not-applied values (Pi, no-channel fallback, Claude full model ID, OpenCode subagent-mode agent) read default". | Given A1 and the T9 to T18 rows of the 0035 plan, When the check runs, Then each probe fact of #976 is either found in a task row or listed as a gap with the exact sentence proposed. Given a gap, Then a proposal issue and PR exist and the 0035 plan is unchanged in this intent's PR. | Document readback (grep of the facts against the plan rows); tracker read-back |
| S3 | When the Codex branch of `review-head.sh` runs, it shall resolve the existing log directory with `cd -- "$logs" && pwd -P` and pass `codex-last-message.md` inside that physical directory as the `--output-last-message` argument. When the resolution fails, it shall report retry and shall not call Codex. | Given a log directory reached through a symlinked home path, When the reviewer runs the Codex branch, Then the argument Codex receives starts with the physical path and the verdict is written. Given a log directory that cannot be entered, Then the script reports retry and exits without launching Codex. | Offline shell regression with the Codex stub (`scripts/tests/`) |
| S4 | The fix of S3 shall live in the source script under `apps/cli/internal/skills/gabo-reviewer/`, and setup and regeneration shall keep the Codex-specific launcher unchanged. | Given a disposable repo, When `gabo setup` and then a regeneration run for Codex, Then the installed `review-head.sh` equals the source and the generated roles still call `$HOME/.agents/skills/gabo-reviewer/scripts/reviewer.sh`. | Generate and regenerate in a disposable repo; diff against source; `gabo check` |
| S5 | When gabo generates the Codex coder (`.codex/agents/gabo-coder.toml`), the instructions shall not tell the coder to launch any agent; the coder shall run the reviewer script itself and shall return, instead of launching a verifier, the task, its worktree, the exact candidate SHA, the acceptance criteria and its check evidence. | Given a generated Codex coder, Then no line instructs launching a verifier or any other agent, and the return list contains the five items. Given the Claude and Pi coders generated from the same sources, Then they are byte-identical to today's. | Generation test with golden Codex file; byte comparison of the Claude and Pi files against `origin/dev` output |
| S6 | When a Codex coder returns a candidate SHA, the assistant alone shall launch the read-only fresh-context verifier as a direct child of the assistant and shall relay its result to the coder; the source template, the coder skill, the assistant template, the wave instructions (`gabo-cycle`) and the Codex runtime skill shall state this the same way. | Given the five surfaces, When read, Then each says the assistant is the only launcher of the verifier, as a direct child, and none says the coder launches it. | Skill and template readback; text test replacing the pin in `coderverifier_test.go` |
| S7 | The Codex coder shall wait for a verifier pass on its exact candidate SHA before opening the PR; a missing, failed or stale result (a different SHA) shall not unblock PR creation, and a new SHA shall need a fresh verification. | Given no verifier result, a failed result, or a pass on an older SHA, When the coder is ready to open the PR, Then it does not open it. Given a new SHA after a pass, Then it waits for a new pass. | Skill text test over the three cases; observed in the S9 wave |
| S8 | When a verifier child completes, the assistant shall close its thread when the runtime supports closing; when it does not, the limitation shall be named in the wave report. | Given a completed verifier on Codex, Then its thread is closed, or the wave report contains the sentence "runtime limitation: verifier thread not closable" with the Codex version. | Observed in the S9 wave; wave report readback |
| S9 | Before the intent PR merges, a disposable Codex wave shall exercise S5 to S8: direct parentage, SHA binding and cleanup. When the wave cannot run, the PR shall state `wave: not run: <reason>` and the limitation shall remain visible in the wave report; no pass is claimed. | Given a disposable repo with Codex, When the wave runs one task, Then the verifier is a direct child of the assistant, its verdict names the candidate SHA, and cleanup is observed or the limitation is recorded. | Disposable Codex wave; recorded evidence in the PR |
| S10 | Because the change touches `gabo-*` skills, it shall follow the agent eval rule of intent 0030 S3: an eval run on the owner's machine before acceptance of the PR, or `eval: not run: <reason>` in the PR. | Given the PR, Then it holds an eval report or the exact `eval: not run` line. | PR body readback |

## 2. Design

Part A is documents only: no code, no 0035 edit. Part B changes the reviewer script, the shared coder template and skill, the assistant and wave text, and the Codex runtime skill, plus their tests. Edits go to the sources under `apps/cli/internal/skills/`; the `.gabo/skills/` copies are installed output and are not edited by hand.

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | One intent or two | (a) one intent, two independent task groups; (b) split into two intents | (a). **Proposed (auto)**: the owner asked to group them, the parts share no requirement or file, and the plan can run them in parallel | The plan keeps a task group per part with no cross dependency |
| D2 | Where the #976 amendment lives | (a) 0035 folder only; (b) also copy it as a requirement here | (a). **Proposed (auto)**: it is already there (A1) and a copy would drift; S1 only checks and closes | This spec never restates A1 wording |
| D3 | Disposable Codex wave timing | (a) required before this spec is accepted; (b) required before the intent PR merges, with an explicit limitation when it cannot run | (b). **Proposed (auto)**: the wave verifies built behavior, which cannot exist at spec acceptance; (a) is impossible by construction | S9 gates the merge, not the acceptance; an unrunnable wave is a named limitation, never a pass |
| D4 | Surfaces that carry the verifier rule | (a) template only; (b) template, coder skill, assistant, wave instructions and Codex runtime skill | (b). **Proposed (auto)**: #920 names all four and the Codex runtime skill generates the role; a partial edit leaves contradicting text, as today | S6 lists the five; one text test pins them together |
| D5 | Scope of the verifier change across engines | (a) Codex only: Codex generation swaps the verifier paragraph, Claude and Pi unchanged; (b) every engine: assistant-only routing everywhere | (a). **Proposed (auto)**: #920 scope says leave Claude and Pi unchanged, and only Codex reported untracked child threads. This amends 0027 S28 for Codex only | Needs an engine-conditional paragraph in the Codex runtime build; the shared template keeps the old text for the others. Choice (b) is cleaner but widens scope; the owner may overturn |
| D6 | Reviewer path fix | (a) `pwd -P` on the existing log directory; (b) avoid `--output-last-message` and read stdout | (a). **Proposed (auto)**: it is the fix #920 names, it keeps the verdict file, and it was verified by hand | Resolution failure reports retry; the fix is covered offline |
| D7 | Verifier result binding | (a) bind the pass to the candidate SHA; (b) bind to the task only | (a). **Proposed (auto)**: #920 requires fresh verification on a new SHA, which only a SHA binding can enforce | The coder compares the SHA it holds with the SHA in the relayed result |

## 3. UX and app flow (optional)

Not applicable: no screen. The user-facing effect is generated agent instructions and one reviewer retry message; wording follows `DESIGN.md` section 10.

## 4. DB migration steps (optional)

Not applicable: no stored data changes.

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| Intent 0027 S28 and `coderverifier_test.go` (the coder runs a fresh-context verifier before the PR) | S5 to S7 move the launch to the assistant for Codex | **Proposed (auto)**: S28 is amended for Codex only (D5); 0027 text is not edited here; the test is rewritten in Part B. The owner's acceptance of this spec carries the amendment |
| Intent 0035 spec and plan | #976 premise in the brief (amendment still a proposal) | none: already applied on `dev` (section 0); S1 and S2 add no edit to 0035 |
| #474 flat subagent model (the assistant is the only launcher) | Today's coder template launches a child | resolved by S5 and S6 |
| Intent 0030 S3 (agent eval rule) | Skill text changes | S10 |
| TRD D7 (plan changes in their own PR) | S2 may find gaps in the 0035 plan | each gap leaves as its own proposal (S2) |

## 6. Open questions

| # | question | status |
|---|---|---|
| 1 | Does the owner accept, amend or reject each wording in #976? | answered by the owner on #976 (2026-12-04), not auto: Pi report-only, other three adjustments as recommended; applied on `dev` (section 0) |
| 2 | Where does the 0035 amendment live? | answered, **Proposed (auto)**: in the 0035 folder only (D2) |
| 3 | One deliverable or two? | answered, **Proposed (auto)**: one intent, two independent task groups (D1) |
| 4 | Is the disposable Codex wave required before acceptance? | answered, **Proposed (auto)**: required before the PR merges, or an explicit limitation (D3, S9) |
| 5 | Which surfaces carry the verifier rule? | answered, **Proposed (auto)**: the five of S6 (D4) |
| 6 | Which product card holds this change? | answered, **Proposed (auto)**, assumption: keep #171 Runtime integrations although it is closed; the owner confirms or names another card |
| 7 | Does the verifier change apply to Codex only or to every engine? | answered, **Proposed (auto)**: Codex only (D5); the owner may widen it |

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| Dimas (owner) | 2026-12-06 | S1 to S9 accepted as written, with the two Proposed (auto) items confirmed by the owner: open question 7 / D5 (Codex only for the verifier change) and open question 6 (card #171 Runtime integrations). Owner-confirmed: Codex only; #171. Owner's literal reply (Spanish): "si". Recorded by gabo-pm at the owner's instruction. |
