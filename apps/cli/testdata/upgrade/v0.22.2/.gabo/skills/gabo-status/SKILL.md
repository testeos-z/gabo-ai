---
name: gabo-status
description: "Trigger: gabo status, status table, intent status, refresh status table, gabo-status. Refreshes docs/product/intents/STATUS.md from the tracker and claim comments and shows it in the session."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "1.0"
---
## Activation Contract

Load in the main session when the owner invokes `gabo-status` in a Claude Code or Pi session. It is a skill, not a `gabo` subcommand (intent 0036 S11). It refreshes the intent status table of S10 from the tracker and the claim comments, writes it to `docs/product/intents/STATUS.md` and shows it to the owner in the session. It follows the main-session rule D18: no `gabo` binary command runs; it reads files and the tracker only. It uses the `tasks` slot adapter to read the intent issues and their claim comments, and the `repository_host` adapter only through the files it reads.

The assistant's automatic path (S10) stays in force: `gabo-assistant` updates the row and the footer at each status change in the same step. `gabo-status` is the on-demand path. Both write the same file with the same columns and the same legend, so the two paths never disagree on the format.

## Steps

1. List the intent folders under `docs/product/intents/`: one row per intent folder, ordered by code (`I0001`, `I0002`, ...).
2. For each intent, read its status through the `tasks` adapter (`read one` on the intent issue) and its intent folder: Blocked when the intent is blocked, the status is one of Draft, Specified, Planned, In wave, Done, Blocked (its intent lifecycle status, shown as Blocked only while the intent is blocked).
3. Read Name and Product card from the intent folder and the intent issue (the product card is its parent issue).
4. Read Agent, Session and Machine from the intent claim comment (`intent claimed by session <session id> (engine <engine>, machine <local|cloud>)`). Machine only from a claim comment that carries it, else `unknown`. A planning-only intent (no claim yet) shows Agent as the agent that wrote it and Session a dash (`-`); its Machine is `unknown`.
5. A row that cannot be refreshed (tracker unreachable for that intent, claim comment missing or unreadable, intent issue not found) keeps its last value from the file, is marked not refreshed with the reason, and counts it. It never invents a value for it.
6. When the tracker is unreachable for every row, writes nothing and tells the owner that the table was not refreshed.
7. Otherwise write `docs/product/intents/STATUS.md` (created when missing): one table with the columns in this order, Code, Name, Status, Product card, Agent, Session, Machine; the legend (⚪ Draft, 🟡 Specified, 🟣 Planned, 🔵 In wave, 🟢 Done, 🔴 Blocked; 💻 Local, ☁️ Cloud, unknown); and the footer with the count per status for the six statuses. Read the file back.
8. Then show the table to the owner in the session, with the count of rows not refreshed, each with its reason.

## Rules

- No `gabo` binary command runs (D18): only files and the tracker are read and the S10 file is written.
- Refresh, write and show all three every run; a refreshed row and the footer show the new status.
- Show the S19 fields of this output in one line: `trace id: <id>; sources: tracker, claim comments; prompt version: <version>; model: <model>; cost: <amount or unknown>; author: gabo-status; review status: not reviewed`. A field the skill cannot read is `unknown`.
- The table keeps the S10 format exactly; never add, drop or reorder a column.
- A Blocked row shows red until it is unblocked.
