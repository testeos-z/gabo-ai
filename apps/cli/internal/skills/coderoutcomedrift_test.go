package skills

import (
	"encoding/json"
	"os"
	"path/filepath"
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
