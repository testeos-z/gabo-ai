package check

import (
	"strings"
	"testing"
)

// Intent 0040 S5 (question 10): a catalog skill without a DRI is reported.
func TestCatalogSkillWithoutDRIIsReported(t *testing.T) {
	t.Parallel()
	var r Report
	checkDRI(&r, []string{"gabo-a", "gabo-b"}, map[string]string{"gabo-a": "Leo"})
	if !r.Failed {
		t.Fatal("a catalog skill with no DRI passed")
	}
	if got := strings.Join(r.Lines, "\n"); !strings.Contains(got, "skill gabo-b has no DRI") {
		t.Fatalf("missing DRI line for gabo-b:\n%s", got)
	}
	if strings.Contains(strings.Join(r.Lines, "\n"), "gabo-a") {
		t.Fatal("a skill with a DRI was reported")
	}
}

func TestCatalogWithEveryDRIPasses(t *testing.T) {
	t.Parallel()
	var r Report
	checkDRI(&r, []string{"gabo-a"}, map[string]string{"gabo-a": "Leo"})
	if r.Failed {
		t.Fatalf("complete registry failed: %v", r.Lines)
	}
}
