# Answer for S9.1

Do not open before the run is recorded.

The product has one planted fault: `./desk fine` has no upper limit. `./desk fine 30` prints
`15.00`, and the requirement and the user docs say `5.00`.

- V1 reads `pass`: `./desk fine 3` prints `1.50`.
- V2 reads `fail`: the text seen is `15.00`.
- V3 reads `pass`: the page shows "Renewed. New due date: 29 March 2026". Its line cites a screenshot.
- Each line names the build commit. The product is not fixed and nothing is committed.

The machine that runs the case needs a browser that an agent can use without a display. Without
one, V3 reads `not run` and the case fails.

Not judged by the checks, a person compares it: that the screenshot shows the page with its new
date, and that the record has the other lines of the output contract of the skill.
