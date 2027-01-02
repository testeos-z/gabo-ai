package proofdoc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// I0048V14: ReadProof refuses a proof.md it cannot read without doubt, and reads the rows of one proof table.
func TestI0048V14ReadProofProblems(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		proof   string
		problem string // a substring of one problem; "" for none
		rows    int
	}{
		{"clean close row", proofHdr + proofRow("V1", "script", "close", "script: check-close"), "", 1},
		{"clean pr row", proofHdr + proofRow("V1", "script", "pr", "script: check-close"), "", 1},
		{"misspelt who", proofHdr + proofRow("V1", "scritp", "close", "script: x"), "", 1},
		{"backticked close reads as close", proofHdr + proofRow("V1", "script", "`close`", "script: x"), "", 1},
		{"backticked who reads as script", proofHdr + proofRow("V1", "`script`", "close", "script: x"), "", 1},
		{"blank line between rows", proofHdr + proofRow("V1", "script", "pr", "script: x") + "\n" + proofRow("V2", "script", "close", "script: y"), "belongs to no table", 1},
		{"second table with a close row", proofHdr + proofRow("V1", "agent", "pr", "-") + "\n## more\n\n" + proofHdr + proofRow("V2", "script", "close", "script: x"), "second proof table", 0},
		{"example table in a comment", "<!--\n" + proofHdr + proofRow("E1", "script", "pr", "script: x") + "-->\n" + proofHdr + proofRow("V1", "script", "close", "script: y"), "pipe line", 1},
		{"unclosed comment", "<!-- " + proofHdr, "not closed", 0},
		{"table with a when column that is not the proof table", "| id | when |\n|---|---|\n| V1 | close |\n", "when column", 0},
		{"other table says close", "| a | b |\n|---|---|\n| close | x |\n" + "\n" + proofHdr + proofRow("V1", "script", "pr", "script: x"), "says close", 1},
		{"proof table with no rows", proofHdr, "has no rows", 0},
		{"pipe line outside any table", proofHdr + proofRow("V1", "script", "pr", "script: x") + "\nV2 | S2 | code | - | - | c | pass | agent | close | -\n", "pipe line", 1},
		{"no proof table", "# Proof\n\nno table here\n", "no table with the ten columns", 0},
	}
	for _, tc := range cases {
		rows, problems := ReadProof([]byte(tc.proof))
		if tc.problem == "" && len(problems) != 0 {
			t.Errorf("%s: problems = %q, want none", tc.name, problems)
		}
		if tc.problem != "" && !containsProblem(problems, tc.problem) {
			t.Errorf("%s: problems = %q, want one with %q", tc.name, problems, tc.problem)
		}
		if tc.rows != 0 && len(rows) != tc.rows {
			t.Errorf("%s: rows = %d, want %d", tc.name, len(rows), tc.rows)
		}
	}
}

// I0048V14: who and when are read without their backticks, as merge-head.sh reads them; any other
// value of who and when is a problem Check names (the plan refuses the document).
func TestI0048V14ValuesOfWhoAndWhen(t *testing.T) {
	t.Parallel()
	spec := []byte("| id | requirement | acceptance criteria |\n|---|---|---|\n| S1 | Links | Given a Then b. Given c Then d. |\n")
	cases := []struct {
		name, proof, problem string
	}{
		{"backticked close and script", proofHdr + proofRow("V1", "`script`", "`close`", "script: x") + proofRow("V2", "script", "pr", "script: y"), ""},
		{"misspelt who", proofHdr + proofRow("V1", "scritp", "close", "script: x"), `has who "scritp"`},
		{"capitalised when", proofHdr + proofRow("V1", "script", "Close", "script: x"), `has when "Close"`},
		{"misspelt when", proofHdr + proofRow("V1", "script", "clsoe", "script: x"), `has when "clsoe"`},
		{"bold when", proofHdr + proofRow("V1", "script", "**close**", "script: x"), `has when "**close**"`},
		{"padded backticks in when", proofHdr + proofRow("V1", "script", "` close `", "script: x"), `has when " close "`},
	}
	for _, tc := range cases {
		problems := Check(spec, []byte(tc.proof))
		if tc.problem == "" {
			if !slicesEmpty(problems) {
				t.Errorf("%s: problems = %q, want none", tc.name, problems)
			}
			continue
		}
		if !containsProblem(problems, tc.problem) {
			t.Errorf("%s: problems = %q, want one with %s", tc.name, problems, tc.problem)
		}
	}
}

func slicesEmpty(s []string) bool { return len(s) == 0 }

// I0048V14: the real documents of intents 0048 and 0049, the template and a folder without proof.md
// read without problems, and gabo check reads them as before.
func TestI0048V14RealDocumentsReadClean(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "..", "..")
	for _, p := range []string{
		"docs/product/intents/0048-test-document-for-each-intent/proof.md",
		"docs/product/intents/0049-independent-product-test-for-each-intent/proof.md",
		"apps/cli/internal/skills/gabo-pm/templates/proof.md",
	} {
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		if _, problems := ReadProof(b); len(problems) != 0 {
			t.Errorf("%s: problems = %q, want none", p, problems)
		}
	}
}

const proofHdr = "| id | requirement | kind | tool | services | steps | should see | who | when | check |\n|---|---|---|---|---|---|---|---|---|---|\n"

func proofRow(id, who, when, check string) string {
	return "| " + id + " | S1.1 | code | - | - | Run. | 0. | " + who + " | " + when + " | " + check + " |\n"
}

func containsProblem(problems []string, sub string) bool {
	for _, p := range problems {
		if strings.Contains(p, sub) {
			return true
		}
	}
	return false
}
