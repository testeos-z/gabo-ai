# Plan 0039 Probe findings and Codex verifier routing

| field | value |
|---|---|
| intent | [0039-probe-findings-and-codex-verifier-routing](intent.md) |
| spec | [spec](spec.md) |
| status | Draft |
| owner | gabo-dev-lead |
| date | 2026-12-06 |

Spec accepted by the owner on 2026-12-06 (section 7). Mode is `auto`: the fixed-question answers below are **Proposed (auto)** and carry one line of reason in the section they answer.

## Steps

1. Part A (S1, S2), documents and tracker only: T1 closes #976 against amendment A1; T2 runs the probe-facts check and opens a separate proposal for each gap. Independent of Part B; **Proposed (auto)**: no code, so no order is forced.
2. Part B reviewer (S3, S4): T3 fixes `review-head.sh` with an offline regression, then T4 checks setup and regeneration keep it.
3. Part B verifier routing (S5 to S8): T5 changes Codex generation only, T6 aligns the five surfaces and thread cleanup, T7 adds the SHA-bound wait. A chain because T5, T6 and T7 edit the same Codex coder text.
4. T8 (S10) records the agent eval or its `not run` reason once the skill text is final.
5. T9 (S9) runs the disposable Codex wave last and gates the merge of the intent PR (D3). Part A does not gate it.
6. `gabo check` update: none needed (S4 only confirms `gabo check` passes; no new rule). **Proposed (auto)**: the change adds no config key or file shape.

Edit surfaces: sources under `apps/cli/internal/skills/` only. The `.gabo/skills/` copies and the generated `.codex/agents/*.toml` are installed output and are not edited by hand.

Human-only paths: `review.human_only_paths` in `gabo.yaml` lists `.github/`, `AGENTS.md`, `CLAUDE.md`, `gabo.yaml`, `.claude/`, `.codex/`, `.agents/`, `.pi/`, `.opencode/`, `opencode.json` and `opencode.jsonc`. The source paths under `apps/cli/internal/skills/` are not on that list, so T3 to T7 are not human-only; a coder that finds a needed change in a listed path (for example a generated `.codex/` file) stops and reports it. T8 and T9 touch the PR body and a disposable repo only.

## Tasks

Task ids are local to the intent. `depends_on` and `unblocks` mirror each other; `—` means none.

| id | title | spec refs | depends_on | unblocks | acceptance | size |
|---|---|---|---|---|---|---|
| T1 | Close #976 pointing at 0035 amendment A1 | S1, D2 | — | — | Check first: the intent PR diff lists no path under docs/product/intents/0035-per-engine-role-models/; #976 is closed and its last comment links spec 0035 amendment A1 and the owner's 2026-12-04 decision and says the Pi write proposed in its body was not adopted. Tracker read-back shown. | S |
| T2 | Probe-facts check of #976 against the 0035 T9 to T18 rows and one proposal per gap | S2 | — | — | Check first: grep of each #976 probe fact against the 0035 plan rows is recorded in the PR; the known T16 gap (Claude full model ID and OpenCode subagent-mode agent missing from the "read default" sentence) leaves as its own plan-change proposal (issue, branch, PR touching only docs/product) with the exact sentence "unset and not-applied values (Pi, no-channel fallback, Claude full model ID, OpenCode subagent-mode agent) read default"; the 0035 plan is unchanged in this intent's PR; other facts found or listed as gaps with proposed sentences. | S |
| T3 | Reviewer Codex branch resolves the log directory with pwd -P | S3, S4, D6 | — | T4 | Test first: an offline shell regression in apps/cli/internal/skills/gabo-reviewer/scripts/tests/ (Codex stub from stubs.sh) fails until, with a log directory reached through a symlinked home, the --output-last-message argument starts with the physical path and ends with codex-last-message.md, and with a log directory that cannot be entered the script reports retry and never calls Codex. Fix in apps/cli/internal/skills/gabo-reviewer/scripts/review-head.sh (line ~885) using cd -- "$logs" && pwd -P. | S |
| T4 | Setup and regeneration keep the fixed reviewer and the Codex launcher | S4 | T3 | T9 | Check first: in a disposable repo gabo setup then a regeneration for Codex leave the installed review-head.sh equal to the source and the generated Codex roles still call $HOME/.agents/skills/gabo-reviewer/scripts/reviewer.sh; gabo check passes; a Go or shell test pins the launcher line. Evidence recorded in the PR. Scratch removed by the parent. | S |
| T5 | Codex coder generation drops the verifier launch and returns the five items | S5, D5 | — | T6, T7 | Test first: a generation test with a golden Codex file fails until the generated .codex/agents/gabo-coder.toml has no line instructing the launch of a verifier or any agent and its return list holds task, worktree, exact candidate SHA, acceptance criteria and check evidence; the engine-conditional paragraph lives in the Codex runtime build under apps/cli/internal/skills/ (not in the shared template); Claude and Pi coder files are byte-identical to the output of origin/dev (differential check in a scratch copy of the base commit). The coder still runs the reviewer script itself. | M |
| T6 | Assistant alone launches and relays the verifier; five surfaces agree; thread closed | S6, S8, D4 | T5 | T7 | Test first: a text test replacing the pin in apps/cli/internal/skills/gabo-coder/coderverifier_test.go fails until the source template (gabo-agent-templates/agents/gabo-coder.md Codex variant), gabo-coder, gabo-assistant, gabo-cycle and gabo-runtime-codex sources each say the assistant is the only launcher of the verifier, as a direct child, relaying its result to the coder, and none says the coder launches it; the assistant text closes the verifier thread when the runtime supports it and otherwise puts "runtime limitation: verifier thread not closable" with the Codex version in the wave report; Claude and Pi text unchanged. | M |
| T7 | Coder waits for a verifier pass on its exact candidate SHA | S7, D7 | T5, T6 | T8 | Test first: a skill text test over three cases fails until the Codex coder instructions state it does not open the PR with no verifier result, with a failed result, or with a pass on a different SHA, and that a new SHA needs a fresh pass; the relayed result names the SHA the coder compares with its own. | S |
| T8 | Agent eval rule for the changed gabo skills | S10 | T7 | T9 | Check first: the PR body holds an eval report from a run on the owner's machine (intent 0030 S3) or the exact line "eval: not run: <reason>"; no pass is claimed without a run. Part A tasks have no skill change. | S |
| T9 | Disposable Codex wave exercises S5 to S8 (gates the merge) | S9, S5, S6, S7, S8 | T4, T8 | — | Check: in a disposable repo with Codex, one task wave shows the verifier is a direct child of the assistant, its verdict names the candidate SHA, a stale or failed result blocks PR creation, and the thread is closed or "runtime limitation: verifier thread not closable" is in the wave report; evidence recorded in the PR; when the wave cannot run the PR states "wave: not run: <reason>" and no pass is claimed. Runs last; the intent PR does not merge before it. | M |

## Risks to the plan

| risk | impact | mitigation |
|---|---|---|
| D5 keeps the shared template for Claude and Pi while Codex swaps one paragraph, so a later edit may drift the two | T5, T6 | T5 differential check against the base output; the T6 text test pins the five surfaces together |
| The disposable Codex wave cannot run in the available environment | T9, merge | S9 names the fallback: `wave: not run: <reason>` and a visible limitation, never a pass |
| Eval needs the owner's machine | T8 | S10 fallback line `eval: not run: <reason>` |
| T2 finds more gaps than the known T16 one | T2 | each gap is its own proposal (TRD D7); none edits the 0035 plan here |
| Skill text changes invalidate the installed `.gabo/skills` copies | T6, T7 | copies regenerate through setup; no hand edit (edit surfaces) |

## Open questions

1. Owner confirmation that card #171 (closed) still holds this intent (answered in spec section 7 as #171; the owner may name another) (owner).
