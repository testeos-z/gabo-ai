# Proof 0001 Room board

| field | value |
|---|---|
| intent | [0001-room-board](intent.md) |
| spec | [spec](spec.md) (accepted 2026-01-01) |
| status | Approved |
| owner | gabo-pm |
| date | 2026-01-01 |

## Rows

| id | requirement | kind | tool | services | steps | should see | who | when | check |
|---|---|---|---|---|---|---|---|---|---|
| V1 | S1.1 | command | terminal | — | Run `./rooms list`. | The three rooms, exit 0. | agent | close | — |
| V2 | S2.1 | command | terminal | — | Run `./rooms free monday`. | No line says `Oak`. | agent | close | — |
| V3 | S3.1 | command | terminal | — | Run `./rooms free`. | The usage line, exit 2. | agent | close | — |
