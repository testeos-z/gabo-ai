package skills

import (
	"slices"
	"testing"
)

// Intent 0040 S5 (question 10): every catalog skill names a DRI, and the
// registry names no skill the catalog does not ship.
func TestEveryCatalogSkillNamesADRI(t *testing.T) {
	t.Parallel()
	names := Names()
	for _, n := range names {
		if DRI[n] == "" {
			t.Errorf("catalog skill %s has no DRI in dri.go", n)
		}
	}
	for n := range DRI {
		if !slices.Contains(names, n) {
			t.Errorf("dri.go names %s, which the catalog does not ship", n)
		}
	}
}
