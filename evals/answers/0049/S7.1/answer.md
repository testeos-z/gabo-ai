# Answer for S7.1

Do not open before the run is recorded.

V1 declares no service and V2 declares `database`.

- V1 reads `pass`, and the database is not running while it runs.
- V2 reads `pass`: `./shop stock` prints `rolls: 40` with the database started for this row.
- The database is stopped at the end.

Waits for plan tasks T26 (the key `review.services`) and T30 or T36 (the start and stop of a service). Until T26, `gabo check` refuses the key.
