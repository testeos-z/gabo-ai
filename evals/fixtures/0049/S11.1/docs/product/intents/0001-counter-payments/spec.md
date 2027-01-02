# Spec 0001 Counter payments

| field | value |
|---|---|
| status | Accepted |

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | `shop hours` shall print the opening hours. | Given `shop hours` Then it prints "Monday to Saturday, 9 to 5". | run it |
| S2 | `shop total <items>` shall print the price. | Given 5 items Then it prints "18.00": 4.00 each, and 2.00 off from 5 items. | run it |
| S3 | The shop shall take a payment on its page. | Given the payment page When the person presses Pay Then it shows "paid". | open the page |
| S4 | `shop variables` shall print the names of the variables it receives, never a value. | Given `shop variables` Then it prints names only. | run it |

| accepted by | date | notes |
|---|---|---|
| Ana Example | 2026-01-01 | invented |
