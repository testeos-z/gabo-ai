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
	requireRefused(t, variant(t, "## Decisiones\n\n", ""), "headings", "lacks a section title of level 2")
}

func TestCompareRefusesAHeadingThatTheTranslationAdds(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "## Decisiones", "## Decisiones\n\n### Extra"), "headings", "adds a section title of level 3")
}

func TestCompareRefusesHeadingsInAnotherOrder(t *testing.T) {
	t.Parallel()
	verdict := read.Compare("# A\n\n## B\n\n### C\n", "# A\n\n### C\n\n## B\n")
	requireVerdict(t, verdict, "headings", "out of order")
}

func TestCompareRefusesATableRowThatTheTranslationLacks(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "| S17 | Abrir un documento como página |\n", ""), "table rows", "lacks a table row of 2 cells", "ids", "lacks the id \"S17\"")
}

func TestCompareRefusesIDsInAnotherOrder(t *testing.T) {
	t.Parallel()
	verdict := read.Compare("S17 and D10 apply.\n", "D10 and S17 apply.\n")
	requireVerdict(t, verdict, "ids", "out of order")
}

func TestCompareRefusesAnIDThatTheTranslationLacks(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "D10 está decidida", "Está decidida"), "ids", "lacks the id \"D10\"", "near \"Decisions\"")
}

func TestCompareRefusesAnIDThatTheTranslationAdds(t *testing.T) {
	t.Parallel()
	requireRefused(t, variant(t, "Espera 12 horas.", "Espera 12 horas, ver S99."), "ids", "adds the id \"S99\"", "near \"Decisiones\"")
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
	requireVerdict(t, verdict, "ids", "lacks the id \"D-4\"", "adds the id \"S-4\"")
}

func TestCompareRefusesAnIDWithALetterSuffixThatTheTranslationChanges(t *testing.T) {
	t.Parallel()
	verdict := read.Compare("P2a and P2b apply.\n", "P2b and P2b apply.\n")
	requireVerdict(t, verdict, "ids", "lacks the id \"P2a\"", "adds the id \"P2b\"")
}

func TestCompareShowsAtMostThreeDifferencesAndCountsTheRest(t *testing.T) {
	t.Parallel()
	verdict := read.Compare("S1 S2 S3 S4 S5\n", "nothing here\n")
	if len(verdict.Reasons) != 4 {
		t.Fatalf("Reasons = %q, want three differences and a count of the rest", verdict.Reasons)
	}
	requireVerdict(t, verdict, "the id \"S1\"", "the id \"S3\"", "and 2 more differences")
	if strings.Contains(strings.Join(verdict.Reasons, "\n"), "\"S4\"") {
		t.Errorf("Reasons = %q, want no fourth difference named", verdict.Reasons)
	}
}

func TestCompareDoesNotUseTechnicalKeysInReasons(t *testing.T) {
	t.Parallel()
	verdict := read.Compare(originalDoc, variant(t, "| S17 | Abrir un documento como página |\n", ""))
	for _, reason := range verdict.Reasons {
		if strings.Contains(reason, "cells=") || strings.Contains(reason, "h2") {
			t.Errorf("reason %q uses a technical key, want plain words", reason)
		}
	}
}

func TestCompareNamesNoHeadingWhenAnItemSitsUnderTwo(t *testing.T) {
	t.Parallel()
	original := "## A\n\nS1 here\n\n## B\n\nS1 again\n"
	verdict := read.Compare(original, "## A\n\nS1 here\n\n## B\n\nXX again\n")
	requireVerdict(t, verdict, "ids: the translation lacks the id \"S1\"")
	if strings.Contains(strings.Join(verdict.Reasons, "\n"), "near") {
		t.Errorf("Reasons = %q, want no heading named for an id under two headings", verdict.Reasons)
	}
}

func TestCompareSaysOneCellAndOneMoreDifferenceInSingular(t *testing.T) {
	t.Parallel()
	one := read.Compare("| a |\n", "")
	requireVerdict(t, one, "a table row of 1 cell")
	if strings.Contains(strings.Join(one.Reasons, "\n"), "1 cells") {
		t.Errorf("Reasons = %q, want \"1 cell\"", one.Reasons)
	}
	four := read.Compare("S1 S2 S3 S4\n", "nothing here\n")
	requireVerdict(t, four, "and 1 more difference")
	if strings.Contains(strings.Join(four.Reasons, "\n"), "differences") {
		t.Errorf("Reasons = %q, want \"difference\" in the singular", four.Reasons)
	}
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
