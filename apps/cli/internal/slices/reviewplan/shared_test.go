package reviewplan

import (
	"errors"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/proofdoc"
)

// proofCases is the shared list of proof.md documents: the cases of merge-head.test.sh
// (intent 0048 T11, I0048V14), the cases a fresh verifier found skipped (T12), and the
// documents gabo check refused by mistake (T12 follow-up). Each is read by proof_close_state,
// the shell reader of the merge hold, and by the plan.
var proofCases = []struct{ name, proof string }{
	{"close row of an agent, escaped pipe", intentHeader + "| V1 | S1.1 | command | terminal | - | a \\| b | pass | agent | close | - |\n"},
	{"pr row only", intentHeader + "| V1 | S1.1 | command | terminal | - | a | pass | agent | pr | - |\n"},
	{"unknown when", intentHeader + "| V1 | S1.1 | command | terminal | - | a | pass | agent | open | - |\n"},
	{"no table", "# Proof\n"},
	{"stray row without outer pipes", intentHeader + "| V1 | S1.1 | command | terminal | - | a | pass | agent | pr | - |\n\nV2 | S1.1 | command | terminal | - | c | pass | agent | close | -\n"},
	{"misspelt who", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | scritp | close | script: check-close |\n"},
	{"capitalised who", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | Script | close | script: check-close |\n"},
	{"misspelt when", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | clsoe | script: check-close |\n"},
	{"capitalised when", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | Close | script: check-close |\n"},
	{"backticked when", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | `close` | script: check-close |\n"},
	{"padded backticked when", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | ` close ` | script: check-close |\n"},
	{"bold when", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | **close** | script: check-close |\n"},
	{"backticked who", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | `script` | close | script: check-close |\n"},
	{"script row with no name", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | close | - |\n"},
	{"script row with an empty name", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | close | script: |\n"},
	{"command close row, not configured", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | close | go vet ./... |\n"},
	{"two close rows", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | close | script: check-close |\n| V2 | S1.1 | code | - | - | r | 0 | script | close | script: check-close |\n"},
	{"blank line between rows", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | pr | script: markdown-links README.md |\n\n| V2 | S1.1 | code | - | - | r | 0 | script | close | script: check-close |\n"},
	{"example table in a comment", "<!--\n" + intentHeader + "| E1 | S1.1 | code | - | - | r | 0 | script | pr | script: markdown-links README.md |\n-->\n" + intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | close | script: check-close |\n"},
	{"close row in a comment", "<!-- | V1 | S1.1 | code | - | - | r | 0 | script | close | script: check-close | -->\n" + intentHeader + "| V2 | S1.1 | code | - | - | r | 0 | script | pr | script: markdown-links README.md |\n"},
	{"second table with a close row", intentHeader + "| V1 | S1.1 | agent | - | - | r | 0 | agent | pr | - |\n\n## more\n\n" + intentHeader + "| V2 | S1.2 | code | - | - | r | 0 | script | close | script: check-close |\n"},
	{"pipe inside a check name", intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | close | script: check-close | extra |\n"},
	{"table with a when column that is not the proof table", "| id | when |\n|---|---|\n| V1 | close |\n\n" + intentHeader + "| V2 | S1.1 | code | - | - | r | 0 | script | pr | script: markdown-links README.md |\n"},
	{"other table that says close", "| a | b |\n|---|---|\n| close | x |\n\n" + intentHeader + "| V2 | S1.1 | code | - | - | r | 0 | script | pr | script: markdown-links README.md |\n"},
	{"proof table with no rows", intentHeader},
	{"close agent row alone", intentHeader + "| V1 | S1.1 | command | terminal | - | a | pass | agent | close | - |\n"},
	// The documents gabo check refused by mistake: the plan reads them as gabo check did, and the
	// shell reader may still refuse them (a closed list, merge-head.sh is the safe side).
	{"pipe in prose", "Use a | b in the text.\n\n" + intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | close | script: check-close |\n"},
	{"pipe in inline code", "Write `a | b` here.\n\n" + intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | close | script: check-close |\n"},
	{"pipe in a fenced block", "```\n| a | b |\n```\n\n" + intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | close | script: check-close |\n"},
	{"example table in a fenced block", "```markdown\n| id | x |\n|---|---|\n| V9 | close |\n```\n\n" + intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | pr | script: markdown-links README.md |\n"},
	{"disclosed in another table", "| a | b |\n|---|---|\n| disclosed | x |\n\n" + intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | script | pr | script: markdown-links README.md |\n"},
	{"header with capitals", "| ID | Requirement | Kind | Tool | Services | Steps | Should See | Who | When | Check |\n|---|---|---|---|---|---|---|---|---|---|\n| V1 | S1.1 | code | - | - | r | 0 | script | close | script: check-close |\n"},
	{"one more column", "| id | requirement | kind | tool | services | steps | should see | who | when | check | note |\n|---|---|---|---|---|---|---|---|---|---|---|\n| V1 | S1.1 | code | - | - | r | 0 | script | close | script: check-close | n |\n"},
}

// allowedRefusals is the closed list of documents the shell reader (merge-head.sh) refuses
// and the plan reads: the false refusals gabo check made before, which the plan now accepts
// as gabo check reads them. Any other case that the shell reads as unreadable, and the plan
// accepts, fails the test. A close row the plan does not list fails it in every case.
var allowedRefusals = map[string]bool{
	"pipe in prose":              true,
	"pipe in inline code":        true,
	"pipe in a fenced block":     true,
	"disclosed in another table": true,
	"header with capitals":       true,
	"one more column":            true,
}

// I0048V14: for every case of the shared list that proof_close_state reads as close or
// unreadable, the plan gives a close row or refuses the document (exit 1). Never "no close row".
// A document the plan accepts where the shell reads it as unreadable is allowed only for the
// closed list, and never with a close row that the plan does not list.
func TestI0048V14PlanAgreesWithTheShellReader(t *testing.T) {
	t.Parallel()
	lib, err := filepath.Abs(filepath.Join("..", "..", "skills", "gabo-reviewer", "scripts", "common.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range proofCases {
		state := shellProofState(t, lib, c.proof)
		res, err := Reader{Repo: intentRepo(intentPolicy, c.proof, "check-close")}.ReadIntent("main", "feat", "0001-demo")
		if errors.Is(err, ErrUnreadable) {
			continue
		}
		if err != nil {
			if state != "none" {
				t.Errorf("%s: shell reads %s, plan error = %v; want a close row or ErrUnreadable", c.name, state, err)
			}
			continue
		}
		rows, _ := proofdoc.ReadProof([]byte(c.proof))
		if hasCloseRow(rows) && !hasCloseRow(res.Rows) {
			t.Errorf("%s: the document has a close row the plan does not list: rows = %+v", c.name, res.Rows)
		}
		if state == "none" {
			continue
		}
		if state == "unreadable" && !allowedRefusals[c.name] {
			t.Errorf("%s: shell reads unreadable, the plan accepts it, and the case is not in the closed list", c.name)
			continue
		}
		if state == "close" && !hasCloseRow(res.Rows) {
			t.Errorf("%s: shell reads close, plan has no close row and no refusal: rows = %+v", c.name, res.Rows)
		}
	}
}

// shellProofState runs proof_close_state of the reviewer scripts on proof.
func shellProofState(t *testing.T, lib, proof string) string {
	t.Helper()
	out, err := exec.Command("bash", "-c", `source "$1"; proof_close_state "$2"`, "bash", lib, proof).Output()
	if err != nil {
		t.Fatalf("proof_close_state: %v", err)
	}
	return strings.TrimSpace(string(out))
}

func hasCloseRow(v any) bool {
	switch rows := v.(type) {
	case []IntentRow:
		for _, r := range rows {
			if r.When == "close" {
				return true
			}
		}
	case []map[string]string:
		for _, r := range rows {
			if r["when"] == "close" {
				return true
			}
		}
	}
	return false
}

// I0048V14: a refused document names each of its problems, and returns no row.
func TestI0048V14RefusalNamesEachProblem(t *testing.T) {
	t.Parallel()
	proof := intentHeader + "| V1 | S1.1 | code | - | - | r | 0 | scritp | clsoe | script: check-close |\n"
	res, err := Reader{Repo: intentRepo(intentPolicy, proof, "check-close")}.ReadIntent("main", "feat", "0001-demo")
	if !errors.Is(err, ErrUnreadable) {
		t.Fatalf("error = %v, want ErrUnreadable", err)
	}
	if len(res.Rows) != 0 {
		t.Fatalf("rows = %+v, want none for a refused document", res.Rows)
	}
	for _, want := range []string{`has who "scritp"`, `has when "clsoe"`} {
		found := false
		for _, p := range res.Problems {
			found = found || strings.Contains(p, want)
		}
		if !found {
			t.Errorf("problems = %q, want one with %s", res.Problems, want)
		}
	}
}

// I0048V14: a close row whose check is a configured command runs as that entry does; an
// unconfigured one is not configured.
func TestI0048V14CloseCommandRows(t *testing.T) {
	t.Parallel()
	proof := intentHeader +
		"| V1 | S1.1 | code | - | - | r | 0 | script | close | git status |\n" +
		"| V2 | S1.2 | code | - | - | r | 0 | script | close | go vet ./... |\n" + closeAgent
	res, err := Reader{Repo: intentRepo(intentPolicy, proof)}.ReadIntent("main", "feat", "0001-demo")
	if err != nil {
		t.Fatalf("ReadIntent: %v", err)
	}
	res.Rows = withoutAgent(res.Rows)
	if len(res.Rows) != 2 || res.Rows[0].Script || res.Rows[0].Status != StatusRuns || res.Rows[0].Runs != "review.checks" {
		t.Fatalf("configured command row = %+v, want a command that review.checks runs", res.Rows)
	}
	if res.Rows[1].Status != StatusNotConfigured {
		t.Fatalf("unconfigured command row = %+v, want not configured", res.Rows[1])
	}
}

// I0048V14: a close row carries the timeout of the profile entry that runs it (the entry's own
// limit, as review.checks runs it); a row with no such entry has none.
func TestI0048V14CloseRowCarriesTheTimeoutOfItsEntry(t *testing.T) {
	t.Parallel()
	policy := "version: 1\nruntimes:\n  coder: session\n  reviewer: session\n  assistant: [claude]\nrepo:\n  name: testeos-z/gabo-ai\n  integration_branch: dev\nparallelism: 3\nreview:\n  checks:\n    - go test ./...\n  human_only_paths: [gabo.yaml]\n  profiles:\n    - name: docs\n      paths: [\"docs/**\"]\n      checks:\n        - script: markdown-links README.md\n          timeout: 7\n"
	proof := intentHeader + "| V1 | S1.1 | code | - | - | Run the links. | ok | script | close | script: markdown-links README.md |\n" + closeAgent
	res, err := Reader{Repo: intentRepo(policy, proof, "markdown-links")}.ReadIntent("main", "feat", "0001-demo")
	if err != nil {
		t.Fatalf("ReadIntent: %v", err)
	}
	res.Rows = withoutAgent(res.Rows)
	if len(res.Rows) != 1 || res.Rows[0].Timeout != 7 {
		t.Fatalf("rows = %+v, want one close row with the timeout 7 of its entry", res.Rows)
	}
}

// I0048V14: an intent branch takes the names merge-head.sh accepts.
func TestI0048V14IntentNamesAgreeWithMergeHead(t *testing.T) {
	t.Parallel()
	shell := regexp.MustCompile(`^[0-9]{4}-[A-Za-z0-9._-]+$`)
	for _, name := range []string{"0048-test-document", "0048-Close_rows.v2", "0048-a"} {
		if !intentRE.MatchString(name) || !shell.MatchString(name) {
			t.Errorf("%s: intentRE = %v, shell = %v; want both to accept", name, intentRE.MatchString(name), shell.MatchString(name))
		}
	}
	for _, name := range []string{"demo", "0001_demo", "../0001-demo", "0001-demo/x", "0001-demo x"} {
		if intentRE.MatchString(name) {
			t.Errorf("%s: intentRE accepts it, want refused", name)
		}
	}
}
