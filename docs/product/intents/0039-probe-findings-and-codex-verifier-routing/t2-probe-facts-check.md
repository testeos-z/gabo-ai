# T2 probe-facts check of #976 against 0035 T9 to T18

Command run: `grep -n -i` over `docs/product/intents/0035-per-engine-role-models/plan.md` and `spec.md` (A1 included), one pattern per #976 fact. Result per fact:

| #976 fact | 0035 location | result |
|---|---|---|
| Pi accepts model and thinking in frontmatter; owner keeps Pi report-only | T12, A1.1, D5 | covered |
| OpenCode value is provider/model with optional #variant; effort is the variant | T11, T13, T15, A1.4 | covered |
| OpenCode bare name silently drops the agent | T13 (reject bare name) | covered |
| OpenCode unknown model is silently ignored; gabo check cannot verify model names offline | none (T13 checks form only, T18 silent) | **gap 2** |
| OpenCode per-launch --model only for primary or all-mode agents | T14, T15, A1.4 | covered |
| Claude per-launch model is alias-only | T14, T15, A1.2 | covered |
| Claude full model ID is not applied at launch | T14, T15, A1.2 | covered in T14/T15; not in T16 |
| Claude effort vocabulary low..max validated by gabo | T13, A1.2 | covered |
| Codex -m and -c model_reasoning_effort channel; no S5 fallback | T10, T14, A1.3 | covered |
| Codex project agent files load only in a trusted project | T10, spec section 4 note | covered |
| T16 "read default" sentence for unset and not-applied values | T16 (names Pi and no-channel fallback only) | **gap 1 (known)** |

## Gap 1 (T16)

T16 omits the Claude full-model-ID fallback and the OpenCode subagent-mode fallback that A1.2 and A1.4 leave unapplied. Proposed sentence: "unset and not-applied values (Pi, no-channel fallback, Claude full model ID, OpenCode subagent-mode agent) read default". Own plan-change proposal, see the issue linked in the PR.

## Gap 2 (T18)

No row states that an unknown OpenCode model name is silently ignored and that gabo check validates only the provider/model form. Proposed sentence for T18 docs: "For OpenCode an unknown model name in the agent file is silently ignored and the session default model runs; gabo check validates the provider/model#variant form only, not that the model exists." Own plan-change proposal, see the issue linked in the PR.

The 0035 plan and spec are unchanged in this PR.
