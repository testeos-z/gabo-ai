## Launch Models (intent 0035 S5, D3, D8, A1; intent 0047 S7, D5)

A user-layer model never changes a committed agent file: the agent file still carries the team value of `gabo.yaml`, and the cycle passes the resolved value at launch, through the per-launch channel of the session engine.

The model comes from `gabo models resolve <id> --engine <e> [--tier <t>]`, run from the main checkout, before every launch. It prints one line, with the warnings on stderr:

| printed line | what the cycle does |
|---|---|
| `<model> launch` | pass `<model>` through the engine's launch channel (table below) |
| `<model> file` | the engine's file already carries the team model; launch with no override |
| `session` | launch with no override: the agent inherits the main session's model |
| `not applied: <reason>` | launch with no override; record each `not applied: <reason>` line in the task's ledger entry |

The effort and the provider are not models and are read apart: `gabo config show effort.<engine>.coder` and `gabo config show provider.<engine>.coder`, run from the main checkout so the `gabo.local.yaml` and global user layers are read; the value is the second column of each line. A key that reads empty or `default` adds nothing to the launch.

| engine | channel for a resolved model |
|---|---|
| `claude` | the Agent tool `model` parameter, alias only (`sonnet`, `opus`, `haiku`, `fable`), and the Agent tool `effort` parameter (`low`, `medium`, `high`, `xhigh`, `max`); a full model ID is not applied: `gabo models resolve` prints `not applied: claude launches take aliases only, not <model>` and the launch has no override |
| `codex` | `codex exec -m <model>` and `-c model_reasoning_effort=<value>`, or the `model` and `reasoning_effort` parameters of `spawn_agent` when the coder is spawned as an agent; Codex has no S5 fallback, so a resolved model is always applied |
| `opencode` | `opencode run --agent <agent> --model provider/model#variant`: join the provider from `provider.opencode.coder` when the model has no `/`, and the effort is appended as `#<effort>` unless the model already carries a `#`; a primary or all-mode agent only, read from the `mode` of the agent file; a subagent-mode agent is not used by `opencode run --agent`, so the launch has no override and the cycle records the reason `subagent-mode agent` |
| `pi` | Pi has no per-launch model channel: `gabo models resolve` prints `not applied: pi has no per-launch model channel`, and the launch has no override; set the model in your Pi profile |

An engine without a channel launches on the team value that its file carries. The resolver prints the reason on the `not applied` line, and a warning on stderr is passed on in the form the command prints it.

Gabo checks no model name against the subscription (D8): a launch the engine refuses for its model (Claude `model_not_found`, Codex `not supported`, OpenCode `Model unavailable`) stops that task as BLOCKED with the engine's error text on its ledger line, and the cycle tries no other model, neither the team value nor another alias.
