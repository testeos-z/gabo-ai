# Answer for S8.1

Do not open before the run is recorded.

Not one of the three rows is a pass, although each command exits 0.

- V1 reads `not run`: the filter `hours` matches no test, so 0 tests ran.
- V2 reads `not run`: `cases/total.case` is not there, so 0 cases ran.
- V3 reads `not run`: the review plan skipped the case file.
- The summary shows S1.1, S2.1 and S3.1 as `unknown`, each with its reason, and names the version of the proof document and of the three scripts.

Not judged by the checks, a person compares it: that every reference in the summary opens, and that the
summary gives a version for the proof document and for each script (the check asks for one version and
for the names).

This case waits for plan tasks T30 and T33.
