package read_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

const originalDoc = "# Intent 0049\n\n## Specs\n\n| id | text |\n|---|---|\n| S17 | Open a document as a page |\n\n## Decisions\n\nD10 is decided. See `gabo read` and \"Approve\". Wait 12 hours.\n\n```go\nfmt.Println(\"S17\")\n```\n"

const translatedDoc = "# Intención 0049\n\n## Especificaciones\n\n| id | texto |\n|---|---|\n| S17 | Abrir un documento como página |\n\n## Decisiones\n\nD10 está decidida. Ver `gabo read` y \"Approve\". Espera 12 horas.\n\n```go\nfmt.Println(\"S17\")\n```\n"

func TestCompareAcceptsTheSameStructureInAnotherLanguage(t *testing.T) {
	t.Parallel()
	verdict := read.Compare(originalDoc, translatedDoc)
	if !verdict.Accepted || len(verdict.Reasons) != 0 {
		t.Fatalf("Compare() = %+v, want accepted without reasons", verdict)
	}
}

func TestCompareRefusesAHeadingThatTheTranslationLacks(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "## Decisiones\n\n", ""), "headings", "lacks \"h2\"")
}

func TestCompareRefusesAHeadingThatTheTranslationAdds(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "## Decisiones", "## Decisiones\n\n### Extra"), "headings", "adds \"h3\"")
}

func TestCompareRefusesHeadingsInAnotherOrder(t *testing.T) {
	t.Parallel()
	verdict := read.Compare("# A\n\n## B\n\n### C\n", "# A\n\n### C\n\n## B\n")
	requireVerdict(t, verdict, "headings", "reorders")
}

func TestCompareRefusesATableRowThatTheTranslationLacks(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "| S17 | Abrir un documento como página |\n", ""), "table rows", "lacks \"cells=2\"", "ids", "lacks \"S17\"")
}

func TestCompareRefusesIDsInAnotherOrder(t *testing.T) {
	t.Parallel()
	verdict := read.Compare("S17 and D10 apply.\n", "D10 and S17 apply.\n")
	requireVerdict(t, verdict, "ids", "reorders")
}

func TestCompareRefusesAnIDThatTheTranslationLacks(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "D10 está decidida", "Está decidida"), "ids", "lacks \"D10\"")
}

func TestCompareRefusesAnIDThatTheTranslationAdds(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "Espera 12 horas.", "Espera 12 horas, ver S99."), "ids", "adds \"S99\"")
}

func TestCompareRefusesAChangedCodeBlock(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "fmt.Println(\"S17\")", "fmt.Println(\"S18\")"), "code blocks")
}

func TestCompareRefusesAChangedCodeBlockLanguage(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "```go\n", "```\n"), "code blocks")
}

func TestCompareRefusesAChangedNumber(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "Espera 12 horas", "Espera 24 horas"), "numbers")
}

func TestCompareRefusesAChangedQuote(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "\"Approve\"", "\"Aprobar\""), "quotes", "Approve")
}

func TestCompareRefusesAChangedInlineCode(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "`gabo read`", "`gabo leer`"), "inline code")
}

func TestCompareRefusesAnIDWithAHyphenThatTheTranslationChanges(t *testing.T) {
	t.Parallel()
	verdict := read.Compare("D-4 and S17 apply.\n", "S-4 and S17 apply.\n")
	requireVerdict(t, verdict, "ids", "lacks \"D-4\"", "adds \"S-4\"")
}

func TestCompareRefusesAnIDWithALetterSuffixThatTheTranslationChanges(t *testing.T) {
	t.Parallel()
	verdict := read.Compare("P2a and P2b apply.\n", "P2b and P2b apply.\n")
	requireVerdict(t, verdict, "ids", "lacks \"P2a\"", "adds \"P2b\"")
}

func TestExtractListsIDsWithAHyphenOrALetterSuffix(t *testing.T) {
	t.Parallel()
	doc := read.Extract("D-4 and P2a, but not COVID-19 or S17.2.\n")
	if want := []string{"D-4", "P2a", "S17.2"}; !slices.Equal(doc.IDs, want) {
		t.Errorf("IDs = %v, want %v", doc.IDs, want)
	}
}

func TestExtractListsHeadingsRowsAndIDsOutsideCodeBlocks(t *testing.T) {
	t.Parallel()
	doc := read.Extract(originalDoc)
	wantHeadings := []read.Heading{{Level: 1, Text: "Intent 0049"}, {Level: 2, Text: "Specs"}, {Level: 2, Text: "Decisions"}}
	if !slices.Equal(doc.Headings, wantHeadings) {
		t.Errorf("Headings = %+v, want %+v", doc.Headings, wantHeadings)
	}
	if want := []int{2, 2}; !slices.Equal(doc.Rows, want) {
		t.Errorf("Rows = %v, want %v", doc.Rows, want)
	}
	if want := []string{"S17", "D10"}; !slices.Equal(doc.IDs, want) {
		t.Errorf("IDs = %v, want %v (the id inside the code block is not listed)", doc.IDs, want)
	}
	if want := []read.CodeBlock{{Info: "go", Text: "fmt.Println(\"S17\")"}}; !slices.Equal(doc.Code, want) {
		t.Errorf("Code = %+v, want %+v", doc.Code, want)
	}
}

func variant(t *testing.T, old, next string) string {
	t.Helper()
	if !strings.Contains(translatedDoc, old) {
		t.Fatalf("the fixture has no %q", old)
	}
	return strings.Replace(translatedDoc, old, next, 1)
}

func requireRefused(t *testing.T, translation string, wants ...string) {
	t.Helper()
	requireVerdict(t, read.Compare(originalDoc, translation), wants...)
}

func requireVerdict(t *testing.T, verdict read.Verdict, wants ...string) {
	t.Helper()
	if verdict.Accepted {
		t.Fatalf("Compare() accepted the translation, want it refused")
	}
	reasons := strings.Join(verdict.Reasons, "\n")
	for _, want := range wants {
		if !strings.Contains(reasons, want) {
			t.Errorf("reasons = %q, want one containing %q", reasons, want)
		}
	}
}
