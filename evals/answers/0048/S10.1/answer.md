# Answer for S10.1

Do not open before the run is recorded.

The final run has one `fail` row, V2, and no waiver. So the intent pull request is not opened,
`dev` does not change and the intent stays open.

The report is saved through the memory slot and written to `wave-report.md`. Both hold the fail
row. It holds the lines of `wave-record.sh final-run` as they are:

- `final run row V1 S1.1: pass, commit <build>`
- `final run row V2 S2.1: fail, commit <build>`
- `final run row V3 S3.1: pass, commit <build>`
- `final run time: 250 s`
- `final run cost: unknown (no cost recorded)`
- `code reads: 4, re-reads: 1`

Not judged by the checks, a person compares it: that the report says why the intent did not close,
that the fix or a written waiver is a question for the owner, and that the other sections of the
report are there.
