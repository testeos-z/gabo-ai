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
		{"pipe line outside any table", proofHdr + proofRow("V1", "script", "pr", "script: x") + "\nV2 | S2 | code | - | - | c | pass | agent | close | -\n", "belongs to no table", 1},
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

// I0048V14: prose, inline code, fenced blocks, a word that contains close, a capitalised header and one more
// column are read as gabo check read them before (a false refusal of the plan was a defect).
func TestI0048V14FalseRefusalsAreAccepted(t *testing.T) {
	t.Parallel()
	row := proofRow("V1", "script", "pr", "script: x")
	cases := map[string]string{
		"pipe in prose":                   "Use a | b in the text.\n\n" + proofHdr + row,
		"pipe in inline code":             "Write `a | b` here.\n\n" + proofHdr + row,
		"pipe in a fenced block":          "```\n| a | b |\n| c | d |\n```\n\n" + proofHdr + row,
		"example table in a fenced block": "```markdown\n| name | x |\n|---|---|\n| V9 | open |\n```\n\n" + proofHdr + row,
		"disclosed in another table":      "| a | b |\n|---|---|\n| disclosed | x |\n\n" + proofHdr + row,
		"header with capitals":            "| ID | Requirement | Kind | Tool | Services | Steps | Should See | Who | When | Check |\n|---|---|---|---|---|---|---|---|---|---|\n" + row,
		"one more column":                 "| id | requirement | kind | tool | services | steps | should see | who | when | check | note |\n|---|---|---|---|---|---|---|---|---|---|---|\n| V1 | S1.1 | code | - | - | r | 0 | script | pr | script: x | n |\n",
	}
	for name, doc := range cases {
		rows, problems := ReadProof([]byte(doc))
		if len(problems) != 0 {
			t.Errorf("%s: problems = %q, want none", name, problems)
		}
		if len(rows) != 1 || rows[0]["who"] != "script" || rows[0]["check"] != "script: x" {
			t.Errorf("%s: rows = %v, want one row with who script and check read by the header name", name, rows)
		}
	}
}

// I0048V14: a proof row is never hidden by a code fence, whatever its marks: the document
// reads the row or is refused. Each case holds a close row V2 that a reader of fences can lose.
func TestI0048V14NoFenceHidesARow(t *testing.T) {
	t.Parallel()
	pr := proofRow("V1", "script", "pr", "script: x")
	cl := proofRow("V2", "script", "close", "script: y")
	wide := strings.Replace(proofHdr, "| check |\n|", "| check | When |\n|---|", 1)
	cases := map[string]string{
		"inline code that starts with three marks": proofHdr + pr + "```code``` word\n" + cl,
		"an unclosed fence before the row":         proofHdr + pr + "\n```\n" + cl,
		"a longer fence with a short one inside":   "````\n```\n" + proofHdr + pr + "````\n\n" + proofHdr + cl,
		"tildes with backquotes inside":            "~~~\n```\n~~~\n\n" + proofHdr + pr + "\n```\n" + cl,
		"a fence mark after four spaces":           proofHdr + pr + "\n    ```\n" + cl,
		"a fence mark after a tab":                 proofHdr + pr + "\n\t```\n" + cl,
		"a fence in a list item":                   proofHdr + pr + "\n- a\n\n  ```\n" + cl,
		"a typo in a fenced row":                   proofHdr + pr + "\n```\n" + strings.Replace(cl, "close", "clsoe", 1) + "```\n",
		"a short row with an id":                   proofHdr + pr + "\n| P2 | S2 | oops |\n",
		"a row cut short under the table":          proofHdr + pr + "V2 | close\n",
		"a column that comes twice":                wide + "| V2 | S1.1 | code | - | - | r | 0 | script | close | script: y | pr |\n",
		"a second table as wide as the proof":      proofHdr + pr + "\n" + strings.Replace(proofHdr, "when", "whne", 1) + strings.Replace(cl, "close", "clsoe", 1),
	}
	for name, doc := range cases {
		rows, problems := ReadProof([]byte(doc))
		listed := false
		for _, r := range rows {
			listed = listed || (r["id"] == "V2" && r["when"] == "close")
		}
		if len(problems) == 0 && !listed {
			t.Errorf("%s: no problem and no close row V2: rows = %v", name, rows)
		}
	}
}

// I0048V14: a row outside the table, and a row with one cell too many, stay refused.
func TestI0048V14RowsOutsideTheTableStayRefused(t *testing.T) {
	t.Parallel()
	row := proofRow("V1", "script", "pr", "script: x")
	cases := map[string]string{
		"a row with an id after a blank line":     proofHdr + row + "\n\n| V2 | row |\n",
		"three pipes and no leading pipe outside": proofHdr + row + "\n\nV2 | S1.1 | close | x\n",
		"a row with one cell too many":            proofHdr + "| V1 | S1.1 | code | - | - | r | 0 | script | pr | script: x | extra |\n",
	}
	for name, doc := range cases {
		if _, problems := ReadProof([]byte(doc)); len(problems) == 0 {
			t.Errorf("%s: no problem, want one", name)
		}
	}
}

// I0048V14: a multi-line HTML comment keeps the line numbers of the problems after it.
func TestI0048V14CommentLinesKeepProblemLines(t *testing.T) {
	t.Parallel()
	_, problems := ReadProof([]byte("<!--\na\nb\n-->\nV1 | S1.1 | code | x\n"))
	if !containsProblem(problems, "line 5: a row that belongs to no table") {
		t.Fatalf("problems = %q, want the row at line 5", problems)
	}
}

// I0048V14: a repeated column is found when its name has backticks or emphasis.
func TestI0048V14RepeatedColumnIgnoresEmphasis(t *testing.T) {
	t.Parallel()
	doc := "| id | requirement | kind | tool | services | steps | should see | `who` | when | check | **who** |\n" +
		"|---|---|---|---|---|---|---|---|---|---|---|\n" +
		"| V1 | S1.1 | code | - | - | Run. | 0. | script | pr | script: x | script |\n"
	if _, problems := ReadProof([]byte(doc)); !containsProblem(problems, "the column who twice") {
		t.Fatalf("problems = %q, want the repeated who column", problems)
	}
}

// I0048V14: a proof table whose names are backticked is the proof table.
func TestI0048V14BacktickedColumnsAreTheProofTable(t *testing.T) {
	t.Parallel()
	doc := "| `id` | `requirement` | `kind` | `tool` | `services` | `steps` | `should see` | `who` | `when` | `check` |\n" +
		"|---|---|---|---|---|---|---|---|---|---|\n" +
		proofRow("V1", "script", "pr", "script: x")
	rows, problems := ReadProof([]byte(doc))
	if len(problems) != 0 || len(rows) != 1 || rows[0]["who"] != "script" {
		t.Fatalf("rows = %v, problems = %q; want one row and no problem", rows, problems)
	}
}

// I0048V14: close in underscores is the word close, as in the other table that says close.
func TestI0048V14UnderscoreCloseSaysClose(t *testing.T) {
	t.Parallel()
	doc := "| a | b |\n|---|---|\n| _close_ | x |\n\n" + proofHdr + proofRow("V1", "script", "pr", "script: x")
	if _, problems := ReadProof([]byte(doc)); !containsProblem(problems, "says close") {
		t.Fatalf("problems = %q, want a table that says close", problems)
	}
}
