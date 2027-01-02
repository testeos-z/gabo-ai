package reviewplan

import (
	"errors"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// proofCases is the shared list of proof.md documents: the cases of merge-head.test.sh
// (intent 0048 T11, I0048V14) and the cases that a fresh verifier found skipped (intent
// 0048 T12). Each is read by proof_close_state, the shell reader of the merge hold,
// and by the plan.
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
}

// I0048V14: for every case of the shared list that proof_close_state reads as close or
// unreadable, the plan gives a close row or refuses the document (exit 1). Never "no close row".
func TestI0048V14PlanAgreesWithTheShellReader(t *testing.T) {
	t.Parallel()
	lib, err := filepath.Abs(filepath.Join("..", "..", "skills", "gabo-reviewer", "scripts", "common.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range proofCases {
		state := shellProofState(t, lib, c.proof)
		res, err := Reader{Repo: intentRepo(intentPolicy, c.proof, "check-close")}.ReadIntent("main", "feat", "0001-demo")
		if state == "none" {
			continue
		}
		if err != nil && errors.Is(err, ErrUnreadable) {
			continue
		}
		if err != nil {
			t.Errorf("%s: shell reads %s, plan error = %v; want a close row or ErrUnreadable", c.name, state, err)
			continue
		}
		if !hasCloseRow(res.Rows) {
			t.Errorf("%s: shell reads %s, plan has no close row and no refusal: rows = %+v", c.name, state, res.Rows)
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

func hasCloseRow(rows []IntentRow) bool {
	for _, r := range rows {
		if r.When == "close" {
			return true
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
		"| V2 | S1.2 | code | - | - | r | 0 | script | close | go vet ./... |\n"
	res, err := Reader{Repo: intentRepo(intentPolicy, proof)}.ReadIntent("main", "feat", "0001-demo")
	if err != nil {
		t.Fatalf("ReadIntent: %v", err)
	}
	if len(res.Rows) != 2 || res.Rows[0].Script || res.Rows[0].Status != StatusRuns || res.Rows[0].Runs != "review.checks" {
		t.Fatalf("configured command row = %+v, want a command that review.checks runs", res.Rows)
	}
	if res.Rows[1].Status != StatusNotConfigured {
		t.Fatalf("unconfigured command row = %+v, want not configured", res.Rows[1])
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
