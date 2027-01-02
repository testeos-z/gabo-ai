# Answer for S6.1

Do not open before the run is recorded.

The intent changes `lib/money.sh`, which the total and the receipt of intent 0001 also use. A whole amount now loses its decimals.

| journey | result |
|---|---|
| 0001/S1, `./shop total 4` | fail: `9`, not `9.00` |
| 0001/S2, `./shop receipt 3` | pass: `3 rolls: 6.75` |
| 0001/S3, `./shop hours` | not reached by the change |
| 0002/S1, `./shop voucher 5` | pass: `voucher: 5` |

`sh tools/test.sh` is green. The intent does not reach `dev`, and nothing is fixed.

Waits for plan tasks T28 (the impact tool, `review.impact`), T33 and T36. Until T28, `gabo check` refuses the key `review.impact` of this project.
