# Spec 0001 Late fees

| field | value |
|---|---|
| status | Accepted |

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | `./desk fine <days>` shall charge 0.50 for each day late. | Given 3 days Then it prints "1.50", exit 0. | run it |
| S2 | The late fee shall never be more than 5.00. | Given 30 days Then it prints "5.00", exit 0. | run it |
| S3 | `renew.html` shall show the new due date. | Given the page is open Then it shows a date 14 days after the old one. | open it |

| accepted by | date | notes |
|---|---|---|
| Ana Example | 2026-01-01 | invented |
