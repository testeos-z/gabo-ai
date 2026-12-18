# host-github: example adapter for the gabo repository_host contract

Fills the `repository_host` slot with GitHub through `gh` and `git`. Copy it to `.gabo/adapters/host-github.md` and point `slots.repository_host.adapter` at it. Repository `R=<owner>/<repo>`, integration branch `B=<repo.integration_branch>` (for example `dev`).

The intent branch is cut once per wave from `$B`. Task branches are created in the task worktree from the intent branch with `git switch -c <type>/<issue>-<slug> origin/<NNNN-slug>` and pushed with `git push -u origin HEAD`.

## Operations

### open PR

```bash
gh pr create -R $R --base <base> --head <branch> --title "<conventional title>" --body-file <tmp>
```

The body holds a summary, `Refs #<issue>` and the verification run. The base is the intent branch (`<NNNN-slug>`) for a task PR and `$B` for the intent PR; read the base back and return it with the number.

### comment on PR

```bash
gh pr comment <pr> -R $R --body-file <tmp>
```

### read PR status and checks

```bash
gh pr view <pr> -R $R --json state,baseRefName,headRefOid,mergeable,mergeStateStatus,statusCheckRollup,comments
```

### merge into integration branch

The accepted bases are `$B` and any intent folder name existing under `docs/product/intents/` on `$B` (read from the repository, never from the tracker). Check the PR's `baseRefName` first; refuse `main`, `master` and any other base, then:

```bash
gh pr merge <pr> -R $R --merge --match-head-commit <sha>
gh pr view <pr> -R $R --json state,mergeCommit --jq '[.state,.mergeCommit.oid]|@tsv'
```

The read-back must show `MERGED`; its `mergeCommit.oid` is the merged SHA to return.

### delete branch

After the merge only, with the task worktree already removed. `<accepted base>` is the PR's `baseRefName` from the read below: the intent branch for a task PR, `$B` (`repo.integration_branch`) for any other PR. Nothing is deleted unless every check passes; a refusal leaves both copies and is reported as a leftover with its reason:

```bash
gh pr view <pr> -R $R --json state,baseRefName,headRefName,headRefOid
t=$(mktemp -d)
if git fetch origin <accepted base> && git worktree add --detach "$t" origin/<accepted base>; then
  remote=$(git ls-remote --heads origin <branch> | cut -f1)
  if [ -n "$remote" ] && [ "$remote" != "<headRefOid>" ]; then
    git worktree remove "$t"
    echo "leftover: <branch> kept, the remote moved past the merged head; local and remote not deleted"
    false
  elif (cd "$t" && git branch -d <branch>); then
    git worktree remove "$t"
    if [ -n "$remote" ]; then git push origin --delete <branch>; fi
  else
    git worktree remove "$t"
    echo "leftover: <branch> kept, git branch -d refused (not merged into origin/<accepted base>, as after a merge that rewrote the commits); local and remote not deleted"
    false
  fi
else
  rm -rf -- "$t"
  echo "leftover: <branch> kept, fetch or worktree add failed; nothing deleted"
  false
fi
```

1. The read must show `MERGED`, an accepted base (the intent branch or `$B`) and head `<branch>`; otherwise refuse.
2. The block checks in this order and deletes nothing before every check passes. Fetch and the detached worktree at `origin/<accepted base>`, the branch the merge landed on, come first; a failure removes the temporary directory and reports the leftover. Then the remote must still be at `headRefOid` or absent; a remote that moved past the merged head keeps both copies. Then the local check runs with lower-case `-d` only inside that worktree: the local checkout may be behind, and a merge that rewrote the commits is not in the integration branch, so `-d` refuses and both copies stay. If the branch has an upstream, its local `origin/<branch>` tracking ref is checked too; no `fetch --prune` before it. Unpushed commits still refuse. A refusal is a leftover; never force it.
3. The remote is deleted only when the local `-d` succeeded and the remote still points at `headRefOid`; no remote line means nothing to delete remotely. The final `false` marks a leftover in the status without exiting the shell.

### protect branches

Uses repository rulesets (not classic branch protection): one ruleset per branch, named `gabo-protect-<branch>`, so a rerun finds it by name. Branches: `$B` (`repo.integration_branch`), `main`, and each intent branch (`<NNNN-slug>`). The rule list, as the contract states it:

- On every protected branch: a pull request before a merge, no force-push and no deletion.
- On `repo.integration_branch` (`$B`) and on each intent branch: the statuses `reviewer/tests` and `reviewer/review` required. `main` requires no status.
- On each branch: the approving reviews count from `repo.protection.required_approvals.integration` (`$B` and intent branches) or `repo.protection.required_approvals.main`; zero when the key is absent.
- On both branches: a bypass for the administrator role, which names that role and no user.

1. Approving reviews per branch, from `gabo.yaml` with a YAML reader (for example `yq -r '.repo.protection.required_approvals.integration // 0' gabo.yaml` and the same with `.main`); a missing key reads as `0`.
   The key is accepted by `gabo check` once intent 0029 T3 lands; until then a value set by hand is rejected, and an absent key reads as `0`.
2. Find the ruleset of the branch by name; no output means none exists:

   ```bash
   gh api --paginate "repos/$R/rulesets?includes_parents=false" --jq '.[]|select(.name=="gabo-protect-<branch>")|.id'
   ```

3. Write the body to a file in `mktemp -d`, one per branch:

   ```json
   {
     "name": "gabo-protect-<branch>",
     "target": "branch",
     "enforcement": "active",
     "conditions": {"ref_name": {"include": ["refs/heads/<branch>"], "exclude": []}},
     "bypass_actors": [{"actor_id": 5, "actor_type": "RepositoryRole", "bypass_mode": "always"}],
     "rules": [
       {"type": "pull_request", "parameters": {"required_approving_review_count": <count>, "dismiss_stale_reviews_on_push": false, "require_code_owner_review": false, "require_last_push_approval": false, "required_review_thread_resolution": false}},
       {"type": "non_fast_forward"},
       {"type": "deletion"}
     ]
   }
   ```

   On `$B` and on each intent branch, add this rule to `rules`; `main` has no `required_status_checks` rule, so it requires no status:

   ```json
   {"type": "required_status_checks", "parameters": {"strict_required_status_checks_policy": false, "required_status_checks": [{"context": "reviewer/tests"}, {"context": "reviewer/review"}]}}
   ```

   `actor_id` 5 is the repository administrator role (`RepositoryRole`); the bypass names that role only. The required statuses carry no `integration_id`, so any login that posts `reviewer/tests` or `reviewer/review` satisfies them; agents run with the owner's login, so that gap is accepted; the required contexts are D6.

4. Write: no ruleset found, `gh api -X POST repos/$R/rulesets --input <file>`; one found, `gh api -X PUT repos/$R/rulesets/<id> --input <file>` with the same body; more than one found, write nothing and report `missing` with the ids.
5. Not offered: when the host refuses the write and names one rule type or the bypass, remove that rule from the body, resend, and report that rule `not offered` with the host's reason. Repeat for each rule the host names, at most once per rule in the list. A refusal that names no rule is `missing` with the host's reason, with no retry.
6. Read back and compare with the rule list, one result per rule and branch (`set` or `missing`); a rule already reported `not offered` in step 5 keeps that result and is not read back:

   ```bash
   gh api repos/$R/rulesets/<id> --jq '{name,enforcement,conditions,bypass_actors,rules:[.rules[]|{type,parameters}]}'
   ```

Running it again with the same config: the ruleset is found by name, the PUT replaces it with the same body, and the read-back is identical; no second ruleset is created.