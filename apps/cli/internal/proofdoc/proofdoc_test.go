package proofdoc

import (
	"slices"
	"strings"
	"testing"
)

// I0048V3 (intent 0048 S1, S2, plan T3): the checks of proof.md against the
// spec. One case for each of the five mistakes, one for a complete document,
// and the forms and lines that the check reads.

const specDoc = `# Spec 0001 Demo

## 1. Requirements

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | The demo shall say hello. | Given the command Then it prints hello. | Run it. |
| S2 | The demo shall count. | Given one Then it prints 1. Given two Then it prints 2. Given three Then it prints 3. | Run it. |

## 7. Acceptance

| accepted by | date | notes |
|---|---|---|
| Ana | 2026-12-31 | invented |
`

const proofHeader = "| id | requirement | kind | tool | services | steps | should see | who | when | check |\n|---|---|---|---|---|---|---|---|---|---|\n"

const v1 = "| V1 | S1.1 | command | terminal | — | Run it. | hello | agent | close | — |\n"
const v2 = "| V2 | S2.1 | command | terminal | — | Run it. | 1 | agent | close | — |\n"
const v3 = "| V3 | S2.2 | screen | browser | — | Open it. | 2 | agent | close | — |\n"
const v4 = "| V4 | S2.3 | document | terminal | — | Read it. | 3 | script | pr | script: links (reused) |\n"

// complete has every row the spec needs.
const complete = proofHeader + v1 + v2 + v3 + v4

func problems(t *testing.T, spec, proof string) []string {
	t.Helper()
	return Check([]byte(spec), []byte(proof))
}

func wantProblems(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("problems =\n%q\nwant\n%q", got, want)
	}
}

func TestI0048V3CompleteDocumentHasNoProblem(t *testing.T) {
	t.Parallel()
	if got := problems(t, specDoc, complete); len(got) != 0 {
		t.Fatalf("complete document: %q, want none", got)
	}
}

// Mistake 1: the only row of S2 is deleted.
func TestI0048V3MissingRowIsNoTest(t *testing.T) {
	t.Parallel()
	wantProblems(t, problems(t, specDoc, proofHeader+v1), "S2 has no test")
}

// Mistake 2: a row names a requirement the spec does not have.
func TestI0048V3UnknownRequirementIsNamed(t *testing.T) {
	t.Parallel()
	doc := proofHeader + v1 + v2 + strings.Replace(v3, "S2.2", "S9.1", 1) + v4
	wantProblems(t, problems(t, specDoc, doc), "V3 names S9.1, which the spec does not have")
}

// A behavior number past the last Given/Then of the requirement is unknown too.
func TestI0048V3BehaviorPastTheLastGivenIsUnknown(t *testing.T) {
	t.Parallel()
	doc := proofHeader + v1 + v2 + strings.Replace(v3, "S2.2", "S2.4", 1) + v4
	wantProblems(t, problems(t, specDoc, doc), "V3 names S2.4, which the spec does not have")
}

// Mistake 3: a value that the template does not allow.
func TestI0048V3ValueNotAllowedIsNamed(t *testing.T) {
	t.Parallel()
	cases := map[string]struct{ from, to, want string }{
		"kind":        {"| screen | browser |", "| magic | browser |", "V3 has kind \"magic\", which is not allowed (command, screen, api, document, code)"},
		"who":         {"| script | pr |", "| robot | pr |", "V4 has who \"robot\", which is not allowed (script, agent, owner)"},
		"when":        {"| script | pr |", "| script | later |", "V4 has when \"later\", which is not allowed (pr, close)"},
		"requirement": {"| V3 | S2.2 |", "| V3 | S2.2@abc |", "V3 has requirement \"S2.2@abc\", which is not allowed (S2, S2.1, S2.1@<8 hex>, or context: ...)"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			doc := strings.Replace(complete, c.from, c.to, 1)
			wantProblems(t, problems(t, specDoc, doc), c.want)
		})
	}
}

// Mistake 4: a script row with no check; a dash is no check either.
func TestI0048V3ScriptRowWithoutCheckIsNamed(t *testing.T) {
	t.Parallel()
	for _, none := range []string{"—", "-"} {
		doc := strings.Replace(complete, "script: links (reused) |", none+" |", 1)
		wantProblems(t, problems(t, specDoc, doc), "V4 is a script row with no check")
	}
}

// An escaped pipe (\|) is a pipe inside its cell, not a column break.
func TestI0048V3EscapedPipeStaysInItsCell(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(complete, "| Run it. | 1 |", "| Run `a \\| b`. | 1 |", 1)
	wantProblems(t, problems(t, specDoc, doc))
}

// A context row may carry a link with commas; the comma does not split it, but
// a comma outside the link separates one reference from the next.
func TestI0048V3ContextRowsSplitOutsideTheLink(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(complete, "| V4 | S2.3 |", "| V4 | context: [guide, part 2](a.md) |", 1)
	wantProblems(t, problems(t, specDoc, doc))
	doc = strings.Replace(complete, "| V4 | S2.3 |", "| V4 | context: 0041/S1, S9.9 |", 1)
	wantProblems(t, problems(t, specDoc, doc), "V4 names S9.9, which the spec does not have")
}

// The lines under the table may be written as list items with code marks.
func TestI0048V3ReadsTheLinesAsListItems(t *testing.T) {
	t.Parallel()
	script := proofHeader + v1 + "| V2 | S2.1 | command | terminal | — | Run it. | 1 | script | pr | script: git-version (new) |\n"
	wantProblems(t, problems(t, specDoc, script+"\n- `internal: S2, the count is private`\n"))
}

// Mistake 5: the only row of S2 becomes a script row, and S2 has no agent close row.
func TestI0048V3NoAgentCloseRowIsNamed(t *testing.T) {
	t.Parallel()
	doc := proofHeader + v1 + "| V2 | S2.1 | command | terminal | — | Run it. | 1 | script | pr | script: git-version (new) |\n"
	wantProblems(t, problems(t, specDoc, doc), "S2 has no agent close row")
}

// The forms and lines: S2.1@<hash>, S2@<hash>, context rows, internal,
// exempt and proven are read; the hash is not judged here.
func TestI0048V3ReadsTheFormsAndTheLines(t *testing.T) {
	t.Parallel()
	doc := proofHeader +
		"| V1 | S1.1@3f9a1c2b | command | terminal | — | Run it. | hello | agent | close | — |\n" +
		"| V2 | S2.1@3f9a1c2b, S2@91be07d2 | command | terminal | — | Run it. | 1 | agent | close | — |\n" +
		"| V3 | context: 0041/S1 | command | terminal | — | Run it. | 2 | agent | close | — |\n" +
		"| V4 | context: | screen | browser | — | Open it. | 3 | script | pr | script: links (reused) |\n" +
		"\ninternal: S1, the text is a private helper\nproven: S2.3, 0049/P2\n"
	wantProblems(t, problems(t, specDoc, doc))
}

// An internal requirement needs only a code row: its command row with no
// agent close row is not a demand.
func TestI0048V3InternalLineSkipsTheCloseRow(t *testing.T) {
	t.Parallel()
	script := proofHeader + v1 + "| V2 | S2.1 | command | terminal | — | Run it. | 1 | script | pr | script: git-version (new) |\n"
	wantProblems(t, problems(t, specDoc, script+"\ninternal: S2, the count is private\n"))
	wantProblems(t, problems(t, specDoc, script), "S2 has no agent close row")
}

// An exempt document needs no agent close row when its rows are document,
// script and pr (spec S2, question 13). A command row does not get the exemption.
func TestI0048V3ExemptLineSkipsTheCloseRow(t *testing.T) {
	t.Parallel()
	docs := proofHeader +
		"| V1 | S1.1 | document | terminal | — | Read it. | hello | script | pr | script: markdown-links (reused) |\n" +
		"| V2 | S2.1 | document | terminal | — | Read it. | 1 | script | pr | script: markdown-links (reused) |\n"
	wantProblems(t, problems(t, specDoc, docs+"\nexempt: documentation only\n"))
	script := proofHeader + v1 + "| V2 | S2.1 | command | terminal | — | Run it. | 1 | script | pr | script: git-version (new) |\n"
	wantProblems(t, problems(t, specDoc, script+"\nexempt: documentation only\n"), "S2 has no agent close row")
}

// Every agent and owner row is close (spec S2, section 2).
func TestI0048V3AgentAndOwnerRowsAreClose(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(complete, "| V1 | S1.1 | command | terminal | — | Run it. | hello | agent | close | — |", "| V1 | S1.1 | document | terminal | — | Read it. | hello | owner | pr | — |", 1)
	wantProblems(t, problems(t, specDoc, doc), "V1 has who \"owner\" with when \"pr\", but every agent and owner row is close")
}

// The spec's Given/Then count is the number of behaviors of a requirement.
func TestI0048V3SpecTextOfTheBehaviors(t *testing.T) {
	t.Parallel()
	_, got := specRequirements([]byte(specDoc))
	if got["S1"] != 1 || got["S2"] != 3 {
		t.Fatalf("behaviors = %v, want S1 1 and S2 3", got)
	}
}

// Without a table of the ten columns the check says so, and names it.
func TestI0048V3NoTenColumnTableIsNamed(t *testing.T) {
	t.Parallel()
	wantProblems(t, problems(t, specDoc, "# Proof\n\nNo table.\n"), "proof.md has no table with the ten columns (| id | requirement | kind | tool | services | steps | should see | who | when | check |)")
}
