package skills

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// hostGitHubDeleteBranch returns the whole "### delete branch" section of the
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
// branch from a detached HEAD at origin/<integration branch>, with lower-case
// -d only, and the adapter still names the accepted base before the delete.
func TestHostGitHubDeleteBranchChecksTheMergeAgainstTheIntegrationBranch(t *testing.T) {
	t.Parallel()
	section, script := hostGitHubDeleteBranch(t)
	requireIn(t, "host-github.md ### delete branch", section, []string{
		"an accepted base (the intent branch or `$B`)",
		"origin/<integration branch>",
		"local `origin/<branch>` tracking ref",
		"--prune",
		"leftover",
	})
	requireIn(t, "host-github.md delete branch script", script, []string{
		"git fetch origin <integration branch>",
		"git worktree add --detach",
		"origin/<integration branch>",
		"git branch -d <branch>",
		"git ls-remote --heads origin <branch>",
		"<headRefOid>",
	})
	if strings.Contains(section, "branch -D") || strings.Contains(script, "-D") {
		t.Error("host-github.md ### delete branch: must never force-delete a branch (-D)")
	}
}

// delbCase selects the repository state of one delete-branch scenario.
type delbCase struct {
	merged      bool // the task PR merged into origin/dev
	remoteMoved bool // a commit was pushed to the remote task branch after the merge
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

// delbSetup builds a bare remote, a seed clone that makes the task branch and
// the merge, and a local clone whose dev stays behind origin/dev. The local
// task branch has no upstream, as after a remote auto-delete and a prune.
func delbSetup(t *testing.T, c delbCase) (env []string, local, branch, head, remote string) {
	t.Helper()
	root := t.TempDir()
	env = delbEnv(root)
	remote = filepath.Join(root, "remote.git")
	seed := filepath.Join(root, "seed")
	local = filepath.Join(root, "local")
	branch = "task/1238-delete-check"
	delbGit(t, env, root, "init", "-q", "--bare", "-b", "dev", remote)
	delbGit(t, env, root, "init", "-q", "-b", "dev", seed)
	delbGit(t, env, seed, "remote", "add", "origin", remote)
	delbCommit(t, env, seed, "a.txt", "chore: base")
	delbGit(t, env, seed, "push", "-q", "origin", "dev")
	delbGit(t, env, root, "clone", "-q", remote, local)
	delbGit(t, env, seed, "switch", "-q", "-c", branch)
	delbCommit(t, env, seed, "b.txt", "feat: task")
	delbGit(t, env, seed, "push", "-q", "-u", "origin", branch)
	head = delbGit(t, env, seed, "rev-parse", "HEAD")
	if c.merged {
		delbGit(t, env, seed, "switch", "-q", "dev")
		delbGit(t, env, seed, "merge", "-q", "--no-ff", "-m", "Merge pull request", branch)
		delbGit(t, env, seed, "push", "-q", "origin", "dev")
	}
	if c.remoteMoved {
		delbGit(t, env, seed, "switch", "-q", branch)
		delbCommit(t, env, seed, "c.txt", "fix: after the merge")
		delbGit(t, env, seed, "push", "-q", "origin", branch)
	}
	delbGit(t, env, local, "fetch", "-q", "origin")
	delbGit(t, env, local, "branch", branch, head)
	return env, local, branch, head, remote
}

// delbScript returns the delete-branch block as the adapter states it, with
// the placeholders filled. Lines that call gh are the read gate the agent runs
// itself; this test covers the git steps only.
func delbScript(t *testing.T, branch, head string) string {
	t.Helper()
	_, block := hostGitHubDeleteBranch(t)
	var keep []string
	for _, line := range strings.Split(block, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "gh ") {
			continue
		}
		keep = append(keep, line)
	}
	r := strings.NewReplacer("<integration branch>", "dev", "<branch>", branch, "<headRefOid>", head)
	return r.Replace(strings.Join(keep, "\n"))
}

// delbRun runs the block with bash -e in the local clone, as an agent would,
// and reports whether any step refused.
func delbRun(t *testing.T, env []string, local, script string) error {
	t.Helper()
	cmd := exec.Command("bash", "-e", "-c", script)
	cmd.Dir = local
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("delete block output:\n%s", out)
	}
	return err
}

func delbLocalBranch(t *testing.T, env []string, local, branch string) string {
	t.Helper()
	return delbGit(t, env, local, "branch", "--list", branch)
}

func delbRemoteBranch(t *testing.T, env []string, remote, branch string) string {
	t.Helper()
	return delbGit(t, env, remote, "for-each-ref", "--format=%(objectname)", "refs/heads/"+branch)
}

// Intent 0040 S24: a branch merged into origin/dev while the local dev is
// behind is deleted, locally and remotely, with the lower-case -d.
func TestHostGitHubDeleteBranchRemovesAMergedBranchBehindTheLocalIntegrationBranch(t *testing.T) {
	t.Parallel()
	env, local, branch, head, remote := delbSetup(t, delbCase{merged: true})
	if err := delbRun(t, env, local, delbScript(t, branch, head)); err != nil {
		t.Fatalf("delete block refused a branch merged into origin/dev: %v", err)
	}
	if got := delbLocalBranch(t, env, local, branch); got != "" {
		t.Errorf("local branch %s kept after the merge: %q", branch, got)
	}
	if got := delbRemoteBranch(t, env, remote, branch); got != "" {
		t.Errorf("remote branch %s kept at the merged head: %q", branch, got)
	}
}

// Intent 0040 S24: an unmerged branch is never deleted, locally or remotely.
func TestHostGitHubDeleteBranchKeepsAnUnmergedBranch(t *testing.T) {
	t.Parallel()
	env, local, branch, head, remote := delbSetup(t, delbCase{})
	if err := delbRun(t, env, local, delbScript(t, branch, head)); err == nil {
		t.Fatal("delete block deleted a branch that is not merged into origin/dev")
	}
	if got := delbLocalBranch(t, env, local, branch); got == "" {
		t.Error("local branch of an unmerged task was deleted")
	}
	if got := delbRemoteBranch(t, env, remote, branch); got != head {
		t.Errorf("remote branch of an unmerged task moved or was deleted: %q", got)
	}
}

// Intent 0040 S24: the remote branch is deleted only while it still points at
// the merged head; another SHA is kept and reported as a leftover.
func TestHostGitHubDeleteBranchKeepsARemoteThatMovedPastTheMergedHead(t *testing.T) {
	t.Parallel()
	env, local, branch, head, remote := delbSetup(t, delbCase{merged: true, remoteMoved: true})
	if err := delbRun(t, env, local, delbScript(t, branch, head)); err != nil {
		t.Fatalf("delete block refused a merged local branch: %v", err)
	}
	if got := delbLocalBranch(t, env, local, branch); got != "" {
		t.Errorf("local branch %s kept after the merge: %q", branch, got)
	}
	got := delbRemoteBranch(t, env, remote, branch)
	if got == "" {
		t.Fatal("remote branch deleted although it moved past the merged head")
	}
	if got == head {
		t.Errorf("remote branch still at the merged head after the move: %q", got)
	}
}
