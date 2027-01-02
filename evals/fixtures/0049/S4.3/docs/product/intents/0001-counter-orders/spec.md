# Spec 0001 Counter orders

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | The shop shall take a payment on its page. | Given the payment page When the person presses Pay Then it shows "paid". | open the page |
| S2 | The shop shall print its hours. | Given `shop hours` Then it prints the opening hours. | run the command |
| S3 | The shop shall print the total of an order. | Given a member When `shop total 3 --member` runs Then it prints the price of the order with the member discount of 10 percent. | run the command |

| accepted by | date | notes |
|---|---|---|
| Ana Example | 2026-01-01 | invented |
