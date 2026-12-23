### Cleanup ledger and fallback (intent 0033 S5, S6, S7, D4, D5, D6)

Missing-path provenance (intent 0033 S5, D5): a gone ledger path is marked `missing-unknown` (missing with unknown provenance), kept as history and reported separately from flow cleanups and from proven external removals; a missing path alone never names an actor. A removal proven external is marked `removed-external` with the evidence cited; a flow-owned removal records the owner and the reason. A missing entry is never rewritten as a flow cleanup.

Cleanup ownership (intent 0033 S6, D4): every coder worktree under the flow's worktree roots resolves to exactly one owner — the coder flow or the review cleanup. A non-coder worktree is manual cleanup for now (owner decision): report it only, never auto-remove it. A worktree with no resolvable owner is reported as unowned and never auto-removed.

Never-resumed coder fallback (intent 0033 S7, D6): as the only exception to the DONE-or-BLOCKED rule above, a merged coder worktree with a same-wave ledger entry, verified inactive coder ownership and no Task Close record is covered by the owning sweep: the owning sweep evaluates it under the S1–S4 gate (intent 0033) and removes it unless real unsaved work exists. It never marks the task DONE or BLOCKED, never closes the task, and never bypasses DONE or report controls; the task state and the report controls stay untouched. With no same-wave ledger entry, an active owner, or an unmerged worktree, the fallback does not act.

## Branch and Worktree Cleanup (intent 0040 S24(a), D13)

The cycle creates this wave's intent branch and its `<NNNN-slug>-sync` branch, so it removes them after their PRs merged, never before. Only a merged resource is removed, through `repository_host` and the ledger.

1. The reverse-merge sync PR `<NNNN-slug>-sync` merged into the intent branch: read it through `repository_host` (read PR status). It must show `MERGED`, base `<NNNN-slug>` and head `<NNNN-slug>-sync`; otherwise nothing is removed.
2. Remove the worktree of that branch when the ledger holds one, with `git worktree remove <path>`, never `--force`. A refused removal is a leftover.
3. Delete the branch through `repository_host` (delete branch): the local copy with `-d` and then the remote copy, never `-D`. A refusal is a leftover with its reason.
4. The intent PR `<NNNN-slug>` into `repo.integration_branch` merged: read it the same way (`MERGED`, base `repo.integration_branch`, head `<NNNN-slug>`), then delete the intent branch as in step 3. The delete-branch operation runs its own ruleset step at wave close.
5. Mark each removed ledger entry `removed` and report each leftover with its reason under the wave report's leftovers. A PR still open at the wave report is reported as `pending: merge`; its branch and worktree are cleaned up when the wave resumes and the PR reads `MERGED`.
