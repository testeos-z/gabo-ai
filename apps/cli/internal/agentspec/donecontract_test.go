package agentspec

import (
	"testing"
	"testing/fstest"
)

func TestCheckDoneContract(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		doc  string
		ok   bool
	}{
		{"bullet under the heading", "---\nname: s\n---\n## Done contract\n\n- `go test ./...` exits 0\n", true},
		{"no section", "## Hard Rules\n\n- rule\n", false},
		{"section with no bullet", "## Done contract\n\nprose only\n", false},
		{"bullet under another heading does not count", "## Done contract\n\nprose\n\n## Output Contract\n\n- not a check\n", false},
		{"blank bullet does not count", "## Done contract\n\n- \n", false},
	}
	for _, c := range cases {
		root := fstest.MapFS{"s/SKILL.md": {Data: []byte(c.doc)}}
		if err := CheckDoneContract(root, "s/SKILL.md"); (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want ok=%v", c.name, err, c.ok)
		}
	}
}

func TestCheckDoneContractMissingSkill(t *testing.T) {
	t.Parallel()
	if err := CheckDoneContract(fstest.MapFS{}, "s/SKILL.md"); err == nil {
		t.Fatal("a missing skill passed the done contract check")
	}
}
