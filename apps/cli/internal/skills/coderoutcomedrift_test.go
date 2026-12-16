package skills

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// outcomeSchemaEnums reads the enum values of the top-level status and
// review_status fields from schemas/worker-outcome.schema.json.
func outcomeSchemaEnums(t *testing.T) map[string][]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot, "schemas", "worker-outcome.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Properties map[string]struct {
			Enum []string `json:"enum"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for _, field := range []string{"status", "review_status"} {
		out[field] = schema.Properties[field].Enum
		if len(out[field]) == 0 {
			t.Fatalf("worker-outcome.schema.json: no enum for %s", field)
		}
	}
	return out
}

// Intent 0041 S5, S3, D7 (plan T38): the gabo-coder skill names every value
// the outcome schema accepts, the no-PR status rule and the optional fields it
// asks for. Changing a schema enum without a skill change fails this test.
func TestCoderSkillNamesTheOutcomeSchemaValues(t *testing.T) {
	t.Parallel()
	enums := outcomeSchemaEnums(t)
	project, err := os.ReadFile(filepath.Join(repoRoot, ".gabo", "skills", "gabo-coder", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	docs := map[string]string{
		"gabo-coder/SKILL.md (catalog)":              readCatalog(t, "gabo-coder/SKILL.md"),
		".gabo/skills/gabo-coder/SKILL.md (project)": string(project),
	}
	for where, doc := range docs {
		for field, values := range enums {
			for _, v := range values {
				if !strings.Contains(doc, "`"+v+"`") {
					t.Errorf("%s: schema %s value %q is not named", where, field, v)
				}
			}
		}
		requireIn(t, where, doc, []string{
			"`no_pr`", "`pr: null`",
			"`open_questions`", "`question`", "`blocks`",
			"`leftovers`", "`unverified`", "`resources`",
		})
	}
}

// outcomeSchemaFields reads the top-level property names of
// schemas/worker-outcome.schema.json: every field an outcome may carry.
func outcomeSchemaFields(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot, "schemas", "worker-outcome.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(schema.Properties))
	for name := range schema.Properties {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// outcomeReportBlock is the coder's methodology report block, from its heading to
// the close report.
func outcomeReportBlock(t *testing.T, where, text string) string {
	t.Helper()
	start := strings.Index(text, "### Methodology report block")
	end := strings.Index(text, "DONE carries")
	if start < 0 || end < start {
		t.Fatalf("%s: no methodology report block", where)
	}
	return text[start:end]
}

// Intent 0041 S1, S9 (plan T43): the coder's report asks for the TOON object, never
// the JSON one, and names the file the eval runner reads (gabo-outcome.toon).
func TestCoderReportAsksForTheToonOutcome(t *testing.T) {
	t.Parallel()
	docs := map[string]string{
		"gabo-coder/SKILL.md (catalog)":              readCatalog(t, "gabo-coder/SKILL.md"),
		".gabo/skills/gabo-coder/SKILL.md (project)": "",
	}
	project, err := os.ReadFile(filepath.Join(repoRoot, ".gabo", "skills", "gabo-coder", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	docs[".gabo/skills/gabo-coder/SKILL.md (project)"] = string(project)
	for where, doc := range docs {
		block := outcomeReportBlock(t, where, doc)
		requireIn(t, where, block, []string{
			"gabo outcome new --task <issue> --base origin/<intent-branch> > <dir>/outcome.toon",
			"gabo-outcome.toon",
			"one TOON object",
			"one fenced `toon` block",
		})
		for _, banned := range []string{"outcome.json", "one JSON object", "fenced `json` block"} {
			if strings.Contains(block, banned) {
				t.Errorf("%s: the report block still asks for the JSON outcome (%q)", where, banned)
			}
		}
	}
}

// Intent 0041 S9 (plan T43): the outcome section names every field the schema
// accepts, so a schema field the coder is not asked for fails this test.
func TestCoderSkillNamesEverySchemaField(t *testing.T) {
	t.Parallel()
	project, err := os.ReadFile(filepath.Join(repoRoot, ".gabo", "skills", "gabo-coder", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	docs := map[string]string{
		"gabo-coder/SKILL.md (catalog)":              readCatalog(t, "gabo-coder/SKILL.md"),
		".gabo/skills/gabo-coder/SKILL.md (project)": string(project),
	}
	for where, doc := range docs {
		start := strings.Index(doc, "## Output Contract")
		end := strings.Index(doc, "DONE carries")
		if start < 0 || end < start {
			t.Fatalf("%s: no outcome section", where)
		}
		section := doc[start:end]
		for _, field := range outcomeSchemaFields(t) {
			if !strings.Contains(section, "`"+field+"`") {
				t.Errorf("%s: schema field %q is not named in the outcome section", where, field)
			}
		}
	}
}
