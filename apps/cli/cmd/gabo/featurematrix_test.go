package main

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
)

// Intent 0037 S7 and plan T2 (decision D6): docs/feature-matrix.md lists every
// runnable gabo CLI command and every catalog skill against the four engines.
// This is the drift check: it fails on a command or skill missing from or extra
// in the matrix, on a cell that is not full, partial or not covered, and on a
// partial or not covered cell whose one-line reason cites no source file or TRD
// section. Command groups (config) are help-only and carry no row.

const featureMatrixPath = "../../../../docs/feature-matrix.md"

var matrixEngines = []string{"Claude Code", "Codex", "OpenCode", "Pi"}

type matrixRow struct {
	name  string
	cells []string
}

func TestFeatureMatrixMatchesTheCLIAndTheCatalog(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(featureMatrixPath)
	if err != nil {
		t.Fatalf("read %s: %v", featureMatrixPath, err)
	}
	doc := string(raw)
	commands := cliCommandPaths(newRootCommand(deps{version: "test"}), "gabo")
	checkMatrixSection(t, doc, "Commands", "command", commands)
	checkMatrixSection(t, doc, "Skills", "skill", skills.Names())
}

// cliCommandPaths lists the runnable commands of the tree, such as "gabo config show".
func cliCommandPaths(cmd *cobra.Command, prefix string) []string {
	var paths []string
	for _, c := range cmd.Commands() {
		if c.Hidden || c.Name() == "help" || c.Name() == "completion" {
			continue
		}
		path := prefix + " " + c.Name()
		if len(c.Commands()) == 0 {
			paths = append(paths, path)
		}
		paths = append(paths, cliCommandPaths(c, path)...)
	}
	slices.Sort(paths)
	return paths
}

func checkMatrixSection(t *testing.T, doc, heading, keyword string, want []string) {
	t.Helper()
	header, rows := matrixSection(doc, heading)
	if !slices.Equal(header, append([]string{keyword}, matrixEngines...)) {
		t.Errorf("## %s header = %v, want %v", heading, header, append([]string{keyword}, matrixEngines...))
	}
	var got []string
	seen := map[string]bool{}
	for _, row := range rows {
		if seen[row.name] {
			t.Errorf("## %s lists %q twice", heading, row.name)
		}
		seen[row.name] = true
		got = append(got, row.name)
		if len(row.cells) != len(matrixEngines) {
			t.Errorf("## %s %q has %d engine cells, want %d", heading, row.name, len(row.cells), len(matrixEngines))
			continue
		}
		for i, cell := range row.cells {
			checkMatrixCell(t, heading, row.name, matrixEngines[i], cell)
		}
	}
	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("## %s misses %q: add its row to docs/feature-matrix.md", heading, w)
		}
	}
	for _, g := range got {
		if !slices.Contains(want, g) {
			t.Errorf("## %s lists %q, which the CLI or the catalog does not have", heading, g)
		}
	}
}

// matrixSection returns the header cells and the rows of the table under "## heading".
func matrixSection(doc, heading string) ([]string, []matrixRow) {
	var header []string
	var rows []matrixRow
	in := false
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(line, "## ") {
			in = strings.TrimSpace(strings.TrimPrefix(line, "## ")) == heading
			continue
		}
		if !in || !strings.HasPrefix(line, "|") {
			continue
		}
		parts := strings.Split(strings.Trim(line, "|"), "|")
		cells := make([]string, 0, len(parts))
		for _, p := range parts {
			cells = append(cells, strings.TrimSpace(p))
		}
		if strings.HasPrefix(cells[0], "---") {
			continue
		}
		if header == nil {
			header = cells
			continue
		}
		rows = append(rows, matrixRow{name: strings.Trim(cells[0], "`"), cells: cells[1:]})
	}
	return header, rows
}

func checkMatrixCell(t *testing.T, heading, name, engine, cell string) {
	t.Helper()
	value, reason, hasReason := strings.Cut(cell, ":")
	value = strings.TrimSpace(value)
	reason = strings.TrimSpace(reason)
	switch value {
	case "full":
		if hasReason {
			t.Errorf("## %s %q %s: full takes no reason, got %q", heading, name, engine, cell)
		}
	case "partial", "not covered":
		if !hasReason || reason == "" {
			t.Errorf("## %s %q %s: %s needs a one-line reason", heading, name, engine, value)
		} else if !citesSource(reason) {
			t.Errorf("## %s %q %s: reason cites no source file or TRD section: %q", heading, name, engine, reason)
		}
	default:
		t.Errorf("## %s %q %s: cell %q is not full, partial or not covered", heading, name, engine, cell)
	}
}

// citesSource reports whether a reason names a repository file path or a TRD section.
func citesSource(reason string) bool {
	if strings.Contains(reason, "TRD ") {
		return true
	}
	for _, f := range strings.Fields(reason) {
		f = strings.Trim(f, "(),;")
		if i := strings.LastIndex(f, "/"); i >= 0 && strings.Contains(f[i:], ".") {
			return true
		}
	}
	return false
}
