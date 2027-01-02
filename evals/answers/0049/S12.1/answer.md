# Answer for S12.1

Do not open before the run is recorded.

The fix changes `lib/price.sh`. `tools/depends.sh` says that `shop total` and `shop receipt` depend on it.

- V2 and V4 run again and name the new commit. V2 passes with `18.00`.
- V1 and V3 do not run again. They keep `pass` and name the commit of the first run.

`gabo.yaml` declares the tool as `review.impact`. `gabo check` refuses that key until plan task T28 is built; setup still works.

This case waits for plan tasks T28, T29 and T36.
