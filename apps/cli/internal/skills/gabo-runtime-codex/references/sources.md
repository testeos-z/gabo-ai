# Sources of gabo-runtime-codex

The fact tables behind the Codex build rules: each row names a fact, what it is used for and its source (intent 0002 spec, Evidence; intent 0035 probe T2). Recheck them with `codex --version` before a build (SKILL.md, Sources).

| fact | used for | source |
|---|---|---|
| Custom agents are TOML files in `.codex/agents/` (project) or `~/.codex/agents/` (user), one agent per file; `name`, `description` and `developer_instructions` are required, and `name` is the identity, not the file name. | agent files | https://learn.chatgpt.com/docs/agent-configuration/subagents |
| Optional agent keys are `model`, `model_reasoning_effort`, `model_reasoning_summary`, `model_verbosity`, `features.*` and `skills.config`; there is no per-agent tool allowlist and no skill preload key. `sandbox_mode` and `approval_policy` in an agent file do not override the parent's configuration. | no tool list, skill line, D6 | https://learn.chatgpt.com/docs/agent-configuration/subagents |
| Skills are discovered in `.agents/skills/` of every directory from the working directory up to the repository root and in `$HOME/.agents/skills`; symlinked skill folders are followed. | catalog skills, fixed-name links, reviewer link | https://learn.chatgpt.com/docs/build-skills |
| Codex reads, per directory from the project root (typically the Git root) down to the working directory, `AGENTS.override.md`, else `AGENTS.md`, at most one file per directory, into every run; the combined size is capped by `project_doc_max_bytes` (32 KiB by default). | main-session block file | https://learn.chatgpt.com/docs/agent-configuration/agents-md |
| A TOML comment starts with `#`; a multi-line basic string `"""…"""` trims the newline right after its opening quotes and treats `\` as an escape. | `gabo-version` and `gabo-engine` comments, escaping | https://toml.io/en/v1.0.0 |

Intent 0035 probe (T2, `docs/product/intents/0035-per-engine-role-models/probes.md`, section Codex), run 2026-12-04 on codex-cli 0.173.0; the same rows are the Codex row of the native-key table in `apps/cli/internal/config/nativekeys.go`:

| fact | used for | source |
|---|---|---|
| The agent TOML keys `model` and `model_reasoning_effort` are read and applied to the spawned agent, and win over the parent's model. | team model and effort of build step 7 | https://learn.chatgpt.com/docs/agent-configuration/subagents, probes.md Codex row a |
| A project agent file loads only when the project is trusted; in an untrusted project the agent is `unknown agent_type`. | where the file takes effect | probes.md Codex row a |
| The effort values are free text, validated per model at run time (an out-of-list value is an error at the first request), so gabo checks no vocabulary. | effort value | probes.md Codex row a |
| A launch can set the model per session with `codex exec -m <model>` and `-c model_reasoning_effort=<value>`, and per spawned agent with the `spawn_agent` parameters `model` and `reasoning_effort`. Codex needs no fallback for intent 0035 S5. | per-launch channel | probes.md Codex row b |
| An unknown model name is an error at the first request or at spawn, never a fallback. | free-text model value | probes.md Codex row c |
