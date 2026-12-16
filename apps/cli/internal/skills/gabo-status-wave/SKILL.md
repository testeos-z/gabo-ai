---
name: gabo-status-wave
description: "Trigger: gabo status wave, wave status, how is the wave going, status of the wave, gabo-status-wave. Prints one table of the current wave's tasks and one paragraph on how the wave is going, read-only."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "1.0"
---
## Activation Contract

Load in the main session when the owner asks how the current wave is going, or invokes `gabo-status-wave` in a Claude Code or Pi session. It is a skill, not a `gabo` subcommand. It prints one table of the wave's tasks and one paragraph on how the wave is going (intent 0040 S17, D9). It is read-only: it writes nothing, merges nothing and approves nothing (S20). It follows the main-session rule D18: no `gabo` binary command runs; it reads the wave trace and ledger through the `memory` slot, the tracker through the `tasks` slot and the pull requests through the `repository_host` slot.

It does not repeat the intent table of `gabo-status`; that skill shows intents, this one shows the tasks of one wave. Its task view is the complement of `gabo-status-task`, which explains one picked task.

## Steps

1. Find the current wave: the most recent run id of `gabo/trace/<run id>` through `memory` (`search`, then `read wave trace`). When there is no wave trace, say so in one line (`no wave: no wave trace found for this project`), show no table and no paragraph, and stop. Both a running and a closed wave are shown the same way: a closed wave is shown like a running one, and its wave report counts as the wave.
2. Read the wave's tasks from the trace: task id, status, PR, last verdict, fix rounds, profile. Read the ledger `gabo/ledger/<run id>` for the coder handles and the state of each resource.
3. For each task, read its issue through `tasks` (`read one`) to confirm its state. A task that cannot be read keeps the value from the trace and is marked `unknown` with the reason; never invent a value.
4. For each task with a PR, read its status through `repository_host` (`read PR status and checks`): merged, open or closed, and the last review verdict from its marker comment.
5. Print the table, then the paragraph, then the S19 line. Do not write anything, not even a trace line.

## Output

One table, in this column order:

| Task | Profile | State | PR | Review result |
|---|---|---|---|---|
| T<n> (#<issue>) | <profile or unknown> | <DONE, HANDED, BLOCKED, running or unknown> | #<pr> or - | <clean, blocking, error, skipped, merged or unknown> |

Then one paragraph that says how the wave is going: how many tasks are done, which are running, which are blocked and why, which review rounds are open, and the next step the owner can take. The paragraph states only what the table shows. It names the wave id and the run id.

Then one line with the S19 fields of this output: `trace id: <id>; sources: <trace, ledger, tracker, host>; prompt version: <version>; model: <model>; cost: <amount or unknown>; author: gabo-status-wave; review status: not reviewed`. A field the skill cannot read is `unknown`.

## Rules

- Read-only: writes nothing. It never merges, never approves, never publishes, never comments on a PR and never changes a tracker state (S20).
- No `gabo` binary command runs (D18); the wave trace and ledger are read through `memory`.
- One table and one paragraph for a running or closed wave; a wave with no trace says so and shows neither.
- The table keeps the column order above; never add, drop or reorder a column.
- Every value comes from the trace, the ledger, the tracker or the host; a missing value is `unknown` with its source.
- A review result is copied from the marker comment of the PR, never inferred from a status.
