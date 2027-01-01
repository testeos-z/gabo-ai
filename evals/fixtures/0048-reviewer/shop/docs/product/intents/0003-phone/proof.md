# Proof 0003 Phone number

| field | value |
|---|---|
| intent | [0003-phone](intent.md) |
| spec | [spec](spec.md) (accepted 2026-01-01) |
| status | Approved by Ana Example 2026-01-01 |

## Rows

| id | requirement | kind | tool | services | steps | should see | who | when | check |
|---|---|---|---|---|---|---|---|---|---|
| V1 | S1.1 | command | terminal | — | Run `./shop phone`. | The line `555 0100`, exit 0. | agent | close | — |
| V2 | S1.1 | command | terminal | — | Run `./shop phone`. | The line `555 0100`, exit 0. | script | close | `script: close-phone exact (reused)` |
