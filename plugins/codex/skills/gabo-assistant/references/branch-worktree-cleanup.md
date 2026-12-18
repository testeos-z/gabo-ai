## Branch and Worktree Cleanup (intent 0040 S24(a), D13)

The release, sync and chore PRs this session opened (its `chore/*` branches, the `chore/release-*` release branch and the `<NNNN-slug>-sync` reverse-merge branch) are cleaned up after they merge, the same way as the cycle's branches:

1. Read the PR through `repository_host` (read PR status). It must show `MERGED` into its accepted base (the integration branch or an intent branch) from the branch this session created; otherwise nothing is removed and the branch is `pending: merge`.
2. Remove the worktree this session created for the change with `git worktree remove <path>`, never `--force`. A refused removal is a leftover.
3. Delete the branch through `repository_host` (delete branch): the local copy with `-d` and then the remote copy, never `-D`. A refusal is a leftover with its reason.
4. Report each removal as `removed: <kind> <name>` (kind `worktree` or `branch`) and each leftover as `leftover: <name>` with its reason. Mark the ledger entry `removed` when the wave has one. The session sweep at the next session start catches the merges that happened after this session ended.
