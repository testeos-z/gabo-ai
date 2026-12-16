package skills

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Intent 0040 S23 (plan T13): the gabo-standards skill turns the project's
// mandatory standards into deterministic checks for every artifact kind. Its
// text and its per-kind references are pinned here; the rules and their tests
// come with T14.

const standardsSkill = "gabo-standards/SKILL.md"

// standardsKinds lists the reference file of each artifact kind of S23.
var standardsKinds = []string{"code.md", "docs-and-prose.md", "design.md", "data-and-config.md", "process.md", "product-rules.md"}

func TestStandardsSkillStatesTheRules(t *testing.T) {
	t.Parallel()
	requireIn(t, standardsSkill, readCatalog(t, standardsSkill), []string{
		"is mandatory in `docs/product/CONVENTIONS.md`",
		"A report-only convention gets no rule.",
		"Written standards first, mined patterns second.",
		"ask the owner to confirm a mined pattern when its evidence is weak",
		"One question at a time.",
		"One offer at a time.",
		"A new dependency or tool needs the owner's approval.",
		"Nothing is installed until the owner approves.",
		"A standard that no deterministic rule can check becomes a rubric item of the S12 review.",
		"A rule must match exactly, or the standard is skipped with a reason.",
		"Each rule is proved red, then green, and that proof is kept as a rule test.",
		"Existing violations go into a baseline that only shrinks.",
		"never grows without the owner's approval",
		"load on demand",
	})
}

func TestStandardsTryTheRungsInOrder(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, standardsSkill)
	last := -1
	for _, rung := range []string{"type checker or formatter", "built-in rule", "configurable rule", "community plugin", "local custom rule", "new tool"} {
		i := strings.Index(doc, "`"+rung+"`")
		if i <= last {
			t.Fatalf("%s: rung %q at %d, want after %d", standardsSkill, rung, i, last)
		}
		last = i
	}
}

func TestStandardsReferencesCoverEachKind(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, standardsSkill)
	for _, kind := range standardsKinds {
		rel := "gabo-standards/references/" + kind
		if !strings.Contains(doc, "references/"+kind) {
			t.Errorf("%s: no link to references/%s", standardsSkill, kind)
		}
		if body := readCatalog(t, rel); !strings.Contains(body, "Done when") {
			t.Errorf("%s: no completion criterion (Done when)", rel)
		}
	}
}

func TestStandardsCreditsTheSource(t *testing.T) {
	t.Parallel()
	requireIn(t, standardsSkill, readCatalog(t, standardsSkill), []string{"CodelyTV/agent-harness", "deterministify", "MIT"})
}

// standardsBoundary splits text after each sentence end, as the digests of the
// source were made: lower case, single spaces, sentences of 40 characters or more.
var standardsBoundary = regexp.MustCompile(`[.!?] `)

func sentenceDigests(text string) []string {
	flat := strings.ToLower(strings.Join(strings.Fields(text), " "))
	var out []string
	for _, s := range strings.Split(standardsBoundary.ReplaceAllString(flat, "$0\n"), "\n") {
		s = strings.TrimSpace(s)
		if len(s) < 40 {
			continue
		}
		sum := sha256.Sum256([]byte(s))
		out = append(out, hex.EncodeToString(sum[:]))
	}
	return out
}

// TestStandardsCopiesNoSentenceOfTheSource compares SHA-256 digests of
// sentences, never the source text, so no third-party sentence sits in the repo.
func TestStandardsCopiesNoSentenceOfTheSource(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("testdata", "deterministify-sentences.sha256"))
	if err != nil {
		t.Fatal(err)
	}
	source := map[string]bool{}
	for _, d := range strings.Fields(string(raw)) {
		source[d] = true
	}
	if len(source) < 20 {
		t.Fatalf("source digests: %d, want the sentences of the whole source", len(source))
	}
	files := []string{standardsSkill}
	for _, kind := range standardsKinds {
		files = append(files, "gabo-standards/references/"+kind)
	}
	for _, f := range files {
		for _, d := range sentenceDigests(readCatalog(t, f)) {
			if source[d] {
				t.Errorf("%s: a sentence repeats the source (digest %s)", f, d)
			}
		}
	}
}
