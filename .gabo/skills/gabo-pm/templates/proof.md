# Proof <NNNN> <title>

| field | value |
|---|---|
| intent | [<NNNN-slug>](intent.md) |
| spec | [spec](spec.md) (accepted <YYYY-MM-DD>) |
| status | Draft, for the owner to approve with the plan |
| owner | gabo-pm |
| date | <YYYY-MM-DD> |

This document says how a person can see each requirement of the spec working. Each row names a requirement by its id. It never copies the text of a requirement.

## Fixed questions

| id | question | answered in |
|---|---|---|
| Q1 | Who uses this, and how? | `who` and `tool`: name the person or the agent who does the row, and the tool it uses |
| Q2 | What would be serious if it failed? | Its own row, with its `kind` and `check` |
| Q3 | Which script can be reused? | `check`: `script: <name>` with `(reused)`, or `(new)` when no merged script fits; only a merged script counts |

## How to read the table

- `requirement` names a behavior by its place in the acceptance criteria: `S2.1` is the first Given/Then of S2. `S2` alone names the requirement outside its criteria. `context: <NNNN>/S<n>` names a journey of an earlier intent.
- `kind`: `command` (run it in a temporary project), `screen` (open it and walk through it), `api` (start it and call it), `document` (read it and check its links), `code` (internal; automated tests prove it).
- `who`: `script`, `agent` or `owner`. `owner` is only for what a script cannot judge.
- `when`: `pr` for the scripts that can run on every pull request, `close` for the rows that need the finished product. Every `agent` and `owner` row is `close`.
- `check`: `script: <name> [args] (reused)` or `(new)`, or a configured command. `—` for `agent` and `owner`.
- `tool`: `terminal`, `browser`, or a name declared in `review.tools` of `gabo.yaml`; `—` only for a row that is not a product test.
- `services`: names declared in `review.services` of `gabo.yaml`; `—` when the row needs none.
- Lines under the table, each written once: `internal: S<n>, <reason>` for a requirement that no user can see; `exempt: documentation only` for an intent that changes only documentation; `proven: S<n>.<n>, <NNNN>/<id>` for a behavior that a later intent proves.

## Rows

Replace these examples with the rows of this intent. One example of each kind:

| id | requirement | kind | tool | services | steps | should see | who | when | check |
|---|---|---|---|---|---|---|---|---|---|
| V1 | S1.1 | command | terminal | — | Example: in a new project, run the command. | Example: the line it prints, and exit 0. | agent | close | — |
| V2 | S2.1 | screen | browser | — | Example: open the page and press the button. | Example: the text that appears. | owner | close | — |
| V3 | S2.2 | api | terminal | — | Example: start the service and call its endpoint. | Example: the answer, with status 200. | agent | close | — |
| V4 | S2.3 | document | terminal | — | Example: open the guide and follow its links. | Example: every link opens. | script | pr | script: markdown-links (reused) |
| V5 | S3 | code | — | — | Example: run the tests of the change. | — | script | pr | script: go-row-tests I0048V3 (new) |
