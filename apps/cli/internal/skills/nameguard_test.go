package skills

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Intent 0045 S9 (plan T7): no product name on a user-facing surface. The
// surfaces are the skill source tree, the Go string literals that gabo prints
// or writes (engineconfig, initcmd and check: refusal, init report, guardrails
// lines, check lines) and the four documents of T6. Go comments and identifiers,
// test files, fixtures and historical documents are not surfaces.

// forbiddenName matches the third-party stack that gabo must not name on those
// surfaces (owner request, 2026-12-17: gabo does not mention the stack).
var forbiddenName = regexp.MustCompile(`(?i)gentle|engram|pi-web-access`)

// nameguardAllowlist holds one "identifier<TAB>reason" line per exception.
const nameguardAllowlist = "testdata/nameguard-allowlist.txt"

// nameguardRepo is the repository root, relative to this package directory.
const nameguardRepo = "../../../.."

// nameguardDocs are the documents of T6 that leave the company.
var nameguardDocs = []string{
	"README.md",
	"docs/compatibility.md",
	"docs/setup-prompt.md",
	"packages/pi/README.md",
}

// nameguardPrinted are the packages whose string literals gabo prints or writes.
var nameguardPrinted = []string{
	"../engineconfig",
	"../slices/initcmd",
	"../slices/check",
}

// surface is one unit of user-facing text and where it sits.
type surface struct {
	where string
	text  string
}

// allowEntry is one exception: an identifier that a third party defines, or a
// path gabo writes for it, and the reason it may stay.
type allowEntry struct {
	id     string
	reason string
}

// nameguardLoadAllowlist parses the allowlist. Malformed lines (no tab, or an empty
// identifier or reason) are returned apart and allow nothing.
func nameguardLoadAllowlist(t *testing.T) ([]allowEntry, []string) {
	t.Helper()
	b, err := os.ReadFile(nameguardAllowlist)
	if err != nil {
		t.Fatalf("%s: %v", nameguardAllowlist, err)
	}
	var entries []allowEntry
	var malformed []string
	for _, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		id, reason, ok := strings.Cut(line, "\t")
		if !ok || strings.TrimSpace(id) == "" || strings.TrimSpace(reason) == "" {
			malformed = append(malformed, line)
			continue
		}
		entries = append(entries, allowEntry{id: id, reason: strings.TrimSpace(reason)})
	}
	return entries, malformed
}

// nameguardNamesOutside returns the forbidden names left in text once every
// allowlisted identifier is removed. Longer identifiers go first, so that
// npm:gentle-pi is removed before gentle-pi.
func nameguardNamesOutside(text string, allow []allowEntry) []string {
	ids := make([]string, 0, len(allow))
	for _, a := range allow {
		ids = append(ids, a.id)
	}
	sort.SliceStable(ids, func(i, j int) bool { return len(ids[i]) > len(ids[j]) })
	for _, id := range ids {
		text = strings.ReplaceAll(text, id, "")
	}
	return forbiddenName.FindAllString(text, -1)
}

// nameguardFirstLine returns the first line of text that names a forbidden term.
func nameguardFirstLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if forbiddenName.MatchString(line) {
			line = strings.TrimSpace(line)
			if len(line) > 200 {
				line = line[:200] + "..."
			}
			return line
		}
	}
	return ""
}

// nameguardCheck fails for each surface that names a product outside the allowlist.
func nameguardCheck(t *testing.T, surfaces []surface, allow []allowEntry) {
	t.Helper()
	for _, s := range surfaces {
		if hits := nameguardNamesOutside(s.text, allow); len(hits) > 0 {
			t.Errorf("%s names %q: %s", s.where, hits, nameguardFirstLine(s.text))
		}
	}
}

// nameguardSkillSurfaces returns every skill file of this source tree (Go code,
// tests and testdata excluded) as its path and each of its lines.
func nameguardSkillSurfaces(t *testing.T) []surface {
	t.Helper()
	fsys := os.DirFS(".")
	var out []surface
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" || d.Name() == "tests" {
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".go") {
			return nil
		}
		out = append(out, surface{where: p + " (file name)", text: p})
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(b), "\n") {
			out = append(out, surface{where: fmt.Sprintf("%s:%d", p, i+1), text: line})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// nameguardPrintedSurfaces returns each Go string literal of the printed packages.
// Comments, identifiers and test files are not literals of the text gabo prints.
func nameguardPrintedSurfaces(t *testing.T) []surface {
	t.Helper()
	fset := token.NewFileSet()
	var out []surface
	for _, dir := range nameguardPrinted {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				v, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				out = append(out, surface{where: fset.Position(lit.Pos()).String(), text: v})
				return true
			})
		}
	}
	return out
}

// nameguardDocSurfaces returns each line of the four documents of T6.
func nameguardDocSurfaces(t *testing.T) []surface {
	t.Helper()
	var out []surface
	for _, rel := range nameguardDocs {
		b, err := os.ReadFile(filepath.Join(nameguardRepo, rel))
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			out = append(out, surface{where: fmt.Sprintf("%s:%d", rel, i+1), text: line})
		}
	}
	return out
}

// nameguardPiDocSurfaces returns each line of the Markdown documents of the Pi
// package, skills included (intent 0045 S9, owner request 2026-12-18): what a
// Pi user reads. Test code is not a surface here.
func nameguardPiDocSurfaces(t *testing.T) []surface {
	t.Helper()
	root := filepath.Join(nameguardRepo, "packages", "pi")
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" {
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".md") {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no packages/pi Markdown documents found")
	}
	var out []surface
	for _, file := range files {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		rel, err := filepath.Rel(root, file)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			out = append(out, surface{where: fmt.Sprintf("packages/pi/%s:%d", filepath.ToSlash(rel), i+1), text: line})
		}
	}
	return out
}

// The Pi package documents take no allowlist: an identifier that a third party
// defines stays in test code only (intent 0045 D2), so no entry here can hide it.
func TestNameguardPiPackageDocsNameNoProduct(t *testing.T) {
	t.Parallel()
	nameguardCheck(t, nameguardPiDocSurfaces(t), nil)
}

func TestNameguardSkillSourceNamesNoProduct(t *testing.T) {
	t.Parallel()
	allow, _ := nameguardLoadAllowlist(t)
	nameguardCheck(t, nameguardSkillSurfaces(t), allow)
}

func TestNameguardPrintedTextNamesNoProduct(t *testing.T) {
	t.Parallel()
	allow, _ := nameguardLoadAllowlist(t)
	nameguardCheck(t, nameguardPrintedSurfaces(t), allow)
}

func TestNameguardDocumentsNameNoProduct(t *testing.T) {
	t.Parallel()
	allow, _ := nameguardLoadAllowlist(t)
	nameguardCheck(t, nameguardDocSurfaces(t), allow)
}

func TestNameguardAllowlistHasReasons(t *testing.T) {
	t.Parallel()
	_, malformed := nameguardLoadAllowlist(t)
	for _, line := range malformed {
		t.Errorf("%s: entry without an identifier and a reason: %q", nameguardAllowlist, line)
	}
}

func TestNameguardAllowlistEntriesAreUsed(t *testing.T) {
	t.Parallel()
	allow, _ := nameguardLoadAllowlist(t)
	var all []surface
	all = append(all, nameguardSkillSurfaces(t)...)
	all = append(all, nameguardPrintedSurfaces(t)...)
	all = append(all, nameguardDocSurfaces(t)...)
	for _, a := range allow {
		used := false
		for _, s := range all {
			if strings.Contains(s.text, a.id) {
				used = true
				break
			}
		}
		if !used {
			t.Errorf("allowlist entry %q matches no surface: remove it", a.id)
		}
	}
}
