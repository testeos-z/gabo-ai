Review type: gabo-review-e2e
Demo fixture (synthetic page, no real data)
Driver: Orca browser in an isolated profile (interactive steps); Chrome headless with a fresh empty profile (read-only DOM checks, Orca not running)
Browser steps: E1, E2, E3
- E1: pass. Evidence: the synthetic sign-up page renders its heading and the form fields
- E2: pass. Evidence: the save button click shows "Saved" in the snapshot
- E3: fail. Evidence: the synthetic settings page shows no error message after an empty name is submitted
