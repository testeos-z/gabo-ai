# Probes 0035 Per-engine role models

Probe notes for spec S12. Each engine has its own section, written by its own probe task, so sections merge without conflict. A finding that contradicts the spec opens a plan change (J6); it never edits the spec.

## Claude

Probed 2026-12-04 with Claude Code 2.1.336 (`claude --version`). Sources: the documentation page https://code.claude.com/docs/en/sub-agents (fetched 2026-12-04) and runs in `mktemp -d` scratch projects (a git repo with one `.claude/agents/probe.md`; `claude -p ... --model haiku --output-format json`, with the main session on Haiku so a subagent model change shows in `modelUsage`).

| row | question | finding | source |
|---|---|---|---|
| a | Native model key of the `.claude/agents` file | Frontmatter key `model`. Values: aliases `sonnet`, `opus`, `haiku`, `fable`; a full model ID that `--model` accepts (for example `claude-opus-5-5`); or `inherit`. Omitted: the subagent model order applies. | Docs, "Supported frontmatter fields" and "Choose a model". Run: `model: sonnet` with the main session on Haiku gave `modelUsage` with both `claude-haiku-5-5` and `claude-sonnet-5-5`. |
| b | Per-launch model channel | Yes. The Agent tool takes a `model` parameter and an `effort` parameter (on a non-fork subagent). The `model` parameter takes an alias only, not a full model ID and not `inherit`. Precedence: the per-invocation `model` parameter, then the `model` field of the definition, then `CLAUDE_CODE_SUBAGENT_MODEL`, then the main conversation model. The parameter is chosen by the calling Claude from the launch prompt; no CLI flag sets it. | Docs, "Choose a model" (order of sources). Run: with the prompt asking for `model: haiku` and `effort: high`, the recorded Agent tool_use input was `{"subagent_type":"probe","model":"haiku","effort":"high",...}` and the call was accepted. |
| c | Accepted effort values and the key | Frontmatter key `effort`. Values `low`, `medium`, `high`, `xhigh`, `max`; the levels available depend on the model. The field overrides the session effort; the per-invocation Agent `effort` parameter (Claude Code 2.1.292 or later) overrides the field; the `CLAUDE_CODE_EFFORT_LEVEL` environment variable beats both. A value outside the list (`ultra`) was accepted without an error or a warning at launch, and `claude plugin validate .claude/agents` passed, so gabo must validate the vocabulary itself. | Docs, "Supported frontmatter fields" and "Choose an effort level"; `claude --help` (`--effort`: low, medium, high, xhigh, max). Run: `effort: ultra` with `model: sonnet` ran on Sonnet, no error. |
| d | Unknown model name | Error, no fallback. The subagent ends with `Agent terminated early due to an API error: There's an issue with the selected model (bogus-model-xyz). It may not exist or you may not have access to it. (error type model_not_found, HTTP 404 ...)` and the model sent to the API is the literal unknown name. The session printed `[claude-code:unrecognized_model]` on stderr. The parent session continues and reports the failure. | Run: `model: bogus-model-xyz`; `modelUsage` held only the main Haiku model, so no other model served the subagent. |

### Implications for the plan

- The spec design for Claude holds (D3 team value in the file through `model`, user value at launch). No contradiction found, so no plan change is opened.
- Spec open questions 3 and 5 for Claude: a per-launch channel exists (row b) and effort has a native key (row c); the "effort key unverified" remark in the spec is now verified for Claude.
- For T9 and T14: the per-launch `model` parameter takes an alias only. A user-layer value that is a full model ID cannot go through that parameter; T14 should pass aliases there and treat a full ID as "not applied at launch" with the S5 warning, or the owner can decide in a plan change whether to support it. Because the definition's `model` field beats `CLAUDE_CODE_SUBAGENT_MODEL`, that environment variable cannot carry a user value while the agent file holds a team value.
- A typo in a model name fails at launch with `model_not_found` (row d), which matches D8 and intent 0026 S2.
