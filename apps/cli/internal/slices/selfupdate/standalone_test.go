package selfupdate

import (
	"slices"
	"testing"
)

// gabo update (Standalone) replaces the binary, asks its own question and
// does not re-execute anything.
func TestStandaloneReplacesBinaryWithoutRestart(t *testing.T) {
	f := newFixture(t)
	f.s.Standalone = true
	lines, updated, err := f.run()
	if err != nil || !updated || lines != nil {
		t.Fatalf("updated=%v err=%v lines=%q", updated, err, lines)
	}
	wantQ := "gabo 9.0.0 is the latest release, you have 1.2.3. Update? This affects all your projects."
	if !slices.Equal(f.con.asked, []string{wantQ}) {
		t.Fatalf("asked %q", f.con.asked)
	}
	if got := f.bin.replaced[exe]; got != "new binary" {
		t.Fatalf("replaced = %q", f.bin.replaced)
	}
	if len(f.bin.execs) != 0 {
		t.Fatalf("standalone update re-executed %v", f.bin.execs)
	}
	if !slices.Equal(f.con.said, []string{"gabo updated 1.2.3 → 9.0.0"}) {
		t.Fatalf("said %q", f.con.said)
	}
}
