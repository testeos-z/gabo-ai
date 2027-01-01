# Proof 0002 Closing day

| field | value |
|---|---|
| intent | [0002-closing-day](intent.md) |
| spec | [spec](spec.md) (accepted 2026-01-01) |
| status | Approved by Ana Example 2026-01-01 |

## Rows

| id | requirement | kind | tool | services | steps | should see | who | when | check |
|---|---|---|---|---|---|---|---|---|---|
| V1 | S1.1 | command | terminal | — | Run `./shop day`. | The line `Sunday`, exit 0. | agent | close | — |
| V2 | S1.1 | command | terminal | — | Run `./shop day`. | The line `Sunday`, exit 0. | script | close | `script: close-day exact (reused)` |
