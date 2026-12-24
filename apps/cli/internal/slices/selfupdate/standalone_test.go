package selfupdate

import (
	"slices"
	"strings"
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

// Intent 0047 S32: --yes replaces the terminal and the question, nothing else.
func TestYesUpdatesWithoutATerminalOrAQuestion(t *testing.T) {
	f := newFixture(t)
	f.s.Standalone, f.s.Interactive = true, false
	f.con.answer = "n"
	uc := NewUseCase(f.rel, f.bin, f.con, f.s)
	uc.AssumeYes()
	if lines, updated, err := uc.Update(t.Context(), want, have); err != nil || !updated {
		t.Fatalf("updated=%v err=%v lines=%q", updated, err, lines)
	}
	if len(f.con.asked) != 0 || f.bin.replaced[exe] != "new binary" {
		t.Fatalf("asked %q, replaced %q", f.con.asked, f.bin.replaced)
	}
}

func TestYesKeepsEveryOtherRefusal(t *testing.T) {
	for name, tc := range map[string]struct {
		reason string
		edit   func(*fixture)
	}{
		"CI":              {"CI is set", func(f *fixture) { f.s.CI = true }},
		"opt-out":         {"GABO_NO_SELF_UPDATE is set", func(f *fixture) { f.s.OptOut = true }},
		"package manager": {"installed by a package manager", func(f *fixture) { f.bin.exe = "/usr/bin/gabo" }},
		"no pinned key":   {"pins no release signing key", func(f *fixture) { f.s.PublicKey = "" }},
		"another signer":  {FailedPrefix, func(f *fixture) { f.s.PublicKey = newSigner(t).PublicKey() }},
		"other checksum": {FailedPrefix, func(f *fixture) {
			for url := range f.rel.files {
				if strings.HasSuffix(url, ".tar.gz") {
					f.rel.files[url] = tarball(t, map[string]string{"gabo": "changed"})
				}
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.s.Standalone, f.s.Yes = true, true
			tc.edit(f)
			assertUnchanged(t, f, tc.reason)
		})
	}
}

// gabo init never takes a yes: its self-update still asks.
func TestYesDoesNothingOutsideGaboUpdate(t *testing.T) {
	f := newFixture(t)
	f.s.Interactive = false
	uc := NewUseCase(f.rel, f.bin, f.con, f.s)
	uc.AssumeYes()
	if lines, updated, _ := uc.Update(t.Context(), want, have); updated || !strings.Contains(strings.Join(lines, "\n"), "not a terminal") {
		t.Fatalf("updated=%v lines=%q", updated, lines)
	}
}
