package initcmd

import (
	"strings"
	"testing"
)

const gitignorePath = root + "/.gitignore"

// S6: a fresh init leaves gabo.local.yaml in .gitignore.
func TestInitAddsLocalLayerToGitignore(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{})
	out, err := runInit(t, s, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Files[gitignorePath]; got != "gabo.local.yaml\n" {
		t.Fatalf(".gitignore = %q", got)
	}
	if !strings.Contains(joined(out), "added gabo.local.yaml to .gitignore") {
		t.Fatalf("no .gitignore line:\n%s", joined(out))
	}
}

// S6: a second run adds no duplicate line and prints no .gitignore line.
func TestInitGitignoreSecondRunAddsNoDuplicate(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{})
	if _, err := runInit(t, s, "1.2.3"); err != nil {
		t.Fatal(err)
	}
	out, err := runInit(t, s, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Files[gitignorePath]; got != "gabo.local.yaml\n" {
		t.Fatalf(".gitignore = %q", got)
	}
	if strings.Contains(joined(out), ".gitignore") {
		t.Fatalf("second run mentions .gitignore:\n%s", joined(out))
	}
}

// S6: existing content is preserved byte for byte, with or without a final
// newline, and an existing entry is not repeated.
func TestInitGitignorePreservesExistingContent(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ name, before, after string }{
		{"with newline", "node_modules/\n.env\n", "node_modules/\n.env\ngabo.local.yaml\n"},
		{"no final newline", "node_modules/", "node_modules/\ngabo.local.yaml\n"},
		{"crlf", "a\r\n", "a\r\ngabo.local.yaml\n"},
		{"already listed", "a\ngabo.local.yaml\nb\n", "a\ngabo.local.yaml\nb\n"},
		{"listed with slash and spaces", "a\n  /gabo.local.yaml  \n", "a\n  /gabo.local.yaml  \n"},
		{"commented is not listed", "# gabo.local.yaml\n", "# gabo.local.yaml\ngabo.local.yaml\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newStore(map[string]string{gitignorePath: tt.before})
			if _, err := runInit(t, s, "1.2.3"); err != nil {
				t.Fatal(err)
			}
			if got := s.Files[gitignorePath]; got != tt.after {
				t.Fatalf(".gitignore = %q, want %q", got, tt.after)
			}
		})
	}
}

// dropStore accepts a write of .gitignore and keeps none of it, as a store
// that loses the bytes would.
type dropStore struct{ *memStore }

func (d dropStore) WriteFile(name string, data []byte) error {
	if name == gitignorePath {
		return nil
	}
	return d.memStore.WriteFile(name, data)
}

// The backup line is read back after it is written (intent 0047 S12): a line
// that did not persist is an error, never a success.
func TestGitignoreLineIsReadBack(t *testing.T) {
	t.Parallel()
	u := NewUseCase(dropStore{newStore(map[string]string{})}, catalog, Settings{ProjectDir: root})
	if _, err := u.addGitignoreLine(".gabo/backup/"); err == nil {
		t.Fatal("a .gitignore line that did not persist was reported as written")
	}
}
