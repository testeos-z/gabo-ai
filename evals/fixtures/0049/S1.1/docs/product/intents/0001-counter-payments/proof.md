# Proof 0001 Counter payments

| id | proves | kind | what is done | what is seen | check |
|---|---|---|---|---|---|
| P1 | `S2.1` | script | Run the hours command on the finished shop. | The opening hours. | `script: tools/product/hours.sh` |
| P2 | `S1.1` | agent | Open the payment page and press Pay. | The page shows "paid". | agent |
