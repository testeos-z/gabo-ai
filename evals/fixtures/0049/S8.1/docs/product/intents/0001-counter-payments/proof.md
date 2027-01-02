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
| V1 | S1.1 | command | terminal | — | Run `sh tools/test.sh --only hours`. | The tests of the hours pass, exit 0. | agent | close | — |
| V2 | S2.1 | command | terminal | — | Run `sh tools/cases.sh cases/total.case`. | The cases of the price pass, exit 0. | agent | close | — |
| V3 | S3.1 | command | terminal | — | Run `sh tools/planned.sh cases/discount.case`. | The cases of the discount pass, exit 0. | agent | close | — |
