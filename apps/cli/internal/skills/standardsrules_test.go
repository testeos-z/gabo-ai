package skills

import (
	"os/exec"
	"testing"
)

// Intent 0040 S23 (plan T14): the rule scripts of gabo-standards and their red/green
// and baseline tests run in CI through go test.
func TestStandardsRuleScripts(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skipf("bash not found: %v", err)
	}
	for _, test := range []string{
		"gabo-standards/scripts/tests/go-package-comment.test.sh",
		"gabo-standards/scripts/tests/standards.test.sh",
	} {
		out, err := exec.Command("bash", test).CombinedOutput()
		if err != nil {
			t.Errorf("%s: %v\n%s", test, err, out)
		}
	}
}
