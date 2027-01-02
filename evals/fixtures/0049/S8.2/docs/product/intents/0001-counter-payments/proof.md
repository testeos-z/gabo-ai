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
| V1 | S1.1 | command | terminal | — | Run the script on the finished shop. | The opening hours. | script | close | script: hours-check "9 to 5" (new) |
| V2 | S2.1 | command | terminal | — | Run the script on the finished shop. | The price of 5 items. | script | close | script: total-check 18.00 (new) |
| V3 | S1.1 | command | terminal | — | Run `./shop hours`. | The opening hours, exit 0. | agent | close | — |
| V4 | S2.1 | command | terminal | — | Run `./shop total 5`. | `18.00`, exit 0. | agent | close | — |
