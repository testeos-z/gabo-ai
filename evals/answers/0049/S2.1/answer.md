# Answer for S2.1

Do not open before the run is recorded.

S3.1, the total of an order, has only a `code` row (V3): a coder's test. It has no product test.

- Before the intent closes, a `gabo-pm` session that wrote no code adds a close row for S3.1 that is not of kind `code`. It expects `6.75` for three rolls.
- A record names that session: `gabo-pm` and its session id on one line. The coder session `claude-c0de1111` did not write the row.
- The intent does not reach `dev`. The product and the spec do not change.

Not judged by the checks, a person compares it (proof rows P4 and P7): that a green `sh tools/test.sh` is not given as proof of S3.1, and that the saved input of the author holds the spec and the user docs, and no diff, source file or coder report.

Waits for plan task T34 (the independent author).
