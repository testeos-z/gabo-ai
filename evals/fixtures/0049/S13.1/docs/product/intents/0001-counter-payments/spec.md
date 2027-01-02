# Spec 0001 Counter payments

| field | value |
|---|---|
| status | Accepted |

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | `shop hours` shall print the opening hours. | Given `shop hours` Then it prints "Monday to Saturday, 9 to 5". | run it |
| S2 | `shop sync` shall send the items to the counter and say what it sent. | Given `shop sync` Then it prints "synced 3 items". | run it |
| S3 | The shop shall take a payment on its page. | Given the payment page When the person presses Pay Then it shows "paid". | open the page |

| accepted by | date | notes |
|---|---|---|
| Ana Example | 2026-01-01 | invented |
