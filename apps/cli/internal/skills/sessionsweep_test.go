package skills

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// sweepScript is the session-start sweep of intent 0040 S24(b) and question 23.
const sweepScript = "gabo-assistant/scripts/session-sweep.sh"

// sweepPR is one record of gh pr list --state all --json ....
type sweepPR struct {
	Number      int    `json:"number"`
	State       string `json:"state"`
	BaseRefName string `json:"baseRefName"`
	HeadRefName string `json:"headRefName"`
	HeadRefOid  string `json:"headRefOid"`
}

// sweepRepo is a disposable repository: a bare remote, a seed clone that makes
// and pushes the branches, and the local checkout the sweep runs in. Its dev
// stays behind origin/dev after the first merge, as the T39 check expects.
type sweepRepo struct {
	env                       []string
	root, remote, seed, local string
	prs                       []sweepPR
	ledger                    []string
}

func newSweepRepo(t *testing.T) *sweepRepo {
	t.Helper()
	root := t.TempDir()
	r := &sweepRepo{
		env:    delbEnv(root),
		root:   root,
		remote: filepath.Join(root, "remote.git"),
		seed:   filepath.Join(root, "seed"),
		local:  filepath.Join(root, "gabo-ai"),
		prs:    []sweepPR{},
	}
	delbGit(t, r.env, root, "init", "-q", "--bare", "-b", "dev", r.remote)
	delbGit(t, r.env, root, "init", "-q", "-b", "dev", r.seed)
	delbGit(t, r.env, r.seed, "remote", "add", "origin", r.remote)
	delbCommit(t, r.env, r.seed, "a.txt", "chore: base")
	delbGit(t, r.env, r.seed, "push", "-q", "origin", "dev")
	delbGit(t, r.env, root, "clone", "-q", r.remote, r.local)
	return r
}

// pushBranch creates a branch from base in the seed and pushes it; the seed ends on dev.
func (r *sweepRepo) pushBranch(t *testing.T, name, base string) {
	t.Helper()
	delbGit(t, r.env, r.seed, "switch", "-q", "-c", name, base)
	delbGit(t, r.env, r.seed, "push", "-q", "-u", "origin", name)
	delbGit(t, r.env, r.seed, "switch", "-q", "dev")
}

// commitOn makes one commit on a new branch from base, pushes it with its
// upstream and returns the head SHA; the seed ends on dev.
func (r *sweepRepo) commitOn(t *testing.T, branch, base string) string {
	t.Helper()
	delbGit(t, r.env, r.seed, "switch", "-q", "-c", branch, base)
	delbCommit(t, r.env, r.seed, strings.ReplaceAll(branch, "/", "_")+".txt", branch)
	delbGit(t, r.env, r.seed, "push", "-q", "-u", "origin", branch)
	head := delbGit(t, r.env, r.seed, "rev-parse", "HEAD")
	delbGit(t, r.env, r.seed, "switch", "-q", "dev")
	return head
}

// merge lands branch into into with a merge commit, as a merged PR does.
func (r *sweepRepo) merge(t *testing.T, branch, into string) {
	t.Helper()
	delbGit(t, r.env, r.seed, "switch", "-q", into)
	delbGit(t, r.env, r.seed, "merge", "-q", "--no-ff", "-m", "Merge pull request", branch)
	delbGit(t, r.env, r.seed, "push", "-q", "origin", into)
	delbGit(t, r.env, r.seed, "switch", "-q", "dev")
}

// squash lands branch on dev as one new commit: its head is not in origin/dev.
func (r *sweepRepo) squash(t *testing.T, branch string) {
	t.Helper()
	delbGit(t, r.env, r.seed, "switch", "-q", "dev")
	delbGit(t, r.env, r.seed, "merge", "-q", "--squash", branch)
	delbGit(t, r.env, r.seed, "commit", "-q", "-m", "feat: squashed "+branch)
	delbGit(t, r.env, r.seed, "push", "-q", "origin", "dev")
}

// pushMore pushes one commit to the remote branch after its merge.
func (r *sweepRepo) pushMore(t *testing.T, branch string) {
	t.Helper()
	delbGit(t, r.env, r.seed, "switch", "-q", branch)
	delbCommit(t, r.env, r.seed, "late_"+strings.ReplaceAll(branch, "/", "_")+".txt", "fix: after the merge")
	delbGit(t, r.env, r.seed, "push", "-q", "origin", branch)
	delbGit(t, r.env, r.seed, "switch", "-q", "dev")
}

func (r *sweepRepo) addPR(number int, state, base, branch, oid string) {
	r.prs = append(r.prs, sweepPR{Number: number, State: state, BaseRefName: base, HeadRefName: branch, HeadRefOid: oid})
}

// localBranches fetches the remote and gives the local checkout a branch with
// upstream for each name, as a task worktree of this checkout would have.
func (r *sweepRepo) localBranches(t *testing.T, names ...string) {
	t.Helper()
	delbGit(t, r.env, r.local, "fetch", "-q", "origin")
	for _, n := range names {
		delbGit(t, r.env, r.local, "branch", n, "origin/"+n)
	}
}

// sweep runs the helper on the local checkout with the PR records and ledger of r.
func (r *sweepRepo) sweep(t *testing.T) string {
	t.Helper()
	prs := filepath.Join(r.root, "prs.json")
	ledger := filepath.Join(r.root, "ledger.txt")
	b, err := json.Marshal(r.prs)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(prs, b, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ledger, []byte(strings.Join(r.ledger, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", sweepScript, "--repo", r.local, "--integration", "dev", "--prs", prs, "--ledger", ledger)
	cmd.Env = r.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("session-sweep.sh: %v\n%s", err, out)
	}
	return string(out)
}

// sweepExists reports whether branch is still on the remote and in the local checkout.
func sweepExists(t *testing.T, r *sweepRepo, branch string) (remote, local bool) {
	t.Helper()
	remote = delbGit(t, r.env, r.local, "ls-remote", "--heads", "origin", "refs/heads/"+branch) != ""
	local = delbGit(t, r.env, r.local, "branch", "--list", branch) != ""
	return remote, local
}

// Intent 0040 S24(b) and question 23: the sweep deletes only owned branches
// whose PR is MERGED with the remote at the merged head, through the T39
// delete-branch check against the PR's accepted base; every other leftover is
// listed with its reason and kept.
func TestSessionSweepDeletesOnlyOwnedMergedBranchesAndListsEveryOtherLeftover(t *testing.T) {
	t.Parallel()
	r := newSweepRepo(t)

	h := r.commitOn(t, "task/1-merged", "dev")
	r.merge(t, "task/1-merged", "dev")
	r.addPR(1, "MERGED", "dev", "task/1-merged", h)

	h = r.commitOn(t, "docs/0040-doc", "dev")
	r.merge(t, "docs/0040-doc", "dev")
	r.addPR(2, "MERGED", "dev", "docs/0040-doc", h)

	h = r.commitOn(t, "task/3-open", "dev")
	r.addPR(3, "OPEN", "dev", "task/3-open", h)

	h = r.commitOn(t, "task/4-moved", "dev")
	r.merge(t, "task/4-moved", "dev")
	r.addPR(4, "MERGED", "dev", "task/4-moved", h)
	r.pushMore(t, "task/4-moved")

	h = r.commitOn(t, "task/5-squash", "dev")
	r.squash(t, "task/5-squash")
	r.addPR(5, "MERGED", "dev", "task/5-squash", h)

	h = r.commitOn(t, "feature/6-other", "dev")
	r.merge(t, "feature/6-other", "dev")
	r.addPR(6, "MERGED", "dev", "feature/6-other", h)

	h = r.commitOn(t, "feature/7-ledger", "dev")
	r.merge(t, "feature/7-ledger", "dev")
	r.addPR(7, "MERGED", "dev", "feature/7-ledger", h)
	r.ledger = append(r.ledger, "feature/7-ledger")

	r.pushBranch(t, "0040-x", "dev")
	h = r.commitOn(t, "task/8-intent", "0040-x")
	r.merge(t, "task/8-intent", "0040-x")
	r.addPR(8, "MERGED", "0040-x", "task/8-intent", h)

	h = r.commitOn(t, "task/9-main", "dev")
	r.addPR(9, "MERGED", "main", "task/9-main", h)

	r.localBranches(t, "task/1-merged", "task/3-open", "task/4-moved", "task/5-squash",
		"feature/6-other", "feature/7-ledger", "0040-x", "task/8-intent", "task/9-main")
	out := r.sweep(t)

	cases := []struct {
		branch, reason string
		kept           bool
	}{
		{"task/1-merged", "", false},
		{"docs/0040-doc", "", false},
		{"task/3-open", "no merged PR", true},
		{"task/4-moved", "remote moved past the merged head", true},
		{"task/5-squash", "not merged into origin/dev", true},
		{"feature/6-other", "not owned", true},
		{"feature/7-ledger", "", false},
		{"task/8-intent", "", false},
		{"task/9-main", "not an accepted base", true},
		{"0040-x", "not owned", true},
	}
	for _, c := range cases {
		remote, local := sweepExists(t, r, c.branch)
		if c.kept {
			if !remote || !local {
				t.Errorf("%s: deleted, want kept (remote %v, local %v)", c.branch, remote, local)
			}
			if !strings.Contains(out, "leftover: "+c.branch+" kept, ") || !strings.Contains(out, c.reason) {
				t.Errorf("%s: no leftover line with reason %q in:\n%s", c.branch, c.reason, out)
			}
			continue
		}
		if remote || local {
			t.Errorf("%s: kept (remote %v, local %v), want deleted", c.branch, remote, local)
		}
		if !strings.Contains(out, "removed: "+c.branch) {
			t.Errorf("%s: no removed line in:\n%s", c.branch, out)
		}
	}
}

// Intent 0040 S24(b): a merged branch checked out in a worktree under
// <repo>-worktrees loses the worktree first; a worktree elsewhere stays and
// keeps its branch.
func TestSessionSweepRemovesMergedWorktreesOnlyUnderTheWorktreesFolder(t *testing.T) {
	t.Parallel()
	r := newSweepRepo(t)
	h := r.commitOn(t, "task/10-wave", "dev")
	r.merge(t, "task/10-wave", "dev")
	r.addPR(10, "MERGED", "dev", "task/10-wave", h)
	h = r.commitOn(t, "task/11-outside", "dev")
	r.merge(t, "task/11-outside", "dev")
	r.addPR(11, "MERGED", "dev", "task/11-outside", h)
	r.localBranches(t, "task/10-wave", "task/11-outside")

	inFolder := filepath.Join(r.root, "gabo-ai-worktrees", "I0040", "T10")
	outside := filepath.Join(r.root, "elsewhere", "T11")
	delbGit(t, r.env, r.local, "worktree", "add", "-q", inFolder, "task/10-wave")
	delbGit(t, r.env, r.local, "worktree", "add", "-q", outside, "task/11-outside")
	out := r.sweep(t)

	if _, err := os.Stat(inFolder); !os.IsNotExist(err) {
		t.Errorf("worktree under <repo>-worktrees kept (stat err %v)", err)
	}
	if remote, local := sweepExists(t, r, "task/10-wave"); remote || local {
		t.Errorf("task/10-wave kept after its worktree was removed (remote %v, local %v)", remote, local)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Errorf("worktree outside <repo>-worktrees removed: %v", err)
	}
	if remote, local := sweepExists(t, r, "task/11-outside"); !remote || !local {
		t.Errorf("task/11-outside deleted while its worktree stays (remote %v, local %v)", remote, local)
	}
	if !strings.Contains(out, "task/11-outside kept, worktree") || !strings.Contains(out, "is outside") {
		t.Errorf("no leftover line for the worktree outside the folder in:\n%s", out)
	}
}

// Intent 0040 S24(b), T42: the helper ships with the catalog and only the assistant
// Session Start calls it.
func TestSessionSweepShipsWithTheCatalogAndIsWiredIntoTheAssistantOnly(t *testing.T) {
	t.Parallel()
	files, err := Files()
	if err != nil {
		t.Fatal(err)
	}
	shipped := false
	for _, f := range files {
		if f.Path == sweepScript {
			shipped = true
			continue
		}
		if strings.HasSuffix(f.Path, ".md") && f.Path != "gabo-assistant/SKILL.md" && strings.Contains(string(f.Data), "session-sweep") {
			t.Errorf("%s calls the session sweep; only gabo-assistant Session Start calls it (S24(b))", f.Path)
		}
	}
	if !shipped {
		t.Errorf("%s is not embedded in the catalog", sweepScript)
	}
}

// Intent 0040 S24(a) and D13: no force and no force-delete, anywhere in the helper.
func TestSessionSweepNeverForceDeletes(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(sweepScript)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"branch -D", "--force", "push -f", "--prune"} {
		if strings.Contains(string(b), bad) {
			t.Errorf("%s contains %q", sweepScript, bad)
		}
	}
}
