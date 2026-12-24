---
name: gabo-status-setting
description: "Trigger: gabo setting status, engine setup status, is gabo configured, gabo-status-setting. Runs gabo status and shows whether gabo is configured on each engine; gabo-status shows intent progress."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "1.0"
---
## Activation Contract

Load in the main session when the owner asks whether gabo is configured on each engine, or invokes `gabo-status-setting` in a Claude Code, Codex, OpenCode or Pi session. It is a skill, not a gabo subcommand. It runs one read-only command, the status command of the gabo binary: `gabo status`.

It differs from `gabo-status`: `gabo-status` shows the progress of the intents from the tracker; `gabo-status-setting` shows whether gabo is configured on each engine, and which of its pieces are present, stale, edited or missing.

## Steps

1. Run `gabo status` from the project root.
2. Show the owner the output of that command exactly as printed: every row, every `next:` line and the exit code.
3. Add the S19 line below the output.

## Rules

- Tell the agent to copy the output unchanged. Give no summary, no diagnosis and no fix of its own: the output already names what is missing, and its `next:` line names the step.
- Run no other command. The only gabo command this skill runs is the status command.
- Write nothing: no file, no tracker comment, no git operation.
- If the status command cannot run on this machine (gabo not installed), say so and stop. Do not install, update or reconfigure gabo.
- The S19 line reads: `trace id: <id>; sources: gabo status output; prompt version: <version>; model: <model>; cost: <amount or unknown>; author: gabo-status-setting; review status: not reviewed`. A field the skill cannot read is `unknown`.
