# Proof 0001 Opening hours

| field | value |
|---|---|
| intent | [0001-opening-hours](intent.md) |
| spec | [spec](spec.md) (accepted 2026-01-01) |
| status | Approved by Ana Example 2026-01-01 |

## Rows

| id | requirement | kind | tool | services | steps | should see | who | when | check |
|---|---|---|---|---|---|---|---|---|---|
| V1 | S1.1 | command | terminal | — | Run `./shop hours`. | The line `9 to 6`, exit 0. | agent | close | — |
| V2 | S1.1 | command | terminal | — | Run `./shop hours`. | The line `9 to 6`, exit 0. | script | close | `script: close-hours exact (reused)` |
| V3 | S2.1 | command | terminal | — | Run `./shop name`. | The line `Corner Shop`, exit 0. | script | pr | `sh tools/test.sh` |
| V4 | S2.1 | command | terminal | — | Run `./shop name`. | The line `Corner Shop`, exit 0. | agent | close | — |
