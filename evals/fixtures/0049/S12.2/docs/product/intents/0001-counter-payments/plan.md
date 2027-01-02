# Plan 0001 Counter payments

Limit of this plan: at most 2 final runs. When it is reached, the owner decides.

| id | title | spec refs | depends_on | unblocks | acceptance | size |
|---|---|---|---|---|---|---|
| T1 | Print the hours and the price | S1, S2 | — | T2 | they are printed | S |
| T2 | Take a payment and print a receipt | S3, S4 | T1 | — | the page and the line work | S |
