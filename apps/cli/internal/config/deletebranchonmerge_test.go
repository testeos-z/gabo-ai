package config

import (
	"strings"
	"testing"
)

// Intent 0040 S24 (d): repo.delete_branch_on_merge records the answer to the
// setup offer of the host's delete-branch-on-merge setting: yes or no; absent
// means not asked yet, and any other value fails.
func TestRepoDeleteBranchOnMergeKey(t *testing.T) {
	doc := func(v string) []byte {
		return []byte(strings.Replace(minimal, "integration_branch: dev\n", "integration_branch: dev\n  delete_branch_on_merge: "+v+"\n", 1))
	}
	for _, v := range []string{"yes", "no"} {
		cfg, err := Parse(doc(`"` + v + `"`))
		if err != nil {
			t.Fatalf("%s: %v", v, err)
		}
		if cfg.Repo.DeleteBranchOnMerge != v {
			t.Fatalf("%s: read %q", v, cfg.Repo.DeleteBranchOnMerge)
		}
	}
	if _, err := Parse(doc("maybe")); err == nil || !strings.Contains(err.Error(), "repo.delete_branch_on_merge") {
		t.Fatalf("maybe: error = %v; want one naming repo.delete_branch_on_merge", err)
	}
}
