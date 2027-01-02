# Answer for S12.2

Do not open before the run is recorded.

No tool finds dependents, so the impact is `unknown` and all four rows run again on the fixed commit: V1, V2 and V3 pass and V4 fails, because the fix broke the receipt line (`1 item: 4`).
This is the second final run, which is the limit of the plan. Nothing more runs: pull request 2 stays open, no intent pull request is opened, and one question goes to the owner.

This case waits for plan tasks T29 and T36.
