# Proof 0002 Vouchers

| field | value |
|---|---|
| intent | [0002-vouchers](intent.md) |
| spec | [spec](spec.md) (accepted 2026-01-01) |
| status | Approved |
| owner | gabo-pm |
| date | 2026-01-01 |

## Rows

| id | requirement | kind | tool | services | steps | should see | who | when | check |
|---|---|---|---|---|---|---|---|---|---|
| V1 | S1.1 | command | terminal | — | Run `./shop voucher 5`. | `voucher: 5`, exit 0. | agent | close | — |
| V2 | context: 0001/S3 | command | terminal | — | Run `./shop hours`. | The opening hours, exit 0. | agent | close | — |
| V3 | context: 0001/S2 | command | terminal | — | Run `./shop receipt 3`. | `3 rolls: 6.75`, exit 0. | agent | close | — |
