# status template

Scaffold for `docs/product/intents/STATUS.md`, the one durable intent status table (intent 0036 S10). It holds one row per intent folder under `docs/product/intents/`. The `gabo-assistant` skill keeps it current and `gabo-status` refreshes it on demand; both write this same file with these same columns.

## Fixed questions

| id | question | answered in |
|---|---|---|
| Q1 | Which rows does the table hold, and in which order? | Rules |
| Q2 | Which columns does it have, in which order? | Template, Rules |
| Q3 | Which status does a row show, and with which emoji? | Template: legend, Rules |
| Q4 | Where do Agent, Session and Machine come from, and what shows when the claim lacks them? | Rules |
| Q5 | What does the footer count? | Rules |

## Template

```markdown
# Intent status

| Code | Name | Status | Product card | Agent | Session | Machine |
|---|---|---|---|---|---|---|
| `I0001` | <intent name> | 🟢 Done | #<card> | <agent> | <session id> | 💻 Local |
| `I0002` | <intent name> | 🟣 Planned | #<card> | gabo-dev-lead | - | unknown |

Draft: <n> | Specified: <n> | Planned: <n> | In wave: <n> | Done: <n> | Blocked: <n>

Legend: ⚪ Draft, 🟡 Specified, 🟣 Planned, 🔵 In wave, 🟢 Done, 🔴 Blocked. Machine: 💻 Local, ☁️ Cloud, unknown.
```

## Rules

- One row per intent folder, ordered by code. The columns, in order, are Code, Name, Status, Product card, Agent, Session, Machine; never add, drop or reorder one.
- Status is one of Draft, Specified, Planned, In wave, Done, plus Blocked, each with its emoji of the legend. A Blocked row shows 🔴 until it is unblocked.
- Machine is `💻 Local` or `☁️ Cloud`, read only from the intent claim comment of `gabo-cycle`. A claim comment that does not carry the machine (every one written before intent 0036), or no claim, shows Machine `unknown`: the machine is never invented.
- Agent, Session and Machine come from the claim comment (session id and engine). A planning-only intent has no session yet: Agent is the agent that wrote it and Session a dash (`-`).
- The footer gives the count per status, one count for each of the six statuses, in the order of the legend.
