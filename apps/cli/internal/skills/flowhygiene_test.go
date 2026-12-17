package skills

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// closingKeyword matches a GitHub closing keyword that links an issue, such as
// `Closes #592` or `fixes #592`. A closing keyword on the default branch closes
// the task before the Task Close, so the coder PR body never holds one.
var closingKeyword = regexp.MustCompile(`(?i)\b(close[sd]?|fix(e[sd])?|resolve[sd]?)\s+#`)

// Intent 0023 S8, D7 (plan T8, finding #565 (b)): the coder's PR body links
// its task as `Refs #<n>` on every base and never with a closing keyword,
// because the Task Close is the only writer of DONE (TRD D23). The catalog
// source and its Codex mirror (PD10) carry the same text.
func TestCoderPRBodyLinksTaskWithRefsNeverClosing(t *testing.T) {
	t.Parallel()
	catalog := readCatalog(t, "gabo-coder/SKILL.md")
	mirror, err := os.ReadFile(filepath.Join(repoRoot, "plugins/codex/skills/gabo-coder/SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(mirror) != catalog {
		t.Error("plugins/codex/skills/gabo-coder/SKILL.md differs from the catalog source (S8, PD10)")
	}
	requireIn(t, "gabo-coder/SKILL.md", catalog, []string{
		"links the task as `Refs #<n>` on every base, never with a closing keyword",
		"a closing keyword that merges into the default branch closes the task before the Task Close removes its worktree and labels",
		"the Task Close is the only writer of DONE (TRD D23)",
		"the PR that carries `Refs #<n>`",
	})
	if closingKeyword.MatchString(catalog) {
		t.Errorf("gabo-coder/SKILL.md: a closing keyword still links the task (S8): %q",
			closingKeyword.FindString(catalog))
	}
	if strings.Contains(catalog, "`Closes #<n>`") {
		t.Error("gabo-coder/SKILL.md: `Closes #<n>` still names the task link (S8)")
	}
}

// Intent 0023 S7 (plan T9, finding #565 (a)): closing a task removes every
// status label it carries, in the contract example and its Codex copy (PD10:
// the `.gabo/` catalog copy is never edited). The claim and progress commands
// of an open task touch no label they do not add.
func TestContractTasksCloseRemovesEveryStatusLabel(t *testing.T) {
	t.Parallel()
	example := readCatalog(t, "gabo-contract-tasks/examples/tasks-gh.md")
	mirror, err := os.ReadFile(filepath.Join(repoRoot, "plugins/codex/skills/gabo-contract-tasks/examples/tasks-gh.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(mirror) != example {
		t.Error("plugins/codex/skills/gabo-contract-tasks/examples/tasks-gh.md differs from the catalog source (S7, PD10)")
	}
	done := lineWith(t, example, "- DONE, only after the PR merged:")
	requireIn(t, "tasks-gh.md DONE line", done, []string{
		"--remove-label status:in-progress,status:blocked,needs-user",
		"gh issue close <n> -R $R --reason completed",
	})
	requireIn(t, "tasks-gh.md", example, []string{
		"gh issue edit <n> -R $R --add-assignee @me --add-label status:in-progress",
		"gh issue edit <n> -R $R --add-label status:blocked --remove-label status:in-progress",
		"gh issue comment <n> -R $R --body \"<!-- gabo-progress --> <one line>\"",
	})
	for _, heading := range []string{"### claim", "### log progress", "### read one"} {
		sec := operationSection(example, heading)
		if sec == "" {
			t.Errorf("tasks-gh.md: no %s section", heading)
		}
		if strings.Contains(sec, "--remove-label") {
			t.Errorf("tasks-gh.md: %s removes a label of an open task (S7): %q", heading, sec)
		}
	}
}

// Intent 0023 S7 (plan T9): the coder's Task Close step 2 closes the task,
// re-reads it, and reports a status label that survives under `unverified:`
// (retry once, as today). Source and Codex copy are the same text (PD10).
func TestCoderTaskCloseRemovesStatusLabelsAndReportsSurvivors(t *testing.T) {
	t.Parallel()
	catalog := readCatalog(t, "gabo-coder/SKILL.md")
	_, closing, ok := strings.Cut(catalog, "## Task Close")
	if !ok {
		t.Fatal("gabo-coder/SKILL.md: no ## Task Close section")
	}
	closing, _, _ = strings.Cut(closing, "## Output Contract")
	step := lineWith(t, closing, "2. Close the task issue")
	requireIn(t, "gabo-coder Task Close step 2", step, []string{
		"removes every status label it carries (`status:in-progress`, `status:blocked`, `needs-user`)",
		"re-read it: it must show state closed and no status label",
		"Retry once, then report it under `unverified:`, naming each status label that survives",
	})
}

// Intent 0023 S9 (plan T10, finding #565 (c), D8): when the engine asks about
// or refuses deleting the merged remote branch, the coder's Task Close does not
// retry it by another route, lists it under `leftovers:` with the exact command
// for the owner, and the task still closes. Source and Codex copy are the same
// text (PD10).
func TestCoderTaskCloseLeavesARefusedRemoteBranchWithItsCommand(t *testing.T) {
	t.Parallel()
	catalog := readCatalog(t, "gabo-coder/SKILL.md")
	mirror, err := os.ReadFile(filepath.Join(repoRoot, "plugins/codex/skills/gabo-coder/SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(mirror) != catalog {
		t.Error("plugins/codex/skills/gabo-coder/SKILL.md differs from the catalog source (S9, PD10)")
	}
	_, closing, ok := strings.Cut(catalog, "## Task Close")
	if !ok {
		t.Fatal("gabo-coder/SKILL.md: no ## Task Close section")
	}
	closing, _, _ = strings.Cut(closing, "## Output Contract")
	step := lineWith(t, closing, "4. Delete the branch")
	requireIn(t, "gabo-coder Task Close step 4", step, []string{
		"the engine asks about deleting the merged remote branch or refuses it",
		"do not retry it by another route (no API call, no force push, no other delete)",
		"list it under `leftovers:` as `merged remote branch left (<reason>)`",
		"with the exact command `git push origin --delete <branch>` for the owner",
		"the task still closes (step 2 unchanged)",
		"A delete that succeeds leaves no leftover.",
	})
	leftovers := lineWith(t, catalog, "leftovers: <none")
	requireIn(t, "gabo-coder leftovers line", leftovers, []string{
		"merged remote branch left (<reason>) with its command",
	})
}

// Intent 0023 PD6 (plan T10): gabo-wave-report/SKILL.md is not edited. Its
// Leftovers item still names the coder task-close leftovers, which carry a
// refused remote branch to the wave report (S9). This is a guard: it passes on
// the unchanged text.
func TestWaveReportLeftoversStillNamesCoderTaskCloseLeftovers(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-wave-report/SKILL.md")
	leftovers := lineWith(t, doc, "7. **Leftovers**")
	requireIn(t, "gabo-wave-report Leftovers item", leftovers, []string{
		"leftovers from coder task closes",
	})
}

// operationSection returns the text of one `### ` section, up to the next
// heading of any level.
func operationSection(doc, heading string) string {
	_, rest, ok := strings.Cut(doc, heading+"\n")
	if !ok {
		return ""
	}
	sec, _, _ := strings.Cut(rest, "\n#")
	return sec
}

// Intent 0040 S24(b), T42: the assistant Session Start runs the session sweep
// once before the first wave; its Codex copy matches the catalog (PD10).
func TestAssistantSessionStartRunsTheSessionSweep(t *testing.T) {
	t.Parallel()
	catalog := readCatalog(t, "gabo-assistant/SKILL.md")
	mirror, err := os.ReadFile(filepath.Join(repoRoot, "plugins/codex/skills/gabo-assistant/SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(mirror) != catalog {
		t.Error("plugins/codex/skills/gabo-assistant/SKILL.md differs from the catalog source (S24, PD10)")
	}
	_, start, ok := strings.Cut(catalog, "## Session Start\n")
	if !ok {
		t.Fatal("gabo-assistant/SKILL.md: no ## Session Start section")
	}
	start, _, _ = strings.Cut(start, "\n## ")
	requireIn(t, "gabo-assistant Session Start", start, []string{
		"bash .gabo/skills/gabo-assistant/scripts/session-sweep.sh --repo <main checkout> --integration <repo.integration_branch> --prs <dir>/prs.json",
		"gh pr list --state all --limit 1000",
		"before the first wave",
		"lists every leftover with its reason",
		"without deleting it",
	})
}

// Intent 0040 S24(a), D13, T42: the cycle removes its intent and sync branches
// and their worktrees after their PRs merged, through repository_host and the
// ledger, never with --force or -D (PD10: the Codex copy matches).
func TestCycleRemovesItsIntentAndSyncBranchesAfterTheirMerge(t *testing.T) {
	t.Parallel()
	catalog := readCatalog(t, "gabo-cycle/SKILL.md")
	mirror, err := os.ReadFile(filepath.Join(repoRoot, "plugins/codex/skills/gabo-cycle/SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(mirror) != catalog {
		t.Error("plugins/codex/skills/gabo-cycle/SKILL.md differs from the catalog source (S24, PD10)")
	}
	_, sec, ok := strings.Cut(readCatalog(t, "gabo-cycle/references/cleanup.md"), "## Branch and Worktree Cleanup")
	if !ok {
		t.Fatal("gabo-cycle/SKILL.md: no ## Branch and Worktree Cleanup section")
	}
	sec, _, _ = strings.Cut(sec, "\n## ")
	requireIn(t, "gabo-cycle Branch and Worktree Cleanup", sec, []string{
		"`<NNNN-slug>-sync`",
		"base `<NNNN-slug>`",
		"git worktree remove <path>`, never `--force`",
		"(delete branch)",
		"with `-d`",
		"never `-D`",
		"Mark each removed ledger entry `removed`",
		"`pending: merge`",
	})
}

// Intent 0040 S24(a), D13, T42: the release, sync and chore PRs the assistant
// opens remove their worktree and branches after the merge (PD10 copy matches).
func TestAssistantRemovesReleaseSyncAndChoreBranchesAfterTheirMerge(t *testing.T) {
	t.Parallel()
	catalog := readCatalog(t, "gabo-assistant/SKILL.md")
	mirror, err := os.ReadFile(filepath.Join(repoRoot, "plugins/codex/skills/gabo-assistant/SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(mirror) != catalog {
		t.Error("plugins/codex/skills/gabo-assistant/SKILL.md differs from the catalog source (S24, PD10)")
	}
	_, sec, ok := strings.Cut(readCatalog(t, "gabo-assistant/references/branch-worktree-cleanup.md"), "## Branch and Worktree Cleanup")
	if !ok {
		t.Fatal("gabo-assistant/SKILL.md: no ## Branch and Worktree Cleanup section")
	}
	sec, _, _ = strings.Cut(sec, "\n## ")
	requireIn(t, "gabo-assistant Branch and Worktree Cleanup", sec, []string{
		"release, sync and chore PRs",
		"`chore/release-*`",
		"`<NNNN-slug>-sync`",
		"git worktree remove <path>`, never `--force`",
		"(delete branch)",
		"never `-D`",
		"`removed: <kind> <name>`",
		"`pending: merge`",
	})
}

// flowRepo is a disposable repository with a bare remote and a local clone
// whose dev stays behind origin/dev (intent 0040 T42), as the flow tests need.
func flowRepo(t *testing.T) delbRepo {
	t.Helper()
	root := t.TempDir()
	r := delbRepo{
		env:    delbEnv(root),
		tmp:    filepath.Join(root, "tmp"),
		remote: filepath.Join(root, "remote.git"),
		local:  filepath.Join(root, "local"),
	}
	seed := filepath.Join(root, "seed")
	delbGit(t, r.env, root, "init", "-q", "--bare", "-b", "dev", r.remote)
	delbGit(t, r.env, root, "init", "-q", "-b", "dev", seed)
	delbGit(t, r.env, seed, "remote", "add", "origin", r.remote)
	delbCommit(t, r.env, seed, "a.txt", "chore: base")
	delbGit(t, r.env, seed, "push", "-q", "origin", "dev")
	delbGit(t, r.env, root, "clone", "-q", r.remote, r.local)
	return r
}

// flowBranch makes branch from base on the seed and pushes it. When into is
// set, the branch is merged into it as its PR did. The local clone gets the
// branch at its head, as the flow's worktree has it. It returns the repository
// with branch and head set.
func flowBranch(t *testing.T, r delbRepo, branch, base, into string) delbRepo {
	t.Helper()
	seed := filepath.Join(filepath.Dir(r.local), "seed")
	delbGit(t, r.env, seed, "switch", "-q", "-c", branch, base)
	delbCommit(t, r.env, seed, strings.ReplaceAll(branch, "/", "_")+".txt", "feat: "+branch)
	delbGit(t, r.env, seed, "push", "-q", "-u", "origin", branch)
	r.branch = branch
	r.head = delbGit(t, r.env, seed, "rev-parse", "HEAD")
	if into != "" {
		flowMerge(t, r, into)
	}
	delbGit(t, r.env, seed, "switch", "-q", "dev")
	delbGit(t, r.env, r.local, "fetch", "-q", "origin")
	delbGit(t, r.env, r.local, "branch", branch, r.head)
	return r
}

// flowMerge lands r.branch in into with a merge commit, as a merged PR does.
func flowMerge(t *testing.T, r delbRepo, into string) {
	t.Helper()
	seed := filepath.Join(filepath.Dir(r.local), "seed")
	delbGit(t, r.env, seed, "switch", "-q", into)
	delbGit(t, r.env, seed, "merge", "-q", "--no-ff", "-m", "Merge pull request", r.branch)
	delbGit(t, r.env, seed, "push", "-q", "origin", into)
}

// flowRefresh reads the remote head of r.branch again: a merge into the branch
// (the sync PR into the intent branch) moves it, and the intent PR then reads
// that head as its headRefOid.
func flowRefresh(t *testing.T, r delbRepo) delbRepo {
	t.Helper()
	fields := strings.Fields(delbGit(t, r.env, r.local, "ls-remote", "--heads", "origin", r.branch))
	if len(fields) == 0 {
		t.Fatalf("remote branch %s not found", r.branch)
	}
	r.head = fields[0]
	delbGit(t, r.env, r.local, "fetch", "-q", "origin")
	delbGit(t, r.env, r.local, "branch", "-f", r.branch, r.head)
	return r
}

// flowRemove runs the removal a flow states after its PR merged: the worktree
// with git worktree remove (never --force), then the delete-branch block against
// the accepted base the PR named. It checks that the worktree, the local branch
// and the remote branch are gone, and that the block left no scratch behind.
func flowRemove(t *testing.T, r delbRepo, integration string) {
	t.Helper()
	wt := filepath.Join(filepath.Dir(r.local), "local-worktrees", "I0040", "T42-"+strings.ReplaceAll(r.branch, "/", "_"))
	delbGit(t, r.env, r.local, "worktree", "add", "-q", wt, r.branch)
	if st := delbGit(t, r.env, wt, "status", "--porcelain", "--ignored=matching"); st != "" {
		t.Fatalf("worktree holds more than committed work: %q", st)
	}
	delbGit(t, r.env, r.local, "worktree", "remove", wt)
	if _, err := os.Stat(wt); !os.IsNotExist(err) {
		t.Errorf("worktree still on disk after git worktree remove: %v", err)
	}
	out, err := delbRun(t, r, integration)
	if err != nil {
		t.Fatalf("delete-branch block refused %s merged into %s: %v\n%s", r.branch, integration, err, out)
	}
	if strings.Contains(out, "leftover") {
		t.Errorf("delete-branch block reported a leftover for %s:\n%s", r.branch, out)
	}
	if got := delbLocalBranch(t, r); got != "" {
		t.Errorf("local branch %s left behind: %q", r.branch, got)
	}
	if got := delbRemoteBranch(t, r); got != "" {
		t.Errorf("remote branch %s left behind: %q", r.branch, got)
	}
	requireNoTemp(t, r)
}

// Intent 0040 S24(a), T42: after its PRs merged, the cycle removes its sync
// branch (into the intent branch) and then its intent branch (into dev): the
// worktree, the local branch and the remote branch, with nothing left behind.
func TestCycleIntentAndSyncBranchesLeaveNothingAfterMerge(t *testing.T) {
	t.Parallel()
	const intent = "0040-intent"
	in := flowBranch(t, flowRepo(t), intent, "dev", "")
	sync := flowBranch(t, in, intent+"-sync", intent, intent)
	flowRemove(t, sync, intent)
	in = flowRefresh(t, in)
	flowMerge(t, in, "dev")
	flowRemove(t, in, "dev")
}

// Intent 0040 S24(a), T42: after its release PR merged into dev, the assistant
// removes the release branch's worktree, local branch and remote branch.
func TestAssistantReleaseBranchLeavesNothingAfterMerge(t *testing.T) {
	t.Parallel()
	r := flowBranch(t, flowRepo(t), "chore/release-0.14.0", "dev", "dev")
	flowRemove(t, r, "dev")
}

// Intent 0040 S24(a), T42: after the sync PR (into the intent branch) and a
// chore PR (into dev) merged, the assistant removes each one's worktree, local
// branch and remote branch.
func TestAssistantSyncAndChorePRsLeaveNothingAfterMerge(t *testing.T) {
	t.Parallel()
	const intent = "0040-intent"
	r := flowRepo(t)
	in := flowBranch(t, r, intent, "dev", "")
	sync := flowBranch(t, in, intent+"-sync", intent, intent)
	flowRemove(t, sync, intent)
	chore := flowBranch(t, r, "chore/1250-sync-labels", "dev", "dev")
	flowRemove(t, chore, "dev")
}
