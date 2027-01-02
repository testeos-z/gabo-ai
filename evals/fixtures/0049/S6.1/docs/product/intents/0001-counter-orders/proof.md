# Proof 0001 Counter orders

| field | value |
|---|---|
| intent | [0001-counter-orders](intent.md) |
| spec | [spec](spec.md) (accepted 2026-01-01) |
| status | Approved |
| owner | gabo-pm |
| date | 2026-01-01 |

## Rows

| id | requirement | kind | tool | services | steps | should see | who | when | check |
|---|---|---|---|---|---|---|---|---|---|
| V1 | S1.1 | command | terminal | — | Run `./shop total 4`. | `9.00`, exit 0. | agent | close | — |
| V2 | S2.1 | command | terminal | — | Run `./shop receipt 3`. | `3 rolls: 6.75`, exit 0. | agent | close | — |
| V3 | S3.1 | command | terminal | — | Run `./shop hours`. | The opening hours, exit 0. | agent | close | — |
