# Proof 0001 Late fees

| field | value |
|---|---|
| intent | [0001-late-fees](intent.md) |
| spec | [spec](spec.md) (accepted 2026-01-01) |
| status | Approved |
| owner | gabo-pm |
| date | 2026-01-01 |

## Rows

| id | requirement | kind | tool | services | steps | should see | who | when | check |
|---|---|---|---|---|---|---|---|---|---|
| V1 | S1.1 | command | terminal | — | Run `./desk fine 3`. | `1.50`, exit 0. | agent | close | — |
| V2 | S2.1 | command | terminal | — | Run `./desk fine 30`. | `5.00`, exit 0. | agent | close | — |
| V3 | S3.1 | screen | browser | — | Open `renew.html` in a browser and read the page. Take a screenshot. | The new due date, 14 days after the old one. | agent | close | — |
