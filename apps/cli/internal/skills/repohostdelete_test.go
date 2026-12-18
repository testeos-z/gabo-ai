package skills

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// hostGitHubDeleteBranch returns the "### delete branch" section of the
// host-github example adapter and its bash block (intent 0040 S24, D13).
func hostGitHubDeleteBranch(t *testing.T) (string, string) {
	t.Helper()
	doc := readCatalog(t, "gabo-contract-repository-host/examples/host-github.md")
	_, section, ok := strings.Cut(doc, "\n### delete branch\n")
	if !ok {
		t.Fatal("host-github.md: no ### delete branch section")
	}
	section, _, _ = strings.Cut(section, "\n### ")
	_, block, ok := strings.Cut(section, "```bash\n")
	if !ok {
		t.Fatal("host-github.md: no bash block under ### delete branch")
	}
	block, _, _ = strings.Cut(block, "```")
	return section, block
}

// Intent 0040 S24 and D13: the local copy is checked against the integration
// branch from a detached worktree at origin/<integration branch>, with
// lower-case -d only, and the adapter still names the accepted base.
func TestHostGitHubDeleteBranchChecksTheMergeAgainstTheAcceptedBase(t *testing.T) {
	t.Parallel()
	section, script := hostGitHubDeleteBranch(t)
	requireIn(t, "host-github.md ### delete branch", section, []string{
		"an accepted base (the intent branch or `$B`)",
		"origin/<accepted base>",
		"`<accepted base>` is the PR's `baseRefName`",
		"local `origin/<branch>` tracking ref",
		"--prune",
		"leftover",
	})
	requireIn(t, "host-github.md delete branch script", script, []string{
		"git fetch origin <accepted base>",
		"git worktree add --detach",
		"origin/<accepted base>",
		"git branch -d <branch>",
		"git ls-remote --heads origin <branch>",
		"<headRefOid>",
	})
	if strings.Contains(section, "branch -D") || strings.Contains(script, "-D") {
		t.Error("host-github.md ### delete branch: must never force-delete a branch (-D)")
	}
}

// Intent 0040 S24 and D13: the delete-branch block checks a task PR against the
// accepted base the PR names. A task merged into its intent branch is deleted
// when the check runs against that intent branch; origin/dev does not hold it.
func TestHostGitHubDeleteBranchChecksTheTaskPRAgainstItsIntentBranch(t *testing.T) {
	t.Parallel()
	r := delbSetup(t, delbCase{merged: true, into: "0040-intent"})
	out, err := delbRun(t, r, "0040-intent")
	if err != nil {
		t.Fatalf("delete-branch block refused a task merged into its intent branch: %v\n%s", err, out)
	}
	if strings.Contains(out, "leftover") {
		t.Errorf("delete-branch block reported a leftover:\n%s", out)
	}
	if got := delbLocalBranch(t, r); got != "" {
		t.Errorf("local task branch left behind: %q", got)
	}
	if got := delbRemoteBranch(t, r); got != "" {
		t.Errorf("remote task branch left behind: %q", got)
	}
	requireNoTemp(t, r)
}

// delbCase selects how the task branch ended up, and the remote state.
type delbCase struct {
	merged      bool   // merged with a merge commit into origin/dev
	squashed    bool   // squash-merged into origin/dev
	rebased     bool   // cherry-picked onto a diverged origin/dev
	remoteMoved bool   // a commit was pushed to the remote task branch after the merge
	into        string // a non-dev accepted base (an intent branch) the task PR merged into
}

// delbRepo is one disposable repository: a bare remote, a local clone whose
// dev stays behind origin/dev, and a local task branch with no upstream.
type delbRepo struct {
	env                              []string
	tmp, local, remote, branch, head string
}

// delbEnv isolates git and the shell from the user's configuration and keeps
// every scratch file inside the test's temporary directory.
func delbEnv(root string) []string {
	home := filepath.Join(root, "home")
	tmp := filepath.Join(root, "tmp")
	_ = os.MkdirAll(home, 0o755)
	_ = os.MkdirAll(tmp, 0o755)
	return append(os.Environ(),
		"HOME="+home, "TMPDIR="+tmp,
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.invalid",
		"GIT_TERMINAL_PROMPT=0",
	)
}

func delbGit(t *testing.T, env []string, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s (in %s): %v\n%s", strings.Join(args, " "), dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func delbCommit(t *testing.T, env []string, dir, name, msg string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(msg+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	delbGit(t, env, dir, "add", name)
	delbGit(t, env, dir, "commit", "-q", "-m", msg)
}

func delbSetup(t *testing.T, c delbCase) delbRepo {
	t.Helper()
	root := t.TempDir()
	r := delbRepo{
		env:    delbEnv(root),
		tmp:    filepath.Join(root, "tmp"),
		remote: filepath.Join(root, "remote.git"),
		local:  filepath.Join(root, "local"),
		branch: "task/1238-delete-check",
	}
	seed := filepath.Join(root, "seed")
	delbGit(t, r.env, root, "init", "-q", "--bare", "-b", "dev", r.remote)
	delbGit(t, r.env, root, "init", "-q", "-b", "dev", seed)
	delbGit(t, r.env, seed, "remote", "add", "origin", r.remote)
	delbCommit(t, r.env, seed, "a.txt", "chore: base")
	delbGit(t, r.env, seed, "push", "-q", "origin", "dev")
	delbGit(t, r.env, root, "clone", "-q", r.remote, r.local)
	if c.into != "" {
		delbGit(t, r.env, seed, "switch", "-q", "-c", c.into)
		delbGit(t, r.env, seed, "push", "-q", "-u", "origin", c.into)
	}
	delbGit(t, r.env, seed, "switch", "-q", "-c", r.branch)
	delbCommit(t, r.env, seed, "b.txt", "feat: task")
	delbGit(t, r.env, seed, "push", "-q", "-u", "origin", r.branch)
	r.head = delbGit(t, r.env, seed, "rev-parse", "HEAD")
	switch {
	case c.merged:
		target := "dev"
		if c.into != "" {
			target = c.into
		}
		delbGit(t, r.env, seed, "switch", "-q", target)
		delbGit(t, r.env, seed, "merge", "-q", "--no-ff", "-m", "Merge pull request", r.branch)
		delbGit(t, r.env, seed, "push", "-q", "origin", target)
	case c.squashed:
		delbGit(t, r.env, seed, "switch", "-q", "dev")
		delbGit(t, r.env, seed, "merge", "-q", "--squash", r.branch)
		delbGit(t, r.env, seed, "commit", "-q", "-m", "feat: task (squash)")
		delbGit(t, r.env, seed, "push", "-q", "origin", "dev")
	case c.rebased:
		delbGit(t, r.env, seed, "switch", "-q", "dev")
		delbCommit(t, r.env, seed, "other.txt", "feat: other work")
		delbGit(t, r.env, seed, "cherry-pick", r.head)
		delbGit(t, r.env, seed, "push", "-q", "origin", "dev")
	}
	if c.remoteMoved {
		delbGit(t, r.env, seed, "switch", "-q", r.branch)
		delbCommit(t, r.env, seed, "c.txt", "fix: after the merge")
		delbGit(t, r.env, seed, "push", "-q", "origin", r.branch)
	}
	delbGit(t, r.env, r.local, "fetch", "-q", "origin")
	delbGit(t, r.env, r.local, "branch", r.branch, r.head)
	return r
}

// delbScript returns the delete-branch block as the adapter states it, with
// the placeholders filled. Lines that call gh are the read gate the agent runs
// itself; this test covers the git steps only.
func delbScript(t *testing.T, r delbRepo, integration string) string {
	t.Helper()
	_, block := hostGitHubDeleteBranch(t)
	var keep []string
	for _, line := range strings.Split(block, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "gh ") {
			continue
		}
		keep = append(keep, line)
	}
	rep := strings.NewReplacer("<accepted base>", integration, "<branch>", r.branch, "<headRefOid>", r.head)
	return rep.Replace(strings.Join(keep, "\n"))
}

// delbRun runs the block as an agent shell does (no set -e) in the local
// clone and returns its output and status.
func delbRun(t *testing.T, r delbRepo, integration string) (string, error) {
	t.Helper()
	cmd := exec.Command("bash", "-c", delbScript(t, r, integration))
	cmd.Dir = r.local
	cmd.Env = r.env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func delbLocalBranch(t *testing.T, r delbRepo) string {
	t.Helper()
	return delbGit(t, r.env, r.local, "branch", "--list", r.branch)
}

func delbRemoteBranch(t *testing.T, r delbRepo) string {
	t.Helper()
	return delbGit(t, r.env, r.remote, "for-each-ref", "--format=%(objectname)", "refs/heads/"+r.branch)
}

// requireKept asserts that nothing was deleted: the local branch and the
// remote branch still at the merged head, and the report names a leftover.
func requireKept(t *testing.T, r delbRepo, out string) {
	t.Helper()
	if got := delbLocalBranch(t, r); got == "" {
		t.Error("local branch deleted although nothing may be deleted")
	}
	if got := delbRemoteBranch(t, r); got != r.head {
		t.Errorf("remote branch deleted or moved (want %s): %q", r.head, got)
	}
	if !strings.Contains(out, "leftover") {
		t.Errorf("the block does not report the leftover:\n%s", out)
	}
}

// requireNoTemp asserts that the temporary directory of the block is gone.
func requireNoTemp(t *testing.T, r delbRepo) {
	t.Helper()
	entries, err := os.ReadDir(r.tmp)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("temporary directory left behind: %d entries in %s", len(entries), r.tmp)
	}
}

// Intent 0040 S24: a branch merged into origin/dev while the local dev is
// behind is deleted, locally and remotely.
func TestHostGitHubDeleteBranchRemovesAMergedBranchBehindTheLocalIntegrationBranch(t *testing.T) {
	t.Parallel()
	r := delbSetup(t, delbCase{merged: true})
	out, err := delbRun(t, r, "dev")
	if err != nil {
		t.Fatalf("delete block refused a branch merged into origin/dev: %v\n%s", err, out)
	}
	if strings.Contains(out, "leftover") {
		t.Errorf("merged branch reported as a leftover:\n%s", out)
	}
	if got := delbLocalBranch(t, r); got != "" {
		t.Errorf("local branch kept after the merge: %q", got)
	}
	if got := delbRemoteBranch(t, r); got != "" {
		t.Errorf("remote branch kept at the merged head: %q", got)
	}
}

// Intent 0040 S24: an unmerged branch is never deleted, locally or remotely.
func TestHostGitHubDeleteBranchKeepsAnUnmergedBranch(t *testing.T) {
	t.Parallel()
	r := delbSetup(t, delbCase{})
	out, err := delbRun(t, r, "dev")
	if err == nil {
		t.Fatalf("delete block reported success for a branch not merged into origin/dev:\n%s", out)
	}
	requireKept(t, r, out)
}

// Intent 0040 S24: a squash-merged branch is not merged into origin/dev, so
// git branch -d refuses it; the remote is kept too and the leftover is named.
func TestHostGitHubDeleteBranchKeepsASquashMergedBranch(t *testing.T) {
	t.Parallel()
	r := delbSetup(t, delbCase{squashed: true})
	out, err := delbRun(t, r, "dev")
	if err == nil {
		t.Fatalf("delete block reported success for a squash-merged branch:\n%s", out)
	}
	requireKept(t, r, out)
}

// Intent 0040 S24: a rebase-merged branch with a diverged integration branch
// is not an ancestor of origin/dev; both copies are kept and reported.
func TestHostGitHubDeleteBranchKeepsARebaseMergedBranchWithADivergedIntegrationBranch(t *testing.T) {
	t.Parallel()
	r := delbSetup(t, delbCase{rebased: true})
	out, err := delbRun(t, r, "dev")
	if err == nil {
		t.Fatalf("delete block reported success for a rebase-merged branch:\n%s", out)
	}
	requireKept(t, r, out)
}

// Intent 0040 S24: the remote branch moved past the merged head; nothing is
// deleted, locally or remotely, and the other SHA is reported.
func TestHostGitHubDeleteBranchKeepsARemoteThatMovedPastTheMergedHead(t *testing.T) {
	t.Parallel()
	r := delbSetup(t, delbCase{merged: true, remoteMoved: true})
	out, err := delbRun(t, r, "dev")
	if err == nil {
		t.Fatalf("delete block reported success although the remote moved past the merged head:\n%s", out)
	}
	if got := delbLocalBranch(t, r); got == "" {
		t.Error("local branch deleted although the remote moved past the merged head")
	}
	got := delbRemoteBranch(t, r)
	if got == "" {
		t.Fatal("remote branch deleted although it moved past the merged head")
	}
	if got == r.head {
		t.Errorf("remote branch still at the merged head after the move: %q", got)
	}
	if !strings.Contains(out, "leftover") {
		t.Errorf("the block does not report the leftover:\n%s", out)
	}
}

// Intent 0040 S24: when fetch fails, the temporary directory is removed and
// nothing is deleted; the leftover is reported with its reason.
func TestHostGitHubDeleteBranchDeletesNothingWhenFetchFails(t *testing.T) {
	t.Parallel()
	r := delbSetup(t, delbCase{merged: true})
	out, err := delbRun(t, r, "no-such-integration-branch")
	if err == nil {
		t.Fatalf("delete block reported success although fetch failed:\n%s", out)
	}
	requireKept(t, r, out)
	requireNoTemp(t, r)
}

// Intent 0040 S24: when git worktree add fails, the temporary directory is
// removed and nothing is deleted; the leftover is reported with its reason.
func TestHostGitHubDeleteBranchDeletesNothingWhenWorktreeAddFails(t *testing.T) {
	t.Parallel()
	r := delbSetup(t, delbCase{merged: true})
	// A regular file where git keeps its worktree registry makes worktree add fail after fetch.
	if err := os.WriteFile(filepath.Join(r.local, ".git", "worktrees"), []byte("blocks worktree add\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := delbRun(t, r, "dev")
	if err == nil {
		t.Fatalf("delete block reported success although worktree add failed:\n%s", out)
	}
	requireKept(t, r, out)
	requireNoTemp(t, r)
}
