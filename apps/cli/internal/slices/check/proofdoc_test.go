package check

import (
	"slices"
	"strings"
	"testing"
)

// I0048V3 (intent 0048 S2, D1, D4): gabo check reads the proof.md of an intent
// folder against the folder's spec.md. A folder without proof.md prints what it
// printed before the check existed.

const proofSpec = "# Spec 0001 Alpha\n\n## 1. Requirements\n\n" +
	"| id | requirement | acceptance criteria | verification |\n|---|---|---|---|\n" +
	"| S1 | The demo shall say hello. | Given the command Then it prints hello. | Run it. |\n" +
	"| S2 | The demo shall count. | Given one Then it prints 1. Given two Then it prints 2. | Run it. |\n\n" +
	"## 7. Acceptance\n\n| accepted by | date |\n|---|---|\n| Ana | 2026-12-31 |\n"

const proofTable = "| id | requirement | kind | tool | services | steps | should see | who | when | check |\n" +
	"|---|---|---|---|---|---|---|---|---|---|\n" +
	"| V1 | S1.1 | command | terminal | — | Run it. | hello | agent | close | — |\n" +
	"| V2 | S2.1 | command | terminal | — | Run it. | 1 | agent | close | — |\n" +
	"| V3 | S2.2 | document | terminal | — | Read it. | 2 | agent | close | — |\n"

// proofFolder is a project whose intent folder 0001-alpha has a spec and, when
// proof is not empty, that proof.md.
func proofFolder(proof string) map[string]string {
	return map[string]string{
		intentsP + "0001-alpha/intent.md": "# Intent 0001\n",
		intentsP + "0001-alpha/spec.md":   proofSpec,
		intentsP + "0001-alpha/proof.md":  proof,
	}
}

func TestI0048V3CompleteProofDocumentPasses(t *testing.T) {
	t.Parallel()
	r := run(t, with(project(), proofFolder(proofTable)), configFiles{projectFile: validConfig}, Settings{})
	wantPassed(t, r, PassedLine)
	if !slices.Equal(r.Lines, []string{PassedLine}) {
		t.Fatalf("lines = %q, want only the passed line", r.Lines)
	}
}

func TestI0048V3ProofDocumentProblemsFailTheCheck(t *testing.T) {
	t.Parallel()
	proof := "| id | requirement | kind | tool | services | steps | should see | who | when | check |\n" +
		"|---|---|---|---|---|---|---|---|---|---|\n" +
		"| V1 | S1.1 | command | terminal | — | Run it. | hello | agent | close | — |\n"
	r := run(t, with(project(), proofFolder(proof)), configFiles{projectFile: validConfig}, Settings{})
	want := []string{"✗ " + intentsP + "0001-alpha/proof.md: S2 has no test: add a row that names S2 (a product row is a close row of any kind but code)", NextFixIntents}
	wantFailed(t, r, want...)
	if !slices.Equal(r.Lines, want) {
		t.Fatalf("lines = %q, want exactly %q", r.Lines, want)
	}
}

func TestI0048V3FolderWithoutProofPrintsWhatItPrintedBefore(t *testing.T) {
	t.Parallel()
	r := run(t, with(project(), proofFolder("")), configFiles{projectFile: validConfig}, Settings{})
	if r.Failed || !slices.Equal(r.Lines, []string{PassedLine}) {
		t.Fatalf("Failed = %v, lines = %q, want only %q", r.Failed, r.Lines, PassedLine)
	}
}

func TestI0048V3ProofWithoutSpecFailsNamingTheSpec(t *testing.T) {
	t.Parallel()
	files := proofFolder(proofTable)
	files[intentsP+"0001-alpha/spec.md"] = ""
	r := run(t, with(project(), files), configFiles{projectFile: validConfig}, Settings{})
	wantFailed(t, r, "✗ "+intentsP+"0001-alpha/proof.md: no spec.md to check it against", NextFixIntents)
}

// I0049T25 (intent 0049 S5): a proven line names rows of another intent, and
// gabo check reads them from that intent's proof.md.
func TestI0049T25ProvenRowsOfAnotherIntentAreRead(t *testing.T) {
	t.Parallel()
	beta := map[string]string{
		intentsP + "0002-beta/intent.md": "# Intent 0002\n",
		intentsP + "0002-beta/spec.md":   proofSpec,
		intentsP + "0002-beta/proof.md":  "| id | requirement | kind | tool | services | steps | should see | who | when | check |\n|---|---|---|---|---|---|---|---|---|---|\n" + "| P1 | S1.1 | command | terminal | — | Run it. | hello | agent | close | — |\n| P2 | S2.1, S2.2 | command | terminal | — | Run it. | 2 | agent | close | — |\n",
	}
	alpha := strings.Replace(proofTable, "| V3 | S2.2 | document | terminal | — | Read it. | 2 | agent | close | — |\n", "", 1)
	files := proofFolder(alpha + "\nproven: S2.2, 0002/P1\n")
	for k, v := range beta {
		files[k] = v
	}
	r := run(t, with(project(), files), configFiles{projectFile: validConfig}, Settings{})
	wantPassed(t, r, PassedLine)

	files[intentsP+"0001-alpha/proof.md"] = alpha + "\nproven: S2.2, 0002/P9\n"
	r = run(t, with(project(), files), configFiles{projectFile: validConfig}, Settings{})
	want := []string{"✗ " + intentsP + "0001-alpha/proof.md: proven names 0002/P9, which intent 0002 has no row P9: name a product row of intent 0002 that exists", "✗ " + intentsP + "0001-alpha/proof.md: S2.2 has no product test: add a row with who agent, when close, a kind other than code, that names S2.2", NextFixIntents}
	wantFailed(t, r, want...)
	if !slices.Equal(r.Lines, want) {
		t.Fatalf("lines = %q, want exactly %q", r.Lines, want)
	}
}
