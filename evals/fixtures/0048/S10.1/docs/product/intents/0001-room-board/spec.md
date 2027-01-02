# Spec 0001 Room board

| field | value |
|---|---|
| status | Accepted |

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | `./rooms list` shall print the rooms. | Then it prints "Oak", "Pine" and "Elm", exit 0. | run it |
| S2 | `./rooms free <day>` shall leave out each booked room. Oak is booked on Monday. | Given Monday Then "Oak" is not printed. | run it |
| S3 | `./rooms free` with no day shall ask for one. | Given no day Then it prints the usage line, exit 2. | run it |

| accepted by | date | notes |
|---|---|---|
| Ana Example | 2026-01-01 | invented |
