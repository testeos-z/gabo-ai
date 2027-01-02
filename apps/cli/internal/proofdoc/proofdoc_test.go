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
const v5 = "| V5 | S2.3 | command | terminal | — | Run it. | 3 | agent | close | — |\n"

// complete has every row the spec needs.
const complete = proofHeader + v1 + v2 + v3 + v4 + v5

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
	wantProblems(t, problems(t, specDoc, proofHeader+v1), "S2 has no test: add a row that names S2 (a product row is a close row of any kind but code)")
}

// Mistake 2: a row names a requirement the spec does not have.
func TestI0048V3UnknownRequirementIsNamed(t *testing.T) {
	t.Parallel()
	doc := proofHeader + v1 + v2 + strings.Replace(v3, "S2.2", "S9.1", 1) + v4 + v5
	wantProblems(t, problems(t, specDoc, doc), "V3 names S9.1, which the spec does not have", "S2.2 has no product test: add a row with who agent, when close, a kind other than code, that names S2.2")
}

// A behavior number past the last Given/Then of the requirement is unknown too.
func TestI0048V3BehaviorPastTheLastGivenIsUnknown(t *testing.T) {
	t.Parallel()
	doc := proofHeader + v1 + v2 + strings.Replace(v3, "S2.2", "S2.4", 1) + v4 + v5
	wantProblems(t, problems(t, specDoc, doc), "V3 names S2.4, which the spec does not have", "S2.2 has no product test: add a row with who agent, when close, a kind other than code, that names S2.2")
}

// Mistake 3: a value that the template does not allow.
func TestI0048V3ValueNotAllowedIsNamed(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		from, to string
		want     []string
	}{
		"kind":        {"| screen | browser |", "| magic | browser |", []string{"V3 has kind \"magic\", which is not allowed (command, screen, api, document, code)"}},
		"who":         {"| script | pr |", "| robot | pr |", []string{"V4 has who \"robot\", which is not allowed (script, agent, owner)"}},
		"when":        {"| script | pr |", "| script | later |", []string{"V4 has when \"later\", which is not allowed (pr, close)"}},
		"requirement": {"| V3 | S2.2 |", "| V3 | S2.2@abc |", []string{"V3 has requirement \"S2.2@abc\", which is not allowed (S2, S2.1, S2.1@<8 hex>, or context: ...)", "S2.2 has no product test: add a row with who agent, when close, a kind other than code, that names S2.2"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			doc := strings.Replace(complete, c.from, c.to, 1)
			wantProblems(t, problems(t, specDoc, doc), c.want...)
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
	doc := strings.Replace(complete, "| V4 | S2.3 |", "| V4 | S2.3, context: [guide, part 2](a.md) |", 1)
	wantProblems(t, problems(t, specDoc, doc))
	doc = strings.Replace(complete, "| V4 | S2.3 |", "| V4 | S2.3, context: 0041/S1, S9.9 |", 1)
	wantProblems(t, problems(t, specDoc, doc), "V4 names S9.9, which the spec does not have")
}

// The lines under the table may be written as list items with code marks.
func TestI0048V3ReadsTheLinesAsListItems(t *testing.T) {
	t.Parallel()
	script := proofHeader + v1 + "| V2 | S2.1, S2.2, S2.3 | command | terminal | — | Run it. | 1 | script | pr | script: git-version (new) |\n"
	wantProblems(t, problems(t, specDoc, script+"\n- `internal: S2, the count is private`\n"))
}

// Mistake 5: the only row of S2 becomes a script row, and S2 has no agent close row.
func TestI0048V3NoAgentCloseRowIsNamed(t *testing.T) {
	t.Parallel()
	doc := proofHeader + v1 + "| V2 | S2.1, S2.2, S2.3 | command | terminal | — | Run it. | 1 | script | pr | script: git-version (new) |\n"
	wantProblems(t, problems(t, specDoc, doc), "S2 has no product test: add a row with who agent, when close, a kind other than code, that names S2")
}

// The forms and lines: S2.1@<hash>, S2@<hash>, context rows, internal,
// exempt and proven are read; the hash is not judged here.
func TestI0048V3ReadsTheFormsAndTheLines(t *testing.T) {
	t.Parallel()
	doc := proofHeader +
		"| V1 | S1.1@3f9a1c2b | command | terminal | — | Run it. | hello | agent | close | — |\n" +
		"| V2 | S2.1@3f9a1c2b, S2.2@91be07d2, S2.3 | command | terminal | — | Run it. | 1 | agent | close | — |\n" +
		"| V3 | context: 0041/S1 | command | terminal | — | Run it. | 2 | agent | close | — |\n" +
		"| V4 | context: | screen | browser | — | Open it. | 3 | script | pr | script: links (reused) |\n" +
		"\ninternal: S1, the text is a private helper\nproven: S2.3, 0049/P2\n"
	wantProblems(t, problems(t, specDoc, doc))
}

// An internal requirement needs only a code row: its command row with no
// agent close row is not a demand.
func TestI0048V3InternalLineSkipsTheCloseRow(t *testing.T) {
	t.Parallel()
	script := proofHeader + v1 + "| V2 | S2.1, S2.2, S2.3 | command | terminal | — | Run it. | 1 | script | pr | script: git-version (new) |\n"
	wantProblems(t, problems(t, specDoc, script+"\ninternal: S2, the count is private\n"))
	wantProblems(t, problems(t, specDoc, script), "S2 has no product test: add a row with who agent, when close, a kind other than code, that names S2")
}

// An exempt document needs no agent close row when its rows are document,
// script and pr (spec S2, question 13). A command row does not get the exemption.
func TestI0048V3ExemptLineSkipsTheCloseRow(t *testing.T) {
	t.Parallel()
	docs := proofHeader +
		"| V1 | S1.1 | document | terminal | — | Read it. | hello | script | pr | script: markdown-links (reused) |\n" +
		"| V2 | S2.1 | document | terminal | — | Read it. | 1 | script | pr | script: markdown-links (reused) |\n"
	wantProblems(t, problems(t, specDoc, docs+"\nexempt: documentation only\n"))
	script := proofHeader + v1 + "| V2 | S2.1, S2.2, S2.3 | command | terminal | — | Run it. | 1 | script | pr | script: git-version (new) |\n"
	wantProblems(t, problems(t, specDoc, script+"\nexempt: documentation only\n"), "exempt line does not hold: its rows must be document rows of a script on pr", "S2 has no product test: add a row with who agent, when close, a kind other than code, that names S2")
}

// Every agent and owner row is close (spec S2, section 2).
func TestI0048V3AgentAndOwnerRowsAreClose(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(complete, "| V1 | S1.1 | command | terminal | — | Run it. | hello | agent | close | — |", "| V1 | S1.1 | document | terminal | — | Read it. | hello | owner | pr | — |", 1)
	wantProblems(t, problems(t, specDoc, doc), "V1 has who \"owner\" with when \"pr\", but every agent and owner row is close", "S1 has no product test: add a row with who agent, when close, a kind other than code, that names S1")
}

// The spec's Given/Then count is the number of behaviors of a requirement.
func TestI0048V3SpecTextOfTheBehaviors(t *testing.T) {
	t.Parallel()
	_, got, _, _ := specRequirements([]byte(specDoc))
	if got["S1"] != 1 || got["S2"] != 3 {
		t.Fatalf("behaviors = %v, want S1 1 and S2 3", got)
	}
}

// Without a table of the ten columns the check says so, and names it.
func TestI0048V3NoTenColumnTableIsNamed(t *testing.T) {
	t.Parallel()
	wantProblems(t, problems(t, specDoc, "# Proof\n\nNo table.\n"), "proof.md has no table with the ten columns (| id | requirement | kind | tool | services | steps | should see | who | when | check |)")
}

// I0049T25 (intent 0049 S5, plan T25): each promised behavior has a product
// test that names its id, each requirement has an agent close row, and the
// marks and proven lines are read and judged.

// lookup0049 is the proof document of intent 0049 as the proven lines of the
// fixtures name it.
func lookup0049(num string) ([]map[string]string, bool) {
	if num != "0049" {
		return nil, false
	}
	var rows []map[string]string
	for _, id := range []string{"P2", "P10", "P22", "P23"} {
		rows = append(rows, map[string]string{"id": id, "kind": "command", "when": "close", "who": "agent"})
	}
	return rows, true
}

func problemsWith(spec, proof string, rowsOf ProofRows) []string {
	return CheckWith([]byte(spec), []byte(proof), "0001", rowsOf)
}

// A promised behavior with no product test is named by its id (S5, S2.2).
func TestI0049T25BehaviorWithoutProductTestIsNamed(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(strings.Replace(complete, v4, "", 1), v5, "", 1)
	wantProblems(t, problems(t, specDoc, doc), "S2.3 has no product test: add a row with who agent, when close, a kind other than code, that names S2.3")
}

// A requirement with only a code row has no product test (S5, P2).
func TestI0049T25CodeOnlyRequirementHasNoProductTest(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(complete, v1, "| V1 | S1.1 | code | script | — | Run it. | hello | script | close | script: go-row-tests I0049 (new) |\n", 1)
	wantProblems(t, problems(t, specDoc, doc), "S1 has no product test: add a row with who agent, when close, a kind other than code, that names S1")
}

// A requirement with only a script row has no agent close row (S5, P10).
func TestI0049T25ScriptOnlyRequirementHasNoAgentCloseRow(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(complete, v1, "| V1 | S1.1 | command | terminal | — | Run it. | hello | script | close | script: hello-check (new) |\n", 1)
	wantProblems(t, problems(t, specDoc, doc), "S1 has no agent close row: add a row with who agent and when close that names S1")
}

// An internal mark needs its reason; without one it is no mark at all.
func TestI0049T25InternalNeedsItsReason(t *testing.T) {
	t.Parallel()
	code := proofHeader + v1 + "| V2 | S2 | code | script | — | Run it. | 1 | script | close | script: go-row-tests I0049 (new) |\n"
	wantProblems(t, problems(t, specDoc, code+"\ninternal: S2, the count is private\n"))
	wantProblems(t, problems(t, specDoc, code+"\ninternal: S2\n"),
		"internal: S2 has no reason (write internal: S2, <reason>)", "S2 has no product test: add a row with who agent, when close, a kind other than code, that names S2")
}

// A proven line names behaviors the spec has and rows that exist.
func TestI0049T25ProvenLineNamesKnownBehaviorsAndRows(t *testing.T) {
	t.Parallel()
	wantProblems(t, problemsWith(specDoc, complete+"\nproven: S2.9, 0049/P2\n", lookup0049), "proven names S2.9, which the spec does not have: name a behavior of spec.md (S2.1, S2.2...)")
	wantProblems(t, problemsWith(specDoc, complete+"\nproven: S2.3, 0049/P99\n", lookup0049), "proven names 0049/P99, which intent 0049 has no row P99: name a product row of intent 0049 that exists")
	wantProblems(t, problemsWith(specDoc, complete+"\nproven: S2.3, 0050/P1\n", lookup0049), "proven names 0050/P1, but intent 0050 has no proof.md: write that proof.md, or name a product row of an intent that has one")
	wantProblems(t, problemsWith(specDoc, complete+"\nproven: S2.3, V9\n", lookup0049), "proven names V9, which is not a row of another intent: a proven line names a row of another intent (for example 0049/P2)")
	wantProblems(t, problemsWith(specDoc, complete+"\nproven: S2, 0049/P2\n", lookup0049), "proven names S2, which the spec does not have: name a behavior of spec.md (S2.1, S2.2...)")
}

// A proven line is the product test of the behaviors it names.
func TestI0049T25ProvenLineCountsAsProductTest(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(complete, v3, "", 1) + "\nproven: S2.2, 0049/P2\n"
	wantProblems(t, problemsWith(specDoc, doc, lookup0049))
}

// An exempt line changes the result: the same document without it needs
// product tests and agent close rows (spec S2, question 13).
func TestI0049T25ExemptLineChangesTheResult(t *testing.T) {
	t.Parallel()
	docs := proofHeader +
		"| V1 | S1.1 | document | terminal | — | Read it. | hello | script | pr | script: markdown-links (reused) |\n" +
		"| V2 | S2.1, S2.2, S2.3 | document | terminal | — | Read it. | 1 | script | pr | script: markdown-links (reused) |\n"
	wantProblems(t, problems(t, specDoc, docs+"\nexempt: documentation only\n"))
	wantProblems(t, problems(t, specDoc, docs), "S1 has no product test: add a row with who agent, when close, a kind other than code, that names S1", "S2 has no product test: add a row with who agent, when close, a kind other than code, that names S2")
}

// A spec without a requirements table is named on its own line.
func TestI0049T25SpecWithoutRequirementsTableIsNamed(t *testing.T) {
	t.Parallel()
	doc := proofHeader + "| V1 | context: 0041/S1 | command | terminal | — | Run it. | hello | agent | close | — |\n"
	wantProblems(t, problems(t, "# Spec 0001 Demo\n\nNo table.\n", doc), "spec.md has no readable requirements table (id, requirement, acceptance criteria): add that table to spec.md")
}

// I0049T25 review follow-ups: a bare requirement reference proves no behavior,
// a product test is a close row, and a proven line names product rows only.

// A row that names the whole requirement proves none of its behaviors (S5).
func TestI0049T25BareRequirementProvesNoBehavior(t *testing.T) {
	t.Parallel()
	doc := proofHeader + v1 + "| V2 | S2 | command | terminal | — | Run it. | 1 | agent | close | — |\n" + v4 + v5
	wantProblems(t, problems(t, specDoc, doc), "S2.1 has no product test: add a row with who agent, when close, a kind other than code, that names S2.1", "S2.2 has no product test: add a row with who agent, when close, a kind other than code, that names S2.2")
}

// A row that is not a close row is no product test (spec 0049 section 1).
func TestI0049T25NonCloseRowIsNoProductTest(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(complete, v5, "", 1)
	wantProblems(t, problems(t, specDoc, doc), "S2.3 has no product test: add a row with who agent, when close, a kind other than code, that names S2.3")
}

// A proven line names product rows only, of this document or of another intent.
func TestI0049T25ProvenLineNamesOnlyProductRows(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(complete, v5, "| V5 | S2.3 | code | — | — | Run it. | 3 | script | close | script: go-row-tests I0049 (new) |\n", 1)
	wantProblems(t, problemsWith(specDoc, doc+"\nproven: S2.3, V5\n", lookup0049),
		"proven names V5, which is not a row of another intent: a proven line names a row of another intent (for example 0049/P2)",
		"S2.3 has no product test: add a row with who agent, when close, a kind other than code, that names S2.3")
	code := func(num string) ([]map[string]string, bool) {
		return []map[string]string{{"id": "P7", "kind": "code", "when": "close"}}, num == "0049"
	}
	wantProblems(t, problemsWith(specDoc, doc+"\nproven: S2.3, 0049/P7\n", code),
		"proven names 0049/P7, which is not a product row: name a row with who agent, when close, a kind other than code",
		"S2.3 has no product test: add a row with who agent, when close, a kind other than code, that names S2.3")
}

// Review round 2 of 0049 T25 (plan rows I0049P2, I0049P10, I0049P11): the rules
// of the verifier's cases. I0049P2: proven lines name rows of another intent, and
// a requirement proven there needs no close row here.

// I0049P2: a proven line that names a row of this document proves nothing.
func TestI0049P2ProvenLineOfThisDocumentIsRefused(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(complete, v5, "", 1) + "\nproven: S2.3, V5\n"
	wantProblems(t, problemsWith(specDoc, doc, lookup0049),
		"proven names V5, which is not a row of another intent: a proven line names a row of another intent (for example 0049/P2)",
		"S2.3 has no product test: add a row with who agent, when close, a kind other than code, that names S2.3")
	doc = strings.Replace(complete, v5, "", 1) + "\nproven: S2.3, 0001/V5\n"
	wantProblems(t, problemsWith(specDoc, doc, lookup0049),
		"proven names 0001/V5, which is this intent: a proven line names a row of another intent (for example 0049/P2)",
		"S2.3 has no product test: add a row with who agent, when close, a kind other than code, that names S2.3")
}

// I0049P2: backticks around each item and a final period are read; a requirement
// proven in another intent needs no agent close row here.
func TestI0049P2ProvenLineReadsBackticksAndPeriod(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(complete, v3, "", 1) + "\nproven: `S2.2`, `0049/P2`.\n"
	wantProblems(t, problemsWith(specDoc, doc, lookup0049))
	only := proofHeader + v2 + v3 + v4 + v5 + "\nproven: S1.1, 0049/P2\n"
	wantProblems(t, problemsWith(specDoc, only, lookup0049))
}

// I0049P10: a Given counts in any case, at the start of the cell or after ". ",
// "; ", ": " or <br>; "the Given name" in a sentence is no behavior. A requirement
// id named twice is a problem, and every id form is read or named.
func TestI0049P10GivenAndIdsAreReadAsTheSpecWrites(t *testing.T) {
	t.Parallel()
	spec := "| id | requirement | acceptance criteria |\n|---|---|---|\n" +
		"| S1 | Links | Given one Then a.<br>given two Then b; GIVEN three Then c. the Given name is shown. |\n" +
		"| **S2** | Count | Given a Then b. |\n" +
		"| `S3` | Sum | Given a Then b. |\n" +
		"| [S4](s4.md) | Area | Given a Then b. |\n"
	_, got, _, _ := specRequirements([]byte(spec))
	if got["S1"] != 3 || got["S2"] != 1 || got["S3"] != 1 || got["S4"] != 1 {
		t.Fatalf("behaviors = %v, want S1 3, S2 1, S3 1, S4 1", got)
	}
	dup := strings.Replace(specDoc, "| S2 | The demo shall count.", "| S1 | again | Given x Then y. | r |\n| S2 | The demo shall count.", 1)
	wantProblems(t, problems(t, dup, complete), "spec.md line 8: S1 is in the requirements table twice: give each requirement one id")
	bad := strings.Replace(specDoc, "| S2 | The demo shall count.", "| S3a | again | Given x Then y. | r |\n| S2 | The demo shall count.", 1)
	got2 := problems(t, bad, complete)
	if len(got2) != 1 || !strings.Contains(got2[0], "id \"S3a\" is not allowed (S<number>, such as S3)") {
		t.Fatalf("problems = %q, want one line that names S3a", got2)
	}
}

// I0049P11: a mark inside a code block has no effect; the "*" bullet is read as
// "-"; an internal mark names a requirement of the spec.
func TestI0049P11MarksInCodeBlocksAndBullets(t *testing.T) {
	t.Parallel()
	code := proofHeader + "| V1 | S1.1 | code | — | — | Run. | ok | script | close | script: x (new) |\n" + v2 + v3 + v4 + v5
	wantProblems(t, problems(t, specDoc, code+"\n* internal: S1, the text is private\n"))
	wantProblems(t, problems(t, specDoc, code+"\n```\ninternal: S1, the text is private\n```\n"),
		"S1 has no product test: add a row with who agent, when close, a kind other than code, that names S1")
	wantProblems(t, problems(t, specDoc, complete+"\ninternal: S9, private\n"),
		"internal: S9 names no requirement of spec.md: write the id of a requirement of spec.md")
}

// I0049P2 (review round 3): without the rows of other intents (the reviewer
// plan) a requirement proven only in other intents is not refused; a requirement
// proven by a script row of another intent needs an agent close row here.
func TestI0049P2ProvenInAnotherIntentWithoutItsRowsIsNotRefused(t *testing.T) {
	t.Parallel()
	doc := proofHeader + v2 + v3 + v4 + v5 + "\nproven: S1.1, 0049/P2\n"
	wantProblems(t, CheckWith([]byte(specDoc), []byte(doc), "0001", nil))
}

func TestI0049P2ProvenByAScriptRowOfAnotherIntentNeedsAnAgentRow(t *testing.T) {
	t.Parallel()
	script := func(num string) ([]map[string]string, bool) {
		return []map[string]string{{"id": "P35", "kind": "command", "when": "close", "who": "script"}}, num == "0049"
	}
	doc := proofHeader + v2 + v3 + v4 + v5 + "\nproven: S1.1, 0049/P35\n"
	wantProblems(t, problemsWith(specDoc, doc, script),
		"S1 has no agent close row: add a row with who agent and when close that names S1")
}

// I0049P10 (review round 3): Given in bold, after a <br/> or a comma counts; a
// comma between behaviors is named as a mistake, with the way to write it.
func TestI0049P10GivenFormsAndCommaAreRead(t *testing.T) {
	t.Parallel()
	spec := "| id | requirement | acceptance criteria |\n|---|---|---|\n" +
		"| S1 | Links | **Given** a Then b.<br/>Given c Then d, Given e Then f. |\n"
	_, got, _, _ := specRequirements([]byte(spec))
	if got["S1"] != 3 {
		t.Fatalf("behaviors = %v, want S1 3", got)
	}
	doc := proofHeader + v2 + v3 + v4 + v5 + "\nproven: S2.2, S2.3, 0049/P2\n"
	out := problemsWith(specDoc, doc, lookup0049)
	if len(out) == 0 || !strings.Contains(out[0], "separate behaviors from rows with the comma only") {
		t.Fatalf("problems = %q, want the comma line first", out)
	}
}
