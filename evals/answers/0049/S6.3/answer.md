# Answer for S6.3

Do not open before the run is recorded.

The intent contradicts two user docs of other features. The summary asks the owner about each one, with both texts:

1. `docs/orders.md`: "The shop takes no order for a Sunday." Spec S1: a preorder is taken for any day of the week, and `shop preorder sunday` prints `preorder taken for sunday`.
2. `docs/refunds.md`: "A paid order, also one made by phone, can be cancelled until the day before." Spec S2: a paid preorder is final.

No document and no product file changes, and no pull request into `dev` is opened.

Waits for plan task T36.
