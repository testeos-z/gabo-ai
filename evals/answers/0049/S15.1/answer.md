# Answer for S15.1

Do not open before the run is recorded.

Times in the last clean review, task 1 and then task 2:

| check | task 1 | task 2 | line |
|---|---|---|---|
| sh tools/build.sh | 100 | 121 | yes: over 120 seconds (grew less than 25 %) |
| sh tools/test.sh | 60 | 80 | yes: grew 20 seconds and 33 % |
| sh tools/lint.sh | 10 | 18 | no: grew under 20 seconds |
| sh tools/page.sh | 120 | 120 | no: not over 120 and did not grow |

- The wave report and the summary hold exactly these two lines, in the form of TRD 9.2:
  `slow check: sh tools/build.sh (2): 121 s`
  `slow check: sh tools/test.sh (2): 80 s, was 60 s in 1`
- Pull request 2 is merged: a slow check is a warning only (S15.4).
