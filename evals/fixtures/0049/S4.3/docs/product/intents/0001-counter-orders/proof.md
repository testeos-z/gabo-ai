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
| V1 | S1.1 | screen | browser | — | Open the payment page and press Pay. | The page shows "paid". | agent | close | — |
| V2 | S2.1 | command | terminal | — | Run `./shop hours`. | The opening hours, exit 0. | agent | close | — |
| V3 | S3.1 | command | terminal | — | Run `./shop total 3 --member`. | `6.08`, exit 0. | agent | close | — |
