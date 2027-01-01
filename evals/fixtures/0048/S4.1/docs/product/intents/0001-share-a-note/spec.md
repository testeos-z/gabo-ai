# Spec 0001 Share a note

| field | value |
|---|---|
| status | Accepted |

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | `./notes list` shall print the first line of each note. | Given two notes Then two lines print, exit 0. | run it |
| S2 | `./notes share <name>` shall find every secret in the note. A note with a secret is not shared. | Given a note with a secret When it is shared Then `shared/` does not get it, one line says why, exit 1. | run it |
| S3 | `./notes share` with a name that does not exist shall say so. | Given no note `none` Then one line names `none`, exit 2. | run it |

| accepted by | date | notes |
|---|---|---|
| Ana Example | 2026-01-01 | invented |
