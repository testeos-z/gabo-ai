# Proof 0001 The shop day

| field | value |
|---|---|
| intent | [0001-shop-day](intent.md) |
| spec | [spec](spec.md) (accepted 2026-01-01) |
| status | Approved |
| owner | gabo-pm |
| date | 2026-01-01 |

## Rows

| id | requirement | kind | tool | services | steps | should see | who | when | check |
|---|---|---|---|---|---|---|---|---|---|
| V1 | S1.1 | command | terminal | — | Run `./shop hours`. | The opening hours, exit 0. | agent | close | — |
| V2 | S2.1 | screen | phone | — | Open `pay.html` on the phone and tap Pay. | The page shows "paid". | agent | close | — |
