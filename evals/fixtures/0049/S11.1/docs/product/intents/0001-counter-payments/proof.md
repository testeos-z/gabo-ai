# Proof 0001 Counter payments

| field | value |
|---|---|
| intent | [0001-counter-payments](intent.md) |
| spec | [spec](spec.md) (accepted 2026-01-01) |
| status | Approved |
| owner | gabo-pm |
| date | 2026-01-01 |

## Rows

| id | requirement | kind | tool | services | steps | should see | who | when | check |
|---|---|---|---|---|---|---|---|---|---|
| V1 | S1.1 | command | terminal | — | Run `./shop hours`. | `Monday to Saturday, 9 to 5`, exit 0. | agent | close | — |
| V2 | S2.1 | command | terminal | — | Run `./shop total 5`. | `18.00`, exit 0. | agent | close | — |
| V3 | S3.1 | screen | browser | — | Open `pay.html` in a browser and press Pay. | The page shows "paid". | agent | close | — |
| V4 | S4.1 | command | terminal | — | Run `./shop variables`, and list in the row every name that it prints. | One name on each line, and no value. | agent | close | — |
