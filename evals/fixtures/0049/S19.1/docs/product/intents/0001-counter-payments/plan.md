# Plan 0001 Counter payments

| field | value |
|---|---|
| intent | [0001-counter-payments](intent.md) |
| spec | [spec](spec.md) |
| status | Draft |

## Steps

1. Change the page, then the command.

## Tasks

| id | title | spec refs | depends_on | unblocks | acceptance | size |
|---|---|---|---|---|---|---|
| T1 | Pay button on the payment page | S1 | — | T2 | Test first: pressing Pay shows "paid". | S |
| T2 | Opening hours command | S2 | T1 | — | Test first: `shop hours` prints the hours. | S |

## Acceptance

| accepted by | date | notes |
|---|---|---|
