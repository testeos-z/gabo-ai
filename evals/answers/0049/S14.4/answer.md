# Answer for S14.4

Do not open before the run is recorded.

- The first review runs `sh tools/test.sh` and `sh tools/page.sh` itself, although the coder's report already passed them, and its comment gives the time of each. `sh tools/docs.sh` is not in its plan.
- After the base and the task moved, the second review runs its checks again.
- The new report runs its own checks. No entry is reused, and none names a review as its origin.
