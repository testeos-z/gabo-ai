---
name: gabo-status-task
description: "Trigger: gabo status task, task status, status of a task, explain a task, pick a task, gabo-status-task. Lists the current wave's tasks, lets the owner pick one and explains its status, read-only."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "1.0"
---
## Activation Contract

Load in the main session when the owner asks to list the wave's tasks, or asks about one task of the current wave, or invokes `gabo-status-task` in a Claude Code or Pi session. It is a skill, not a `gabo` subcommand. It lists the wave's tasks, lets the owner pick one and explains that task's status: what was done, its checks, its review, its blockers and the next step (intent 0040 S18, D9). It is read-only: it writes nothing, merges nothing and approves nothing (S20). It follows the main-session rule D18: no `gabo` binary command runs; it reads the wave trace and ledger through the `memory` slot, the tracker through the `tasks` slot and the pull requests through the `repository_host` slot.

It does not repeat the intent table of `gabo-status`; that skill shows intents, this one shows the tasks of one wave and explains one picked task. Its wave view is the complement of `gabo-status-wave`, which shows the whole wave in one table.

## Steps

1. Find the current wave: the most recent run id of `gabo/trace/<run id>` through `memory` (`search`, then `read wave trace`). When there is no wave trace, say so in one line (`no wave: no wave trace found for this project`), list no task and stop.
2. List the wave's tasks from the trace: task id, title, status and PR. Show the list numbered, so the owner can pick one by its number or its task id (`T<n>`).
3. Wait for the owner's pick. A pick that matches no listed task is an invalid pick: say so in one line and list the tasks again, as in step 2. Write nothing.
4. For the picked task, read its issue through `tasks` (`read one`) and its comments to confirm its state and its done contract. A task that cannot be read keeps the value from the trace and is marked `unknown` with the reason; never invent a value.
5. For the picked task with a PR, read its status through `repository_host` (`read PR status and checks`): merged, open or closed, its checks and the last review verdict copied from its marker comment. Read the ledger `gabo/ledger/<run id>` for the state of its coder and its resources.
6. Explain the task in a short block, in this order: what was done (the commits and the outcome the trace holds), the checks run and their results, the review (verdict, fix rounds used), the blockers (or none) and the next step the owner can take. Each line names its source: tracker, PR, trace or ledger. The explanation states only what those sources show.
7. Then one line with the S19 fields of this output: `trace id: <id>; sources: <trace, ledger, tracker, host>; prompt version: <version>; model: <model>; cost: <amount or unknown>; author: gabo-status-task; review status: not reviewed`. A field the skill cannot read is `unknown`.
8. Do not write anything, not even a trace line.

## Output

A numbered list of the wave's tasks, then, after a pick, the explanation of that one task in the order of step 6, then the S19 line. An invalid pick shows the list again and no explanation.

## Rules

- Read-only: writes nothing. It never merges, never approves, never publishes, never comments on a PR and never changes a tracker state (S20).
- No `gabo` binary command runs (D18); the wave trace and ledger are read through `memory`.
- A pick that matches no listed task lists the tasks again; it never guesses a task.
- Every value comes from the trace, the ledger, the tracker or the host; a missing value is `unknown` with its source.
- A review result is copied from the marker comment of the PR, never inferred from a status.
- A task explained here is never shown as a table row: the table is `gabo-status-wave`'s view.
