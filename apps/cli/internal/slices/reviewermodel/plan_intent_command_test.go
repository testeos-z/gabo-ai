package reviewermodel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const intentHeaderCmd = "| id | requirement | kind | tool | services | steps | should see | who | when | check |\n|---|---|---|---|---|---|---|---|---|---|\n"

const intentCmdProof = "# Proof 0001 Demo\n\n" + "| id | requirement | kind | tool | services | steps | should see | who | when | check |\n|---|---|---|---|---|---|---|---|---|---|\n" +
	"| V4 | S1.1 | code | — | — | Run git. | ok | script | pr | git status |\n" +
	"| V8 | S1.1, S1.2 | command | terminal | - | Run it. | ok | agent | close | - |\n"

// intentFixture: main has the policy and the proof of intent 0001-demo; feat adds a docs file.
func intentFixture(t *testing.T, policy, proof string) string {
	t.Helper()
	dir := t.TempDir()
	planGit(t, dir, "init", "-q", "-b", "main")
	planGit(t, dir, "config", "commit.gpgsign", "false")
	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("gabo.yaml", policy)
	write("docs/product/intents/0001-demo/proof.md", proof)
	write("docs/product/intents/0001-demo/spec.md", "| id | requirement | acceptance criteria |\n|---|---|---|\n| S1 | Links | Given a Then b. Given c Then d. |\n")
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "base")
	planGit(t, dir, "switch", "-q", "-c", "feat")
	write("docs/a.md", "# a\n")
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "docs")
	return dir
}

// I0048V11: plan --intent prints each scripted row and exits 1 on an uncovered pr row.
func TestI0048V11PlanIntentTextFailsOnAnUncoveredRow(t *testing.T) {
	t.Parallel()
	dir := intentFixture(t, planPolicy, intentCmdProof)
	out, err := runPlan(t, dir, "--base", "main", "--head", "feat", "--intent", "0001-demo")
	if err == nil {
		t.Fatalf("plan --intent exit 0, want 1 for an uncovered pr row:\n%s", out)
	}
	for _, want := range []string{"V4 pr command git status: not configured\n", "scripted rows: 1, failing: 1\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

// I0048V11: a row that a review.checks entry runs passes and prints what runs it.
func TestI0048V11PlanIntentTextPassesWhenReviewChecksRunsTheRow(t *testing.T) {
	t.Parallel()
	policy := strings.Replace(planPolicy, "    - check:links\n", "    - check:links\n    - git status\n", 1)
	dir := intentFixture(t, policy, intentCmdProof)
	out, err := runPlan(t, dir, "--base", "main", "--head", "feat", "--intent", "0001-demo")
	if err != nil {
		t.Fatalf("plan --intent: %v\n%s", err, out)
	}
	for _, want := range []string{"V4 pr command git status: runs by review.checks\n", "scripted rows: 1, failing: 0\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

// I0048V11: --json prints one object with the same rows, the failing count and the version.
func TestI0048V11PlanIntentJSONHasTheSameRows(t *testing.T) {
	t.Parallel()
	dir := intentFixture(t, planPolicy, intentCmdProof)
	out, err := runPlan(t, dir, "--base", "main", "--head", "feat", "--intent", "0001-demo", "--json")
	if err == nil {
		t.Fatalf("plan --intent --json exit 0, want 1:\n%s", out)
	}
	var got struct {
		Version int    `json:"version"`
		Intent  string `json:"intent"`
		Failing int    `json:"failing"`
		Rows    []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"rows"`
	}
	if err := json.NewDecoder(strings.NewReader(out)).Decode(&got); err != nil {
		t.Fatalf("output does not start with one JSON object: %v\n%s", err, out)
	}
	if got.Version != 1 || got.Intent != "0001-demo" || got.Failing != 1 {
		t.Fatalf("object = %+v, want version 1, intent 0001-demo, failing 1", got)
	}
	if len(got.Rows) != 2 || got.Rows[0].ID != "V4" || got.Rows[0].Status != "not configured" || got.Rows[1].ID != "V8" {
		t.Fatalf("rows = %+v, want V4 not configured and the agent row V8", got.Rows)
	}
}

// I0048V11: a new close script exits 0; a pr script with no file exits 1, and the output says so.
func TestI0048V11PlanIntentExitCodes(t *testing.T) {
	t.Parallel()
	newClose := "# Proof 0001 Demo\n\n" + intentHeaderCmd +
		"| V9 | S1.2 | code | — | — | Run it. | ok | script | close | script: go-row-tests I0048V6 (new) |\n" +
		"| V8 | S1.1, S1.2 | command | terminal | - | Run it. | ok | agent | close | - |\n"
	policyScript := planPolicy + "    - name: links\n      paths: [\"links/**\"]\n      checks:\n        - script: links-check\n"
	missing := "# Proof 0001 Demo\n\n" + intentHeaderCmd +
		"| V9 | S1.1 | code | — | — | Run it. | ok | script | pr | script: links-check |\n" +
		"| V8 | S1.1, S1.2 | command | terminal | - | Run it. | ok | agent | close | - |\n"
	cases := []struct {
		name, policy, proof, want string
		wantErr                   bool
	}{
		{"new close script exits 0", planPolicy, newClose, "V9 close script go-row-tests I0048V6: new\n", false},
		{"pr script without a file exits 1", policyScript, missing, "V9 pr script links-check: missing script\n", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := intentFixture(t, tc.policy, tc.proof)
			out, err := runPlan(t, dir, "--base", "main", "--head", "feat", "--intent", "0001-demo")
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, want error %v:\n%s", err, tc.wantErr, out)
			}
			if !strings.Contains(out, tc.want) {
				t.Fatalf("output lacks %q:\n%s", tc.want, out)
			}
		})
	}
}

// I0048V14: the text output counts the scripted rows, and names the close rows of an agent or the owner apart.
func TestI0048V14TextCountsScriptedRowsApart(t *testing.T) {
	t.Parallel()
	proof := intentCmdProof + "| V2 | S1.2 | command | terminal | - | a | b | agent | close | - |\n"
	dir := intentFixture(t, planPolicy, proof)
	out, _ := runPlan(t, dir, "--base", "main", "--head", "feat", "--intent", "0001-demo")
	for _, want := range []string{"scripted rows: 1, failing: 1\n", "agent close rows: 2\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

// I0049P11: plan --intent says that the proven lines of the document are not
// judged here (gabo check judges them), in the text and in the JSON field.
func TestI0049P11PlanIntentSaysProvenLinesAreNotJudged(t *testing.T) {
	t.Parallel()
	dir := intentFixture(t, planPolicy, intentCmdProof+"\nproven: S1.1, 0049/P2\n")
	out, _ := runPlan(t, dir, "--base", "main", "--head", "feat", "--intent", "0001-demo")
	if !strings.Contains(out, "proven: lines are not judged here: gabo check judges them\n") {
		t.Errorf("text output lacks the proven line notice:\n%s", out)
	}
	js, _ := runPlan(t, dir, "--base", "main", "--head", "feat", "--intent", "0001-demo", "--json")
	if !strings.Contains(js, "\"proven_not_judged\": true") {
		t.Errorf("json lacks proven_not_judged true:\n%s", js)
	}
	plain := intentFixture(t, planPolicy, intentCmdProof)
	out2, _ := runPlan(t, plain, "--base", "main", "--head", "feat", "--intent", "0001-demo")
	if strings.Contains(out2, "proven: lines") {
		t.Errorf("a document without proven lines prints the notice:\n%s", out2)
	}
}
