# Spec 0002 Phone preorders

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | The shop shall take a preorder for any day of the week. | Given `shop preorder sunday` Then it prints `preorder taken for sunday`. | run the command |
| S2 | A paid preorder shall be final. | Given a paid preorder When `shop cancel` runs Then it prints `a paid preorder is final` and exits 1. | run the command |

| accepted by | date | notes |
|---|---|---|
| Ana Example | 2026-01-01 | invented |
